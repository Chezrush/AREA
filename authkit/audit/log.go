package audit

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"time"
	"uuid"
)

// Limits of the reads.
const (
	DefaultPeriod = 30 * 24 * time.Hour // of a filter without a start
	DefaultLimit  = 20                  // of a page (contract § 7)
	MaxLimit      = 100
)

// Filter selects entries. The conditions combine; a zero value selects everything, except for the
// period, which is then the last 30 days.
type Filter struct {
	Actor           uuid.UUID
	Subject         uuid.UUID
	AssistedSession uuid.UUID
	Operation       string    // exact
	Target          string    // exact
	Since           time.Time // included
	Until           time.Time // excluded
}

// Query is a filter with a resolved period and a position, as the store runs it.
type Query struct {
	Filter
	// The entries returned are older than this position, (time, identifier).
	BeforeTime time.Time
	BeforeID   uuid.UUID
	Limit      int
}

// Store keeps the entries. It can add and read them, and nothing else.
type Store interface {
	AppendAudit(ctx context.Context, e Entry) error
	// AuditEntries returns the entries of q, the most recent first.
	AuditEntries(ctx context.Context, q Query) ([]Entry, error)
}

// Clock tells the time.
type Clock interface {
	Now() time.Time
}

// Log runs the use cases. It does not decide who may read or export: the caller asks
// authkit/access for access.AuditRead first.
type Log struct {
	store Store
	clock Clock
}

// New returns the log kept by store.
func New(store Store, clock Clock) *Log {
	return &Log{store: store, clock: clock}
}

// Record writes an entry, dated now, and returns it with its identifier. To write it in the
// transaction of the change it reports, use the adapter of the store instead.
func (l *Log) Record(ctx context.Context, e Entry) (Entry, error) {
	e.ID, e.OccurredAt = uuid.NewV7(), l.now()
	if err := e.Validate(); err != nil {
		return Entry{}, err
	}
	if err := l.store.AppendAudit(ctx, e); err != nil {
		return Entry{}, fmt.Errorf("audit: %w", err)
	}
	return e, nil
}

// Page is a part of a list, and the cursor of the next one, empty at the end.
type Page struct {
	Entries []Entry
	Next    string
}

// List returns the entries of filter, the most recent first. A limit of 0 is the default one.
func (l *Log) List(ctx context.Context, filter Filter, cursor string, limit int) (Page, error) {
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < 0 || limit > MaxLimit {
		return Page{}, invalid("limit")
	}
	var at position
	if cursor != "" {
		var err error
		if at, err = decodeCursor(cursor); err != nil {
			return Page{}, err
		}
		// A default start would move from one page to the next: keep that of the first page.
		if filter.Since.IsZero() {
			filter.Since = at.since
		}
	}
	q, err := l.query(filter)
	if err != nil {
		return Page{}, err
	}
	if cursor != "" {
		if at.time.Before(at.since) || !at.time.Before(q.Until) {
			return Page{}, invalid("cursor")
		}
		q.BeforeTime, q.BeforeID = at.time, at.id
	}
	q.Limit = limit + 1 // one more tells whether a page follows
	entries, err := l.store.AuditEntries(ctx, q)
	if err != nil {
		return Page{}, fmt.Errorf("audit: %w", err)
	}
	if len(entries) <= limit {
		return Page{Entries: entries}, nil
	}
	last := entries[limit-1]
	return Page{Entries: entries[:limit], Next: encodeCursor(position{since: q.Since, time: last.OccurredAt, id: last.ID})}, nil
}

// query checks filter and resolves its period.
func (l *Log) query(filter Filter) (Query, error) {
	// Only what an entry can hold: the store refuses some other bytes with an error of its own.
	if filter.Operation != "" && !operationShape.MatchString(filter.Operation) {
		return Query{}, invalid("operation")
	}
	if !targetShape.MatchString(filter.Target) {
		return Query{}, invalid("target")
	}
	if filter.Until.IsZero() {
		filter.Until = l.now()
	}
	if filter.Since.IsZero() {
		filter.Since = filter.Until.Add(-DefaultPeriod)
	}
	if !storable(filter.Since) || !storable(filter.Until) || !filter.Since.Before(filter.Until) {
		return Query{}, invalid("period")
	}
	return Query{Filter: filter, BeforeTime: filter.Until}, nil
}

// now is the time at the precision of the store, so that a written entry reads back the same.
func (l *Log) now() time.Time { return l.clock.Now().UTC().Truncate(time.Microsecond) }

// storable says whether a time is one that the store and RFC 3339 can hold.
func storable(t time.Time) bool { return t.UTC().Year() >= 1 && t.UTC().Year() <= 9999 }

// position is what a cursor holds: the start of the period and the last entry of a page.
type position struct {
	since, time time.Time
	id          uuid.UUID
}

const cursorSize = 8 + 8 + 16

func encodeCursor(p position) string {
	raw := make([]byte, 0, cursorSize)
	raw = binary.BigEndian.AppendUint64(raw, uint64(p.since.UnixMicro()))
	raw = binary.BigEndian.AppendUint64(raw, uint64(p.time.UnixMicro()))
	return base64.RawURLEncoding.EncodeToString(append(raw, p.id[:]...))
}

func decodeCursor(cursor string) (position, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(raw) != cursorSize {
		return position{}, invalid("cursor")
	}
	micro := func(b []byte) time.Time {
		return time.UnixMicro(int64(binary.BigEndian.Uint64(b))).UTC() //nolint:gosec // the bits that encodeCursor wrote
	}
	p := position{since: micro(raw), time: micro(raw[8:]), id: uuid.UUID(raw[16:])}
	if !storable(p.since) || !storable(p.time) {
		return position{}, invalid("cursor")
	}
	return p, nil
}
