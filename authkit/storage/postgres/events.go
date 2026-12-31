package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ events.Store = (*Store)(nil)

// eventData is the part of an event that depends on its kind.
type eventData struct {
	RolesAdded    []string `json:"roles_added,omitempty"`
	RolesRemoved  []string `json:"roles_removed,omitempty"`
	FactorRemains bool     `json:"factor_remains,omitempty"`
}

// Queue adds the job that handles an event. The server gives it.
type Queue interface {
	// EnqueueTx adds a job that exists only if tx commits.
	EnqueueTx(ctx context.Context, tx pgx.Tx, eventID uuid.UUID) error
}

// Outbox writes events in the transaction of the change they report.
type Outbox struct {
	queue Queue
}

// NewOutbox returns an outbox that has its events handled by queue.
func NewOutbox(queue Queue) *Outbox {
	return &Outbox{queue: queue}
}

// Emit writes e and its job in tx: both exist only if tx commits. An event already written with
// the same kind and key is not written again. The caller rolls tx back on error.
func (o *Outbox) Emit(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(eventData{RolesAdded: e.RolesAdded, RolesRemoved: e.RolesRemoved, FactorRemains: e.FactorRemains})
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	written, err := db.New(tx).CreateOutboxEvent(ctx, db.CreateOutboxEventParams{
		ID:         id(uuid.NewV7()),
		Kind:       string(e.Kind),
		DedupKey:   e.Key,
		UserID:     id(e.UserID),
		Data:       data,
		OccurredAt: timestamp(e.OccurredAt),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("write event: %w", err)
	}
	if err := o.queue.EnqueueTx(ctx, tx, written.Bytes); err != nil {
		return fmt.Errorf("enqueue event: %w", err)
	}
	return nil
}

// Event returns a written event and the address of its account.
func (s *Store) Event(ctx context.Context, eventID uuid.UUID) (events.Pending, error) {
	row, err := s.queries.GetOutboxEvent(ctx, id(eventID))
	if errors.Is(err, pgx.ErrNoRows) {
		return events.Pending{}, storage.ErrNotFound
	}
	if err != nil {
		return events.Pending{}, fmt.Errorf("read event: %w", err)
	}
	e := row.OutboxEvent
	var data eventData
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return events.Pending{}, fmt.Errorf("decode event: %w", err)
	}
	return events.Pending{
		ID:            e.ID.Bytes,
		Kind:          events.Kind(e.Kind),
		UserID:        e.UserID.Bytes,
		Key:           e.DedupKey,
		RolesAdded:    data.RolesAdded,
		RolesRemoved:  data.RolesRemoved,
		FactorRemains: data.FactorRemains,
		OccurredAt:    e.OccurredAt.Time.UTC(),
		Email:         row.Email,
		Locale:        row.Locale,
		Handled:       e.HandledAt.Valid,
	}, nil
}

// MarkEventHandled records that an event needs nothing more.
func (s *Store) MarkEventHandled(ctx context.Context, eventID uuid.UUID, now time.Time) error {
	if err := s.queries.MarkOutboxEventHandled(ctx, db.MarkOutboxEventHandledParams{ID: id(eventID), Now: timestamp(now)}); err != nil {
		return fmt.Errorf("mark event: %w", err)
	}
	return nil
}
