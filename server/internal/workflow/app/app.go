// Package app holds the use cases of the workflow service: saving versions of a
// workflow, enabling it, deleting it, and telling engine the hook to watch.
//
// workflow owns the desired state of each hook and sends it with SetHook after
// its own transaction committed. When engine cannot be told, the call fails
// with server.unavailable and what was saved stays saved: repeating the request
// sends the state again. Nothing resends it in the background.
package app

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"google.golang.org/grpc" //nolint:depguard // the call options of the generated engine client, which this package consumes
	"google.golang.org/protobuf/proto"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

const (
	maxNameLength        = 100
	maxDescriptionLength = 280
	maxKeyLength         = 255

	// DefaultLimit and MaxLimit bound a page of List.
	DefaultLimit = 20
	// MaxLimit is the largest page a caller may ask for.
	MaxLimit = 100
	// maxPageBytes keeps a page below gRPC's default message limit of 4 MiB.
	maxPageBytes = 3 << 20
	// workflowBytes is more than what a workflow weighs besides its graph.
	workflowBytes = 2 << 10
	// listBatch bounds the graphs that List holds beyond a full page.
	listBatch = 25

	// DefaultMaxPerUser is how many workflows a user may have, unless LimitPerUser changes it.
	DefaultMaxPerUser = 100
)

var (
	// ErrNotFound is returned by the store for what does not exist or belongs
	// to another user.
	ErrNotFound = errors.New("not found")
	// ErrKeyUsed means that the user has already used the idempotency key.
	ErrKeyUsed = errors.New("idempotency key used")
	// ErrKeyBusy means that another creation holds the idempotency key.
	ErrKeyBusy = errors.New("idempotency key busy")
	// ErrLimitReached means that the user already has the maximum number of workflows.
	ErrLimitReached = errors.New("workflow limit reached")
)

// Workflow is a workflow at its current version.
type Workflow struct {
	ID, UserID uuid.UUID
	Name       string
	// Description is empty when the workflow has none.
	Description string
	Enabled     bool
	// Version and VersionID are those of the current version.
	Version   int32
	VersionID uuid.UUID
	// Revision orders the hook states sent to engine.
	Revision             int64
	Graph                *workflowv1.Graph
	CreatedAt, UpdatedAt time.Time
}

// Draft is a workflow to create.
type Draft struct {
	Name, Description string
	Enabled           bool
	Graph             *workflowv1.Graph
}

// Change is what to change in a workflow besides its graph. A nil field keeps
// its value.
type Change struct {
	Name, Description *string
	Enabled           *bool
}

// Version is one saved graph, never modified.
type Version struct {
	ID, WorkflowID uuid.UUID
	Number         int32
	Graph          *workflowv1.Graph
	CreatedAt      time.Time
}

// Key is the idempotency key of a creation.
type Key struct {
	Value string
	// Digest tells the request apart from another one with the same key.
	Digest []byte
}

// Creation is what is remembered of a creation made with a key.
type Creation struct {
	WorkflowID, VersionID uuid.UUID
	Digest                []byte
	CreatedAt             time.Time
}

// Cursor is the last workflow of a page.
type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// InvalidGraphError is a refused save, with the rules it breaks.
type InvalidGraphError struct {
	Violations []*workflowv1.Violation
}

// Error implements error.
func (e *InvalidGraphError) Error() string { return string(apperr.RequestValidationFailed) }

// Store persists the workflows. Every method but Create takes the owner, and
// answers ErrNotFound for someone else's data.
type Store interface {
	// Create saves a workflow, its first version and its key, if any, in one
	// transaction. It returns ErrKeyUsed, ErrKeyBusy, or ErrLimitReached when the
	// user already has maxPerUser workflows, and saves nothing.
	Create(ctx context.Context, w Workflow, key *Key, maxPerUser int) error
	Creation(ctx context.Context, userID uuid.UUID, key string) (Creation, error)
	// Update saves the change with the next version and raises the revision.
	Update(ctx context.Context, userID, id uuid.UUID, change Change, graph *workflowv1.Graph, versionID uuid.UUID, now time.Time) (Workflow, error)
	// Patch saves the change only. It raises the revision when Enabled is given,
	// even when the state stays the same.
	Patch(ctx context.Context, userID, id uuid.UUID, change Change, now time.Time) (Workflow, error)
	// Delete removes the workflow only if it is still at revision.
	Delete(ctx context.Context, userID, id uuid.UUID, revision int64) (bool, error)
	Get(ctx context.Context, userID, id uuid.UUID) (Workflow, error)
	Version(ctx context.Context, userID, versionID uuid.UUID) (Version, error)
	VersionByNumber(ctx context.Context, userID, id uuid.UUID, number int32) (Version, error)
	// ListVersions returns at most limit versions of a workflow, newest first,
	// after the one numbered before. It is empty for someone else's workflow.
	ListVersions(ctx context.Context, userID, id uuid.UUID, before *int32, limit int) ([]VersionSummary, error)
	// List returns at most limit workflows, newest first, after before.
	List(ctx context.Context, userID uuid.UUID, before *Cursor, limit int) ([]Workflow, error)
	DependentStore
	Descriptions
}

// Validator checks a graph and returns the rules it breaks.
type Validator interface {
	Validate(ctx context.Context, graph *workflowv1.Graph) ([]*workflowv1.Violation, error)
	TriggerChecker
}

// Hooks is engine, which watches the trigger of each workflow.
type Hooks interface {
	SetHook(ctx context.Context, in *enginev1.SetHookRequest, opts ...grpc.CallOption) (*enginev1.SetHookResponse, error)
}

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// Service implements the use cases.
type Service struct {
	store      Store
	validator  Validator
	hooks      Hooks
	accounts   Accounts
	clock      Clock
	timeouts   Timeouts
	maxPerUser int
}

// New returns the use cases.
func New(store Store, validator Validator, hooks Hooks, accounts Accounts, c Clock, timeouts Timeouts) *Service {
	return &Service{
		store: store, validator: validator, hooks: hooks, accounts: accounts, clock: c, timeouts: timeouts,
		maxPerUser: DefaultMaxPerUser,
	}
}

// LimitPerUser sets how many workflows a user may have. Call it before serving.
func (s *Service) LimitPerUser(limit int) { s.maxPerUser = limit }

// Create saves a new workflow as version 1. With a key, repeating the call
// creates nothing and returns the first result.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, draft Draft, key string) (Workflow, error) {
	request := &workflowv1.CreateRequest{Name: draft.Name, Description: draft.Description, Graph: draft.Graph}
	if !draft.Enabled {
		// Only then: asking for the default is the same request as leaving it out.
		request.Enabled = &draft.Enabled
	}
	content, err := proto.MarshalOptions{Deterministic: true}.Marshal(request)
	if err != nil {
		return Workflow{}, fmt.Errorf("digest the request: %w", err)
	}
	return s.createOnce(ctx, userID, key, content,
		func() (Draft, error) { return draft, nil },
		func(first Creation, _ *Workflow) (Workflow, error) {
			return Workflow{
				ID: first.WorkflowID, UserID: userID, Name: draft.Name, Description: draft.Description, Enabled: draft.Enabled,
				Version: 1, VersionID: first.VersionID, Revision: 1, Graph: draft.Graph,
				CreatedAt: first.CreatedAt, UpdatedAt: first.CreatedAt,
			}, nil
		})
}

// answer is the result of a creation that already took place: current is the
// workflow as it is now, nil when it was deleted since.
type answer func(first Creation, current *Workflow) (Workflow, error)

// createOnce saves the draft as version 1 of a new workflow. With a key that
// already created one from the same request, it gives that answer instead and
// does not ask for the draft.
func (s *Service) createOnce(ctx context.Context, userID uuid.UUID, key string, request []byte, draftOf func() (Draft, error), again answer) (Workflow, error) {
	var idempotency *Key
	if key != "" {
		if utf8.RuneCountInString(key) > maxKeyLength || strings.ContainsRune(key, 0) {
			return Workflow{}, apperr.New(apperr.RequestInvalid, "The idempotency key is at most 255 characters, without a null one.")
		}
		idempotency = &Key{Value: key, Digest: crypto.Digest(request)}
		// Before the checks: a catalogue changed since must not refuse a replay.
		if first, found, err := s.replay(ctx, userID, *idempotency, again); found || err != nil {
			return first, err
		}
	}
	draft, err := draftOf()
	if err != nil {
		return Workflow{}, err
	}
	if err := s.check(ctx, Change{Name: &draft.Name, Description: &draft.Description}, draft.Graph); err != nil {
		return Workflow{}, err
	}
	if draft.Enabled {
		if err := s.requireConnections(ctx, userID, draft.Graph, servicePointer); err != nil {
			return Workflow{}, err
		}
	}

	now := s.now()
	w := Workflow{
		ID: uuid.NewV7(), UserID: userID, Name: draft.Name, Description: draft.Description, Enabled: draft.Enabled,
		Version: 1, VersionID: uuid.NewV7(), Revision: 1, Graph: draft.Graph, CreatedAt: now, UpdatedAt: now,
	}
	switch err := s.store.Create(ctx, w, idempotency, s.maxPerUser); {
	case errors.Is(err, ErrKeyBusy):
		return Workflow{}, apperr.New(apperr.IdempotencyInProgress, "The first request with this key is still running.")
	case errors.Is(err, ErrKeyUsed):
		// Another call committed since the first look.
		first, found, err := s.replay(ctx, userID, *idempotency, again)
		if !found && err == nil {
			err = apperr.New(apperr.IdempotencyInProgress, "The first request with this key is still running.")
		}
		return first, err
	case errors.Is(err, ErrLimitReached):
		return Workflow{}, apperr.New(apperr.WorkflowLimitReached, fmt.Sprintf("A user has at most %d workflows.", s.maxPerUser))
	case err != nil:
		return Workflow{}, storeError(err)
	}
	return w, s.sendHook(ctx, w)
}

// replay answers a creation whose key was already used.
func (s *Service) replay(ctx context.Context, userID uuid.UUID, key Key, again answer) (Workflow, bool, error) {
	first, err := s.store.Creation(ctx, userID, key.Value)
	switch {
	case errors.Is(err, ErrNotFound):
		return Workflow{}, false, nil
	case err != nil:
		return Workflow{}, false, storeError(err)
	case !slices.Equal(first.Digest, key.Digest):
		return Workflow{}, false, apperr.New(apperr.IdempotencyKeyReused, "This idempotency key was used with another request.")
	}
	// The first call may have failed to send the hook. A workflow deleted since
	// has nothing left to send.
	var current *Workflow
	stored, err := s.store.Get(ctx, userID, first.WorkflowID)
	switch {
	case err == nil:
		if err := s.sendHook(ctx, stored); err != nil {
			return Workflow{}, false, err
		}
		current = &stored
	case !errors.Is(err, ErrNotFound):
		return Workflow{}, false, storeError(err)
	}
	w, err := again(first, current)
	return w, err == nil, err
}

// Update saves the graph as the next version, with the change.
func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, change Change, graph *workflowv1.Graph) (Workflow, error) {
	// Before the checks: another user's workflow is not found, whatever is sent for it.
	if _, err := s.Get(ctx, userID, id); err != nil {
		return Workflow{}, err
	}
	if err := s.check(ctx, change, graph); err != nil {
		return Workflow{}, err
	}
	// Only when asked for: a lost connection must not prevent from editing a
	// workflow that is enabled already.
	if change.enables() {
		if err := s.requireConnections(ctx, userID, graph, servicePointer); err != nil {
			return Workflow{}, err
		}
	}
	w, err := s.store.Update(ctx, userID, id, change, graph, uuid.NewV7(), s.now())
	if err != nil {
		return Workflow{}, storeError(err)
	}
	return w, s.sendHook(ctx, w)
}

// Patch changes a workflow without creating a version. The hook depends on
// Enabled only: another change does not need engine.
func (s *Service) Patch(ctx context.Context, userID, id uuid.UUID, change Change) (Workflow, error) {
	violations := change.violations()
	if change == (Change{}) {
		violations = append(violations, violation("", apperr.ValidationRequired, "At least one field is required."))
	}
	if len(violations) > 0 {
		return Workflow{}, &InvalidGraphError{Violations: violations}
	}
	if change.enables() {
		current, err := s.Get(ctx, userID, id)
		if err != nil {
			return Workflow{}, err
		}
		if err := s.requireConnections(ctx, userID, current.Graph, func(int) string { return "/enabled" }); err != nil {
			return Workflow{}, err
		}
	}
	w, err := s.store.Patch(ctx, userID, id, change, s.now())
	if err != nil {
		return Workflow{}, storeError(err)
	}
	if change.Enabled == nil {
		return w, nil
	}
	return w, s.sendHook(ctx, w)
}

// SetEnabled enables or disables a workflow without creating a version.
func (s *Service) SetEnabled(ctx context.Context, userID, id uuid.UUID, enabled bool) (Workflow, error) {
	return s.Patch(ctx, userID, id, Change{Enabled: &enabled})
}

// Delete disables the workflow and its hook, then removes it with its versions.
// Nothing is removed while engine has not been told.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	w, err := s.SetEnabled(ctx, userID, id, false)
	if err != nil {
		return err
	}
	deleted, err := s.store.Delete(ctx, userID, id, w.Revision)
	if err != nil {
		return storeError(err)
	}
	if deleted {
		return nil
	}
	// Another deletion may have finished first; any other change of the hook keeps the workflow.
	switch _, err := s.store.Get(ctx, userID, id); {
	case errors.Is(err, ErrNotFound):
		return nil
	case err != nil:
		return storeError(err)
	}
	return apperr.New(apperr.ServerUnavailable, "The workflow changed while it was deleted.")
}

// Get returns a workflow of the user.
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Workflow, error) {
	w, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Workflow{}, storeError(err)
	}
	return w, nil
}

// Version returns one immutable version of a workflow of the user.
func (s *Service) Version(ctx context.Context, userID, versionID uuid.UUID) (Version, error) {
	v, err := s.store.Version(ctx, userID, versionID)
	if err != nil {
		return Version{}, storeError(err)
	}
	return v, nil
}

// List returns a page of the workflows of the user and the cursor of the next
// one, empty on the last page. A page may hold fewer than limit workflows.
func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int, cursor string) ([]Workflow, string, error) {
	limit, err := pageSize(limit)
	if err != nil {
		return nil, "", err
	}
	before, err := parseCursor(cursor)
	if err != nil {
		return nil, "", apperr.Wrap(apperr.RequestInvalid, err, "The cursor is unreadable.")
	}
	var page []Workflow
	size := 0
	for {
		// One more than asked tells whether another page follows.
		wanted := min(limit+1-len(page), listBatch)
		batch, err := s.store.List(ctx, userID, before, wanted)
		if err != nil {
			return nil, "", storeError(err)
		}
		for _, w := range batch {
			size += proto.Size(w.Graph) + workflowBytes
			if len(page) == limit || (len(page) > 0 && size > maxPageBytes) {
				return page, formatCursor(page[len(page)-1]), nil
			}
			page = append(page, w)
		}
		if len(batch) < wanted {
			return page, "", nil
		}
		last := page[len(page)-1]
		before = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
}

func (c Change) enables() bool { return c.Enabled != nil && *c.Enabled }

// violations lists the texts of c that cannot be saved.
func (c Change) violations() []*workflowv1.Violation {
	var found []*workflowv1.Violation
	if c.Name != nil {
		switch length := utf8.RuneCountInString(*c.Name); {
		case length == 0:
			found = append(found, violation("/name", apperr.ValidationRequired, "A name is required."))
		case length > maxNameLength:
			found = append(found, violation("/name", apperr.ValidationTooLong, "A name is at most 100 characters."))
		// PostgreSQL stores no U+0000 in text.
		case strings.ContainsRune(*c.Name, 0):
			found = append(found, violation("/name", apperr.ValidationInvalid, "The name holds a null character."))
		}
	}
	if c.Description != nil {
		switch {
		case utf8.RuneCountInString(*c.Description) > maxDescriptionLength:
			found = append(found, violation("/description", apperr.ValidationTooLong, "A description is at most 280 characters."))
		case strings.ContainsFunc(*c.Description, unicode.IsControl):
			found = append(found, violation("/description", apperr.ValidationInvalid, "The description holds a control character."))
		}
	}
	return found
}

func violation(field string, code apperr.Code, message string) *workflowv1.Violation {
	return &workflowv1.Violation{Field: field, Code: string(code), Message: message}
}

// servicePointer is the JSON Pointer of the service of a node, in a body with its graph.
func servicePointer(node int) string { return fmt.Sprintf("/graph/nodes/%d/serviceId", node) }

// pageSize is the number of items of a page, DefaultLimit when limit is 0.
func pageSize(limit int) (int, error) {
	if limit == 0 {
		return DefaultLimit, nil
	}
	if limit < 1 || limit > MaxLimit {
		return 0, apperr.New(apperr.RequestInvalid, "The limit is between 1 and 100.")
	}
	return limit, nil
}

// check refuses a change or a graph that cannot be saved.
func (s *Service) check(ctx context.Context, change Change, graph *workflowv1.Graph) error {
	violations := change.violations()
	found, err := s.validator.Validate(ctx, graph)
	if err != nil {
		return err
	}
	violations = append(violations, found...)
	if len(violations) == 0 {
		return nil
	}
	return &InvalidGraphError{Violations: violations[:min(len(violations), validation.MaxViolations)]}
}

// sendHook gives engine the whole state of the hook of w.
func (s *Service) sendHook(ctx context.Context, w Workflow) error {
	// The state is committed: a caller that gave up must not leave engine behind.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.timeouts.Engine)
	defer cancel()
	req := &enginev1.SetHookRequest{
		WorkflowId:        w.ID.String(),
		Revision:          w.Revision,
		UserId:            w.UserID.String(),
		WorkflowVersionId: w.VersionID.String(),
		Enabled:           w.Enabled,
	}
	if node := triggerOf(w.Graph); node != nil {
		req.TriggerNodeId, req.ProviderId = node.GetId(), node.GetProviderId()
		req.TriggerId, req.Params = node.GetComponentId(), node.GetParams()
	}
	if _, err := s.hooks.SetHook(ctx, req); err != nil {
		return apperr.Wrap(apperr.ServerUnavailable, fmt.Errorf("set the hook of workflow %s: %w", w.ID, err),
			"The workflow is saved but engine was not told: repeat the request.")
	}
	return nil
}

// triggerOf is the only trigger of a valid graph.
func triggerOf(graph *workflowv1.Graph) *workflowv1.Node {
	for _, node := range graph.GetNodes() {
		if node.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER {
			return node
		}
	}
	return nil
}

// now has the precision of PostgreSQL, so that a saved time reads back equal.
func (s *Service) now() time.Time { return s.clock.Now().UTC().Truncate(time.Microsecond) }

// storeError is the answer for an error of the store.
func storeError(err error) error {
	var known *apperr.Error
	switch {
	case errors.Is(err, ErrNotFound):
		return apperr.New(apperr.WorkflowNotFound, "No such workflow.")
	case errors.As(err, &known):
		return err
	}
	return apperr.Wrap(apperr.ServerUnavailable, err, "The workflows cannot be read or written.")
}

// A cursor is the creation time in microseconds, then the id.
const cursorBytes = 8 + 16

func formatCursor(w Workflow) string {
	b := binary.BigEndian.AppendUint64(nil, uint64(w.CreatedAt.UnixMicro()))
	return base64.RawURLEncoding.EncodeToString(append(b, w.ID[:]...))
}

func parseCursor(cursor string) (*Cursor, error) {
	if cursor == "" {
		return nil, nil //nolint:nilnil // no cursor is the first page
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(b) != cursorBytes {
		return nil, errors.New("not a cursor of this list")
	}
	created := time.UnixMicro(int64(binary.BigEndian.Uint64(b))).UTC() //nolint:gosec // G115: the range is checked next
	// PostgreSQL refuses a time far out of this range.
	if created.Year() < 1970 || created.Year() > 9999 {
		return nil, errors.New("not a cursor of this list")
	}
	return &Cursor{CreatedAt: created, ID: uuid.UUID(b[8:])}, nil
}
