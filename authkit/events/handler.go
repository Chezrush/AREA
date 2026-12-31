package events

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"
)

// Pending is a written event, with what is needed to handle it.
type Pending struct {
	Event
	Email   string
	Locale  string // language of the account, when the event is read
	Handled bool
}

// Store reads the written events.
type Store interface {
	// Event returns storage.ErrNotFound when the event or its account is gone.
	Event(ctx context.Context, id uuid.UUID) (Pending, error)
	MarkEventHandled(ctx context.Context, id uuid.UUID, now time.Time) error
}

// Mailer sends the e-mail of an event. Its errors must not name the recipient: they are kept.
type Mailer interface {
	SendEvent(ctx context.Context, to, locale string, e Event) error
}

// Clock tells the time.
type Clock interface {
	Now() time.Time
}

const (
	// markTimeout bounds the record of a sent e-mail. The server counts on it in the time it gives
	// a job and in the time it takes to stop.
	markTimeout  = 2 * time.Second
	markAttempts = 3
	markBackoff  = 100 * time.Millisecond
)

// Handler does what an event asks for.
type Handler struct {
	store       Store
	mailer      Mailer
	clock       Clock
	sendTimeout time.Duration
}

// NewHandler returns a handler. sendTimeout bounds one e-mail.
func NewHandler(store Store, mailer Mailer, clock Clock, sendTimeout time.Duration) *Handler {
	return &Handler{store: store, mailer: mailer, clock: clock, sendTimeout: sendTimeout}
}

// Handle sends the e-mail of an event: an event already handled, or gone with its account, is left
// alone. An error asks for a retry. Delivery is at least once: the e-mail can be sent again when
// the SMTP reply that accepts it is lost, or when the sending cannot be recorded (the process
// stops, or the store stays down).
func (h *Handler) Handle(ctx context.Context, id uuid.UUID) error {
	pending, err := h.store.Event(ctx, id)
	if errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("events: %w", err)
	}
	if pending.Handled {
		return nil
	}
	sendCtx, cancel := context.WithTimeout(ctx, h.sendTimeout)
	defer cancel()
	if err := h.mailer.SendEvent(sendCtx, pending.Email, pending.Locale, pending.Event); err != nil {
		return fmt.Errorf("events: %s: %w", pending.Kind, err)
	}
	if err := h.markHandled(ctx, id); err != nil {
		return fmt.Errorf("events: %w", err)
	}
	return nil
}

// markHandled records a sent e-mail, which a retry would send again: it outlives a job that is
// being stopped, and tries a few times.
func (h *Handler) markHandled(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), markTimeout)
	defer cancel()
	var err error
	for attempt := range markAttempts {
		if err = h.store.MarkEventHandled(ctx, id, h.clock.Now()); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(markBackoff << attempt):
		}
	}
	return err
}
