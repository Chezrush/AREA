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
	maxNameLength = 100
	maxKeyLength  = 255

	// DefaultLimit and MaxLimit bound a page of List.
	DefaultLimit = 20
	// MaxLimit is the largest page a caller may ask for.
	MaxLimit = 100
	// maxPageBytes keeps a page below gRPC's default message limit of 4 MiB.
	maxPageBytes = 3 << 20
	// workflowBytes is more than what a workflow weighs besides its graph.
	workflowBytes = 1 << 10
	// listBatch bounds the graphs that List holds beyond a full page.
	listBatch = 25

	// DefaultMaxPerUser is how many workflows a user may have, unless LimitPerUser changes it.
	DefaultMaxPerUser = 100

	// A new workflow runs without a second request; SetEnabled turns it off.
	enabledAtCreation = true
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
	Enabled    bool
	// Version and VersionID are those of the current version.
	Version   int32
	VersionID uuid.UUID
	// Revision orders the hook states sent to engine.
	Revision             int64
	Graph                *workflowv1.Graph
	CreatedAt, UpdatedAt time.Time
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
	// Update saves the next version and raises the revision.
	Update(ctx context.Context, userID, id uuid.UUID, name string, graph *workflowv1.Graph, versionID uuid.UUID, now time.Time) (Workflow, error)
	// SetEnabled raises the revision, even when the state does not change.
	SetEnabled(ctx context.Context, userID, id uuid.UUID, enabled bool, now time.Time) (Workflow, error)
	// Delete removes the workflow only if it is still at revision.
	Delete(ctx context.Context, userID, id uuid.UUID, revision int64) (bool, error)
	Get(ctx context.Context, userID, id uuid.UUID) (Workflow, error)
	Version(ctx context.Context, userID, versionID uuid.UUID) (Version, error)
	// List returns at most limit workflows, newest first, after before.
	List(ctx context.Context, userID uuid.UUID, before *Cursor, limit int) ([]Workflow, error)
}

// Validator checks a graph and returns the rules it breaks.
type Validator interface {
	Validate(ctx context.Context, graph *workflowv1.Graph) ([]*workflowv1.Violation, error)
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
	store       Store
	validator   Validator
	hooks       Hooks
	clock       Clock
	hookTimeout time.Duration
	maxPerUser  int
}

// New returns the use cases; each SetHook waits at most hookTimeout.
func New(store Store, validator Validator, hooks Hooks, c Clock, hookTimeout time.Duration) *Service {
	return &Service{store: store, validator: validator, hooks: hooks, clock: c, hookTimeout: hookTimeout, maxPerUser: DefaultMaxPerUser}
}

// LimitPerUser sets how many workflows a user may have. Call it before serving.
func (s *Service) LimitPerUser(limit int) { s.maxPerUser = limit }

// Create saves a new workflow as version 1. With a key, repeating the call
// creates nothing and returns the first result.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, name string, graph *workflowv1.Graph, key string) (Workflow, error) {
	var idempotency *Key
	if key != "" {
		if utf8.RuneCountInString(key) > maxKeyLength || strings.ContainsRune(key, 0) {
			return Workflow{}, apperr.New(apperr.RequestInvalid, "The idempotency key is at most 255 characters, without a null one.")
		}
		content, err := proto.MarshalOptions{Deterministic: true}.Marshal(&workflowv1.CreateRequest{Name: name, Graph: graph})
		if err != nil {
			return Workflow{}, fmt.Errorf("digest the request: %w", err)
		}
		idempotency = &Key{Value: key, Digest: crypto.Digest(content)}
		// Before the checks: a catalogue changed since must not refuse a replay.
		if first, found, err := s.replay(ctx, userID, name, graph, *idempotency); found || err != nil {
			return first, err
		}
	}
	if err := s.check(ctx, name, graph); err != nil {
		return Workflow{}, err
	}

	now := s.now()
	w := Workflow{
		ID: uuid.NewV7(), UserID: userID, Name: name, Enabled: enabledAtCreation,
		Version: 1, VersionID: uuid.NewV7(), Revision: 1, Graph: graph, CreatedAt: now, UpdatedAt: now,
	}
	switch err := s.store.Create(ctx, w, idempotency, s.maxPerUser); {
	case errors.Is(err, ErrKeyBusy):
		return Workflow{}, apperr.New(apperr.IdempotencyInProgress, "The first request with this key is still running.")
	case errors.Is(err, ErrKeyUsed):
		// Another call committed since the first look.
		first, found, err := s.replay(ctx, userID, name, graph, *idempotency)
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
func (s *Service) replay(ctx context.Context, userID uuid.UUID, name string, graph *workflowv1.Graph, key Key) (Workflow, bool, error) {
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
	current, err := s.store.Get(ctx, userID, first.WorkflowID)
	switch {
	case err == nil:
		if err := s.sendHook(ctx, current); err != nil {
			return Workflow{}, false, err
		}
	case !errors.Is(err, ErrNotFound):
		return Workflow{}, false, storeError(err)
	}
	return Workflow{
		ID: first.WorkflowID, UserID: userID, Name: name, Enabled: enabledAtCreation,
		Version: 1, VersionID: first.VersionID, Revision: 1, Graph: graph,
		CreatedAt: first.CreatedAt, UpdatedAt: first.CreatedAt,
	}, true, nil
}

// Update saves the name and the graph as the next version.
func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, name string, graph *workflowv1.Graph) (Workflow, error) {
	// Before the checks: another user's workflow is not found, whatever is sent for it.
	if _, err := s.Get(ctx, userID, id); err != nil {
		return Workflow{}, err
	}
	if err := s.check(ctx, name, graph); err != nil {
		return Workflow{}, err
	}
	w, err := s.store.Update(ctx, userID, id, name, graph, uuid.NewV7(), s.now())
	if err != nil {
		return Workflow{}, storeError(err)
	}
	return w, s.sendHook(ctx, w)
}

// SetEnabled enables or disables a workflow without creating a version.
func (s *Service) SetEnabled(ctx context.Context, userID, id uuid.UUID, enabled bool) (Workflow, error) {
	w, err := s.store.SetEnabled(ctx, userID, id, enabled, s.now())
	if err != nil {
		return Workflow{}, storeError(err)
	}
	return w, s.sendHook(ctx, w)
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
	// Another deletion may have finished first; any other change keeps the workflow.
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
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < 1 || limit > MaxLimit {
		return nil, "", apperr.New(apperr.RequestInvalid, "The limit is between 1 and 100.")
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

// check refuses a name or a graph that cannot be saved.
func (s *Service) check(ctx context.Context, name string, graph *workflowv1.Graph) error {
	var violations []*workflowv1.Violation
	refuseName := func(code apperr.Code, message string) {
		violations = append(violations, &workflowv1.Violation{Field: "/name", Code: string(code), Message: message})
	}
	switch length := utf8.RuneCountInString(name); {
	case length == 0:
		refuseName(apperr.ValidationRequired, "A name is required.")
	case length > maxNameLength:
		refuseName(apperr.ValidationTooLong, "A name is at most 100 characters.")
	// PostgreSQL stores no U+0000 in text.
	case strings.ContainsRune(name, 0):
		refuseName(apperr.ValidationInvalid, "The name holds a null character.")
	}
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
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.hookTimeout)
	defer cancel()
	req := &enginev1.SetHookRequest{
		WorkflowId:        w.ID.String(),
		Revision:          w.Revision,
		UserId:            w.UserID.String(),
		WorkflowVersionId: w.VersionID.String(),
		Enabled:           w.Enabled,
	}
	for _, node := range w.Graph.GetNodes() {
		if node.GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER {
			req.TriggerNodeId, req.ProviderId = node.GetId(), node.GetProviderId()
			req.TriggerId, req.Params = node.GetComponentId(), node.GetParams()
		}
	}
	if _, err := s.hooks.SetHook(ctx, req); err != nil {
		return apperr.Wrap(apperr.ServerUnavailable, fmt.Errorf("set the hook of workflow %s: %w", w.ID, err),
			"The workflow is saved but engine was not told: repeat the request.")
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
