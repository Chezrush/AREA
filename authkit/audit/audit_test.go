package audit_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/csv"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/authkit/audit"
)

var now = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

type clock struct{}

func (clock) Now() time.Time { return now.Add(500 * time.Nanosecond) }

// store records what it is asked and returns its pages in order.
type store struct {
	written []audit.Entry
	queries []audit.Query
	pages   [][]audit.Entry
	err     error
	readErr error
}

func (s *store) AppendAudit(_ context.Context, e audit.Entry) error {
	s.written = append(s.written, e)
	return s.err
}

func (s *store) AuditEntries(_ context.Context, q audit.Query) ([]audit.Entry, error) {
	s.queries = append(s.queries, q)
	if len(s.pages) == 0 {
		return nil, s.readErr
	}
	page := s.pages[0]
	s.pages = s.pages[1:]
	return page, s.readErr
}

func valid() audit.Entry {
	return audit.Entry{Actor: uuid.NewV7(), Operation: "admin.users.disable", Outcome: audit.Succeeded}
}

func entries(n int) []audit.Entry {
	list := make([]audit.Entry, n)
	for i := range list {
		list[i] = valid()
		list[i].ID, list[i].OccurredAt = uuid.NewV7(), now.Add(-time.Duration(i+1)*time.Minute)
	}
	return list
}

// TestEntryHoldsNoBodyNorSecret fails when a field is added: it must not be able to carry a
// password, a token or a body.
func TestEntryHoldsNoBodyNorSecret(t *testing.T) {
	var got []string
	for field := range reflect.TypeFor[audit.Entry]().Fields() {
		got = append(got, field.Name)
	}
	want := []string{
		"ID", "OccurredAt", "Actor", "NoActor", "Subject", "AssistedSession",
		"Operation", "Target", "Outcome", "RequestID", "Approver", "Reason",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}

func TestRecordStampsAndWrites(t *testing.T) {
	s := &store{}
	in := valid()
	in.ID, in.OccurredAt = uuid.NewV7(), now.Add(-time.Hour) // neither is the caller's to choose
	in.Reason = "ticket 12\nrequested by the user"
	got, err := audit.New(s, clock{}).Record(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == in.ID || got.ID == uuid.Nil() || !got.OccurredAt.Equal(now) {
		t.Fatalf("identifier %s, time %s", got.ID, got.OccurredAt)
	}
	if diff := cmp.Diff([]audit.Entry{got}, s.written); diff != "" {
		t.Fatalf("written (-want +got):\n%s", diff)
	}
}

func TestRecordRefusesAndFails(t *testing.T) {
	for name, change := range map[string]func(*audit.Entry){
		"no actor":            func(e *audit.Entry) { e.Actor = uuid.Nil() },
		"actor and NoActor":   func(e *audit.Entry) { e.NoActor = true },
		"no operation":        func(e *audit.Entry) { e.Operation = "" },
		"operation sentence":  func(e *audit.Entry) { e.Operation = "disable the user" },
		"e-mail as target":    func(e *audit.Entry) { e.Target = "ada@example.org" },
		"long target":         func(e *audit.Entry) { e.Target = strings.Repeat("a", 201) },
		"outcome":             func(e *audit.Entry) { e.Outcome = "ok" },
		"request identifier":  func(e *audit.Entry) { e.RequestID = "a b" },
		"long reason":         func(e *audit.Entry) { e.Reason = strings.Repeat("é", 1001) },
		"reason with NUL":     func(e *audit.Entry) { e.Reason = "a\x00" },
		"reason not in UTF-8": func(e *audit.Entry) { e.Reason = "\xff" },
	} {
		s := &store{}
		e := valid()
		change(&e)
		if _, err := audit.New(s, clock{}).Record(t.Context(), e); !errors.Is(err, audit.ErrInvalid) || len(s.written) != 0 {
			t.Errorf("%s: err = %v, written %d", name, err, len(s.written))
		}
	}
	anonymous := audit.Entry{NoActor: true, Operation: "auth.staff_sign_in", Outcome: audit.Denied}
	if _, err := audit.New(&store{}, clock{}).Record(t.Context(), anonymous); err != nil {
		t.Errorf("no actor: %v", err)
	}
	undated := valid()
	if err := undated.Validate(); !errors.Is(err, audit.ErrInvalid) {
		t.Errorf("no time: %v", err)
	}
	boom := errors.New("boom")
	if _, err := audit.New(&store{err: boom}, clock{}).Record(t.Context(), valid()); !errors.Is(err, boom) {
		t.Errorf("store: %v", err)
	}
}

func TestListPagesWithACursor(t *testing.T) {
	all := entries(3)
	s := &store{pages: [][]audit.Entry{all, all[2:]}}
	log := audit.New(s, clock{})
	first, err := log.List(t.Context(), audit.Filter{Operation: "x"}, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(all[:2], first.Entries); diff != "" || first.Next == "" {
		t.Fatalf("next %q, first page (-want +got):\n%s", first.Next, diff)
	}
	second, err := log.List(t.Context(), audit.Filter{Operation: "x"}, first.Next, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Entries) != 1 || second.Next != "" {
		t.Fatalf("second page %d entries, next %q", len(second.Entries), second.Next)
	}
	period := audit.Filter{Operation: "x", Since: now.Add(-audit.DefaultPeriod), Until: now}
	want := []audit.Query{
		{Filter: period, BeforeTime: now, Limit: 3},
		{Filter: period, BeforeTime: all[1].OccurredAt, BeforeID: all[1].ID, Limit: 3},
	}
	if diff := cmp.Diff(want, s.queries); diff != "" {
		t.Fatalf("queries (-want +got):\n%s", diff)
	}
}

func TestListRefusesAndFails(t *testing.T) {
	log := audit.New(&store{}, clock{})
	for name, call := range map[string]func() error{
		"negative limit": func() error { _, err := log.List(t.Context(), audit.Filter{}, "", -1); return err },
		"large limit":    func() error { _, err := log.List(t.Context(), audit.Filter{}, "", 101); return err },
		"cursor":         func() error { _, err := log.List(t.Context(), audit.Filter{}, "!!", 0); return err },
		"short cursor":   func() error { _, err := log.List(t.Context(), audit.Filter{}, "YWJj", 0); return err },
		"empty period": func() error {
			_, err := log.List(t.Context(), audit.Filter{Since: now, Until: now}, "", 0)
			return err
		},
	} {
		if err := call(); !errors.Is(err, audit.ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	boom := errors.New("boom")
	if _, err := audit.New(&store{readErr: boom}, clock{}).List(t.Context(), audit.Filter{}, "", 0); !errors.Is(err, boom) {
		t.Errorf("store: %v", err)
	}
}

func TestExportRecordsItselfThenStreamsEveryBatch(t *testing.T) {
	all := entries(501)
	all[0].Reason, all[0].Target, all[0].Subject = "=HYPERLINK(1)", "-x", uuid.NewV7()
	s := &store{pages: [][]audit.Entry{all[:500], all[500:]}}
	actor := uuid.NewV7()
	var out bytes.Buffer
	if err := audit.New(s, clock{}).Export(t.Context(), actor, "req-1", audit.Filter{Until: now.Add(time.Hour)}, &out); err != nil {
		t.Fatal(err)
	}
	if len(s.written) != 1 || s.written[0].Operation != audit.ExportOperation || s.written[0].Actor != actor || s.written[0].RequestID != "req-1" {
		t.Fatalf("own entry: %+v", s.written)
	}
	// The end is brought back to now, so that the entry of the export is left out.
	if len(s.queries) != 2 || !s.queries[0].Until.Equal(now) || s.queries[1].BeforeID != all[499].ID {
		t.Fatalf("queries: %d, %+v", len(s.queries), s.queries)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 502 || rows[0][0] != "id" {
		t.Fatalf("rows = %d", len(rows))
	}
	want := []string{
		all[0].ID.String(), "2026-12-28T11:59:00Z", all[0].Actor.String(), all[0].Subject.String(), "",
		"admin.users.disable", "'-x", "succeeded", "", "", "'=HYPERLINK(1)",
	}
	if diff := cmp.Diff(want, rows[1]); diff != "" {
		t.Fatalf("row (-want +got):\n%s", diff)
	}
}

func TestListKeepsTheStartOfTheFirstPage(t *testing.T) {
	s := &store{pages: [][]audit.Entry{entries(2)}}
	moving := &movingClock{at: now}
	log := audit.New(s, moving)
	first, err := log.List(t.Context(), audit.Filter{}, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	moving.at = now.Add(time.Hour)
	if _, err := log.List(t.Context(), audit.Filter{}, first.Next, 1); err != nil {
		t.Fatal(err)
	}
	if !s.queries[1].Since.Equal(s.queries[0].Since) {
		t.Fatalf("start moved from %s to %s", s.queries[0].Since, s.queries[1].Since)
	}
}

type movingClock struct{ at time.Time }

func (c *movingClock) Now() time.Time { return c.at }

// cursor builds one as a client would forge it.
func cursor(since, at int64) string {
	raw := binary.BigEndian.AppendUint64(nil, uint64(since)) //nolint:gosec // any bits, on purpose
	raw = binary.BigEndian.AppendUint64(raw, uint64(at))     //nolint:gosec // any bits, on purpose
	return base64.RawURLEncoding.EncodeToString(append(raw, make([]byte, 16)...))
}

func TestListAndExportRefuseForgedInput(t *testing.T) {
	s := &store{}
	log := audit.New(s, clock{})
	at := now.Add(-time.Hour).UnixMicro()
	for name, c := range map[string]struct {
		filter audit.Filter
		cursor string
	}{
		"time out of range":     {cursor: cursor(at, math.MaxInt64)},
		"start out of range":    {cursor: cursor(math.MinInt64, at)},
		"position before start": {cursor: cursor(at, at-1)},
		"position at the end":   {filter: audit.Filter{Until: now.Add(-time.Hour)}, cursor: cursor(at-1, at)},
		"end out of range":      {filter: audit.Filter{Until: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}},
		"NUL in operation":      {filter: audit.Filter{Operation: "a\x00"}},
		"NUL in target":         {filter: audit.Filter{Target: "a\x00"}},
	} {
		if _, err := log.List(t.Context(), c.filter, c.cursor, 0); !errors.Is(err, audit.ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	err := log.Export(t.Context(), uuid.NewV7(), "", audit.Filter{Target: "a\x00"}, &bytes.Buffer{})
	if !errors.Is(err, audit.ErrInvalid) || len(s.written) != 0 || len(s.queries) != 0 {
		t.Errorf("export: err = %v", err)
	}
}

func TestExportNeutralizesFormulasAfterASeparator(t *testing.T) {
	for value, want := range map[string]string{
		"ok;=cmd|'/C calc'!A0": "ok;'=cmd|'/C calc'!A0",
		"ok\n=1+1":             "ok\n'=1+1",
		"a;  \"+1":             "a;  \"'+1",
		"a\t-1;@x":             "a\t'-1;'@x",
		"\t=1":                 "'\t'=1",
		" =1":                  " '=1",
		"re-opened; a=b":       "re-opened; a=b",
	} {
		e := entries(1)[0]
		e.Reason = value
		var out bytes.Buffer
		if err := audit.New(&store{pages: [][]audit.Entry{{e}}}, clock{}).Export(t.Context(), uuid.NewV7(), "", audit.Filter{}, &out); err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(&out).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if got := rows[1][10]; got != want {
			t.Errorf("%q: cell = %q, want %q", value, got, want)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

func TestExportFailures(t *testing.T) {
	boom := errors.New("boom")
	var out bytes.Buffer

	// Nothing is exported when the export cannot be recorded.
	s := &store{err: boom}
	if err := audit.New(s, clock{}).Export(t.Context(), uuid.NewV7(), "", audit.Filter{}, &out); !errors.Is(err, boom) || out.Len() != 0 || len(s.queries) != 0 {
		t.Errorf("record: err = %v, %d bytes", err, out.Len())
	}
	if err := audit.New(&store{}, clock{}).Export(t.Context(), uuid.Nil(), "", audit.Filter{}, &out); !errors.Is(err, audit.ErrInvalid) {
		t.Errorf("no actor: %v", err)
	}
	s = &store{}
	if err := audit.New(s, clock{}).Export(t.Context(), uuid.NewV7(), "", audit.Filter{Since: now.Add(time.Hour)}, &out); !errors.Is(err, audit.ErrInvalid) || len(s.written) != 0 {
		t.Errorf("period: %v", err)
	}
	if err := audit.New(&store{readErr: boom}, clock{}).Export(t.Context(), uuid.NewV7(), "", audit.Filter{}, &out); !errors.Is(err, boom) {
		t.Errorf("read: %v", err)
	}
	if err := audit.New(&store{pages: [][]audit.Entry{entries(1)}}, clock{}).Export(t.Context(), uuid.NewV7(), "", audit.Filter{}, brokenWriter{}); err == nil {
		t.Error("write: no error")
	}
}
