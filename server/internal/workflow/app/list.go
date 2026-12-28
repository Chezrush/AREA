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

	"google.golang.org/protobuf/proto"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

const (
	// maxPageBytes keeps a page below gRPC's default message limit of 4 MiB.
	maxPageBytes = 3 << 20
	// workflowBytes is more than what a workflow weighs besides its graph.
	workflowBytes = 4 << 10
	// listBatch bounds the graphs that List holds beyond a full page.
	listBatch = 25
)

// Overview is a workflow without its graph.
type Overview struct {
	ID, VersionID uuid.UUID
	Enabled       bool
	CreatedAt     time.Time
	// Matches tells whether its name or its description contains the text looked
	// for, whatever the case and the accents. True without any.
	Matches bool
	// ProviderIDs are the services it uses, in the order of the nodes, each once.
	ProviderIDs []string
}

// Filter selects the workflows of a list. The zero value selects them all.
type Filter struct {
	// Text is in the name or in the description, whatever the case and the accents,
	// or the workflow uses one of TextProviderIDs.
	Text            string
	TextProviderIDs []string
	// ProviderID is a service that the workflow uses.
	ProviderID string
	State      workflowv1.ListState
}

// Listed is a workflow of a list.
type Listed struct {
	Workflow
	Summary *workflowv1.WorkflowSummary
}

// Page is a part of a list.
type Page struct {
	Items []Listed
	// Next is the cursor of the following page, empty on the last one.
	Next string
	// Counts is set on the first page only.
	Counts *workflowv1.ListCounts
	// Missing is why the summaries and the counts lack something; nil when they
	// are complete.
	Missing error
}

// List returns a page of the workflows of the user, newest first. It may hold
// fewer than limit workflows.
//
// The state of a workflow depends on engine and on connector, so the filters
// apply here, to every workflow of the user, before the graphs of the page are
// read. Each service is asked once for all of them, for a short time: beyond it,
// the page has no attention.
func (s *Service) List(ctx context.Context, userID uuid.UUID, filter Filter, limit int, cursor string) (Page, error) {
	limit, err := pageSize(limit)
	if err != nil {
		return Page{}, err
	}
	// PostgreSQL takes no U+0000 in text.
	if utf8.RuneCountInString(filter.Text) > maxNameLength || strings.ContainsRune(filter.Text, 0) {
		return Page{}, apperr.New(apperr.RequestInvalid, "The text to find has at most 100 characters, without a null one.")
	}
	after, err := parseCursor(cursor, filter)
	if err != nil {
		return Page{}, apperr.Wrap(apperr.RequestInvalid, err, "The cursor is unreadable, or was given for other filters.")
	}
	list, err := s.store.Overviews(ctx, userID, filter.Text)
	if err != nil {
		return Page{}, storeError(err)
	}
	list = slices.DeleteFunc(list, func(o Overview) bool { return !filter.matches(o) })
	known := s.signals(ctx, userID, list)
	if filter.State == workflowv1.ListState_LIST_STATE_ATTENTION && known.err != nil {
		return Page{}, known.err
	}

	page := Page{Missing: known.err}
	if after == nil {
		page.Counts = known.count(list)
	}
	list = slices.DeleteFunc(list, func(o Overview) bool {
		return !known.inState(o, filter.State) || (after != nil && !after.before(o))
	})
	if err := s.fill(ctx, userID, &page, list, known, limit, filter); err != nil {
		return Page{}, err
	}
	return page, nil
}

// fill reads the graphs of the first workflows of list into page.
func (s *Service) fill(ctx context.Context, userID uuid.UUID, page *Page, list []Overview, known signals, limit int, filter Filter) error {
	size := 0
	for batch := range slices.Chunk(list[:min(limit, len(list))], listBatch) {
		ids := make([]uuid.UUID, len(batch))
		for i, o := range batch {
			ids[i] = o.ID
		}
		workflows, err := s.store.List(ctx, userID, ids)
		if err != nil {
			return storeError(err)
		}
		for _, w := range workflows {
			size += proto.Size(w.Graph) + workflowBytes
			if len(page.Items) > 0 && size > maxPageBytes {
				page.Next = formatCursor(page.Items[len(page.Items)-1].Workflow, filter)
				return nil
			}
			page.Items = append(page.Items, Listed{Workflow: w, Summary: known.summary(w)})
		}
	}
	if len(list) > limit {
		last := list[limit-1]
		page.Next = formatCursor(Workflow{ID: last.ID, CreatedAt: last.CreatedAt}, filter)
	}
	return nil
}

// matches applies every filter but State.
func (f Filter) matches(o Overview) bool {
	if f.ProviderID != "" && !slices.Contains(o.ProviderIDs, f.ProviderID) {
		return false
	}
	return o.Matches || slices.ContainsFunc(f.TextProviderIDs, func(id string) bool { return slices.Contains(o.ProviderIDs, id) })
}

// digest tells the filters apart, empty without any. TextProviderIDs follows
// from Text and the catalogue.
func (f Filter) digest() []byte {
	if f.Text == "" && f.ProviderID == "" && f.State == workflowv1.ListState_LIST_STATE_UNSPECIFIED {
		return nil
	}
	return crypto.Digest(fmt.Appendf(nil, "%q %q %d", f.Text, f.ProviderID, f.State))[:filterBytes]
}

// position is the last workflow of a page.
type position struct {
	createdAt time.Time
	id        uuid.UUID
}

// before tells whether o comes after p in a list, newest first.
func (p position) before(o Overview) bool {
	if order := o.CreatedAt.Compare(p.createdAt); order != 0 {
		return order < 0
	}
	return slices.Compare(o.ID[:], p.id[:]) < 0
}

// A cursor is the creation time in microseconds, the id, then the digest of the
// filters.
const (
	positionBytes = 8 + 16
	filterBytes   = 8
)

func formatCursor(w Workflow, filter Filter) string {
	b := binary.BigEndian.AppendUint64(nil, uint64(w.CreatedAt.UnixMicro()))
	return base64.RawURLEncoding.EncodeToString(slices.Concat(b, w.ID[:], filter.digest()))
}

func parseCursor(cursor string, filter Filter) (*position, error) {
	if cursor == "" {
		return nil, nil //nolint:nilnil // no cursor is the first page
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(b) < positionBytes || !slices.Equal(b[positionBytes:], filter.digest()) {
		return nil, errors.New("not a cursor of this list")
	}
	created := time.UnixMicro(int64(binary.BigEndian.Uint64(b))).UTC() //nolint:gosec // G115: the range is checked next
	if created.Year() < 1970 || created.Year() > 9999 {
		return nil, errors.New("not a cursor of this list")
	}
	return &position{createdAt: created, id: uuid.UUID(b[8:positionBytes])}, nil
}
