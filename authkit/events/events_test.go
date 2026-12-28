package events_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
)

var now = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return now }

// fake is the store and the mailer of a handler.
type fake struct {
	pending                    events.Pending
	locale                     string
	markFailures, marks        int // the first markFailures records fail
	readErr, sendErr, markErr  error
	sent, marked               int
	markCanceled, sendDeadline bool
	markDeadline               bool
	cancel                     context.CancelFunc
}

func (f *fake) Event(context.Context, uuid.UUID) (events.Pending, error) { return f.pending, f.readErr }

func (f *fake) MarkEventHandled(ctx context.Context, _ uuid.UUID, _ time.Time) error {
	f.marks++
	_, f.markDeadline = ctx.Deadline()
	f.markCanceled = ctx.Err() != nil
	if f.marks <= f.markFailures {
		return errors.New("store is down")
	}
	if f.markErr == nil {
		f.marked++
	}
	return f.markErr
}

func (f *fake) SendEvent(ctx context.Context, _, locale string, _ events.Event) error {
	f.locale = locale
	_, f.sendDeadline = ctx.Deadline()
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent++
	if f.cancel != nil {
		f.cancel()
	}
	return nil
}

func TestHandle(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name         string
		f            fake
		sent, marked int
		err          error
	}{
		{name: "sends and records", sent: 1, marked: 1},
		{name: "already handled", f: fake{pending: events.Pending{Handled: true}}},
		{name: "gone with its account", f: fake{readErr: storage.ErrNotFound}},
		{name: "unreadable", f: fake{readErr: boom}, err: boom},
		{name: "failed e-mail is not recorded", f: fake{sendErr: boom}, err: boom},
		{name: "record fails", f: fake{markErr: boom}, sent: 1, err: boom},
		{name: "record retried", f: fake{markFailures: 2}, sent: 1, marked: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.f
			err := events.NewHandler(&f, &f, fixedClock{}, time.Second).Handle(t.Context(), uuid.NewV7())
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}
			if f.sent != tt.sent || f.marked != tt.marked {
				t.Fatalf("sent %d, marked %d, want %d, %d", f.sent, f.marked, tt.sent, tt.marked)
			}
			if tt.sent > 0 && !f.sendDeadline {
				t.Fatal("the e-mail has no deadline")
			}
		})
	}
}

func TestHandleRecordsASentEmailWhenTheJobIsStopped(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := &fake{cancel: cancel}
	if err := events.NewHandler(f, f, fixedClock{}, time.Second).Handle(ctx, uuid.NewV7()); err != nil {
		t.Fatal(err)
	}
	if f.marked != 1 || f.markCanceled {
		t.Fatalf("marked %d, with a canceled context %v", f.marked, f.markCanceled)
	}
}

func TestValidate(t *testing.T) {
	valid := func(kind events.Kind) events.Event {
		return events.Event{Kind: kind, UserID: uuid.NewV7(), Key: "k", OccurredAt: now}
	}
	added := valid(events.RoleChanged)
	added.RolesAdded = []string{"support"}
	removed := valid(events.RoleChanged)
	removed.RolesRemoved = []string{"support"}
	noUser, noKey, noTime := valid(events.FactorReset), valid(events.FactorReset), valid(events.FactorReset)
	noUser.UserID, noKey.Key, noTime.OccurredAt = uuid.Nil(), "", time.Time{}

	for name, tt := range map[string]struct {
		event events.Event
		ok    bool
	}{
		"factor reset":          {valid(events.FactorReset), true},
		"factor enabled":        {valid(events.FactorEnabled), true},
		"factor disabled":       {valid(events.FactorDisabled), true},
		"passkey added":         {valid(events.PasskeyAdded), true},
		"passkey removed":       {valid(events.PasskeyRemoved), true},
		"role added":            {added, true},
		"role removed":          {removed, true},
		"role change of no one": {valid(events.RoleChanged), false},
		"unknown kind":          {valid("other"), false},
		"no user":               {noUser, false},
		"no key":                {noKey, false},
		"no time":               {noTime, false},
	} {
		t.Run(name, func(t *testing.T) {
			err := tt.event.Validate()
			if tt.ok != (err == nil) || (!tt.ok && !errors.Is(err, events.ErrInvalid)) {
				t.Fatalf("err = %v, want ok %v", err, tt.ok)
			}
		})
	}
}

func TestHandleTriesTheRecordAFewTimesWithinADeadline(t *testing.T) {
	boom := errors.New("boom")
	f := &fake{markErr: boom, pending: events.Pending{Locale: "fr"}}
	if err := events.NewHandler(f, f, fixedClock{}, time.Second).Handle(t.Context(), uuid.NewV7()); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if f.sent != 1 || f.marks != 3 || !f.markDeadline || f.locale != "fr" {
		t.Fatalf("sent %d, records %d, deadline %v, locale %q", f.sent, f.marks, f.markDeadline, f.locale)
	}
}
