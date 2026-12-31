package google_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: google.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	p := built.GetProviders()[0]
	if p.GetId() != "google" || p.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 ||
		len(p.GetActions()) == 0 || len(p.GetReactions()) == 0 {
		t.Fatalf("provider = %v", p)
	}
}

func TestAccount(t *testing.T) {
	f := &fake{}
	account, err := google.Account(context.Background(), f.client(t), "access")
	if err != nil || account != (catalog.Account{ID: "ada@example.com", Label: "ada@example.com"}) {
		t.Fatalf("account = %+v, %v", account, err)
	}
	if got := f.received()[0]; got.authorization != "Bearer access" {
		t.Errorf("request = %+v", got)
	}
	_, err = google.Account(context.Background(), (&fake{status: http.StatusOK, answer: `{}`}).client(t), "access")
	if err == nil {
		t.Error("an answer without address is accepted")
	}
}

func poller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	client := f.client(t)
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := google.NewEmail(context.Background(), catalog.Call{Client: client, AccessToken: "access"}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func ids(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, event.ExternalID)
	}
	return got
}

func TestNewEmail(t *testing.T) {
	f := &fake{}
	f.receive(email{id: "old"})
	poll := poller(t, f)
	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %v", ids(first))
	}

	f.receive(email{id: "one", from: "=?utf-8?q?Gr=C3=A2ce?= <g@example.com>", subject: "Hello\r\nBcc: x@example.com"})
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: "one",
		OccurredAt: time.UnixMilli(1797242400000).UTC(),
		Outputs: map[string]any{
			"message_id": "one", "from": "Grâce <g@example.com>", "subject": "Hello  Bcc: x@example.com",
			"received_at": time.UnixMilli(1797242400000).UTC().Format(time.RFC3339),
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("an email is returned twice: %v", ids(again))
	}
}

func TestNewEmailGoesOnWhereItStopped(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	batch := poll(nil)
	var want, got []string
	for i := range 90 {
		id := fmt.Sprint(i)
		f.receive(email{id: id})
		want = append(want, id)
	}
	for polls := 0; polls == 0 || batch.HasMore; polls++ {
		if polls > 10 {
			t.Fatal("the polls never end")
		}
		batch = poll(batch.Cursor)
		if len(batch.Events) > 20 {
			t.Errorf("%d emails in one poll", len(batch.Events))
		}
		got = append(got, ids(batch)...)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewEmailSkipsADeletedOne(t *testing.T) {
	f := &fake{deleted: []string{"gone"}}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	f.receive(email{id: "gone"}, email{id: "kept"})
	if diff := cmp.Diff([]string{"kept"}, ids(poll(cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewEmailStartsAgainWhenTheHistoryIsGone(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	f.receive(email{id: "missed"})
	f.expired = true
	batch := poll(cursor)
	if len(batch.Events) != 0 {
		t.Errorf("events = %v", ids(batch))
	}
	f.expired = false
	f.receive(email{id: "seen"})
	if diff := cmp.Diff([]string{"seen"}, ids(poll(batch.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func create(client *http.Client, key string, params map[string]any) (map[string]any, error) {
	return google.CreateEvent(context.Background(), catalog.Call{Client: client, AccessToken: "access", Params: params}, key)
}

func meeting() map[string]any {
	return map[string]any{"title": "Meeting", "start": "2026-12-31T23:45:00+01:00"}
}

func TestCreateEventOncePerKey(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	first, err := create(client, "run:node", meeting())
	if err != nil {
		t.Fatal(err)
	}
	again, err := create(client, "run:node", meeting())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(first, again); diff != "" || first["url"] == nil || len(f.events) != 1 {
		t.Errorf("outputs differ or %d events: %v %s", len(f.events), first, diff)
	}
	id := fmt.Sprint(first["event_id"])
	want := `{"id":"` + id + `","summary":"Meeting","start":{"dateTime":"2026-12-31T23:45:00+01:00"},"end":{"dateTime":"2027-01-01T00:15:00+01:00"}}`
	if diff := cmp.Diff(want, f.events[id]); diff != "" {
		t.Errorf("body (-want +got):\n%s", diff)
	}
	params := meeting()
	params["duration_minutes"], params["description"] = float64(60), "Notes"
	other, err := create(client, "run:other", params)
	if err != nil || other["event_id"] == first["event_id"] {
		t.Fatalf("outputs = %v, %v", other, err)
	}
	if body := f.events[fmt.Sprint(other["event_id"])]; !strings.Contains(body, `"description":"Notes"`) ||
		!strings.Contains(body, `"end":{"dateTime":"2027-01-01T00:45:00+01:00"}`) {
		t.Errorf("body = %s", body)
	}
}

func TestCreateEventDeletedMeanwhile(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	if _, err := create(client, "key", meeting()); err != nil {
		t.Fatal(err)
	}
	f.cancelled = true
	outputs, err := create(client, "key", meeting())
	if outputs != nil || apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}

func TestHeadersLoseTheCharactersThatBreakOrReorderText(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	f.receive(email{id: "one", subject: "a\u2028b\u2029c\u202ad\u202ee\u2066f\u2069g\u200dh"})
	batch := poll(cursor)
	if len(batch.Events) != 1 || batch.Events[0].Outputs["subject"] != "a b c d e f g\u200dh" {
		t.Errorf("events = %+q", fmt.Sprint(batch.Events))
	}
}

func TestCreateEventAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := create((&fake{status: http.StatusOK, answer: "<html>"}).client(t), "key", meeting())
	if err != nil || outputs["event_id"] == nil || outputs["url"] != nil {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}

func TestCreateEventWithoutAStartSendsNothing(t *testing.T) {
	f := &fake{}
	_, err := create(f.client(t), "key", map[string]any{"title": "Meeting", "start": "tomorrow"})
	if apperr.From(err).Code != apperr.WorkflowInvalidParam || len(f.received()) != 0 {
		t.Errorf("error = %v, requests = %v", err, f.received())
	}
}

func TestFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			var limited catalog.RateLimitedError
			return errors.As(err, &limited) && limited.RetryAfter == want
		}
	}
	refusal := func(answer string) *fake { return &fake{status: http.StatusForbidden, answer: answer} }
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"revoked token": {
			&fake{status: http.StatusUnauthorized},
			func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) },
		},
		"missing permission": {&fake{status: http.StatusForbidden, answer: `{"error":{"errors":[{"reason":"insufficientPermissions"}]}}`}, code(apperr.ProviderRejected)},
		"limit as 403":       {&fake{status: http.StatusForbidden, answer: `{"error":{"errors":[{"reason":"userRateLimitExceeded"}]}}`}, waits(30 * time.Second)},
		"quota":              {refusal(`{"error":{"errors":[{"reason":"quotaExceeded"}]}}`), waits(30 * time.Second)},
		"project limit":      {refusal(`{"error":{"errors":[{"reason":"rateLimitExceeded"}]}}`), waits(30 * time.Second)},
		"daily limit":        {refusal(`{"error":{"errors":[{"reason":"dailyLimitExceeded"}]}}`), waits(30 * time.Second)},
		"limit detail":       {refusal(`{"error":{"details":[{"reason":"RATE_LIMIT_EXCEEDED"}]}}`), waits(30 * time.Second)},
		"exhausted":          {refusal(`{"error":{"status": "RESOURCE_EXHAUSTED"}}`), waits(30 * time.Second)},
		"limit":              {&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "12"}}, waits(12 * time.Second)},
		"outage":             {&fake{status: http.StatusBadGateway}, code(apperr.ProviderUnavailable)},
		"bad request":        {&fake{status: http.StatusBadRequest}, code(apperr.ProviderRejected)},
	} {
		t.Run(name, func(t *testing.T) {
			client := test.fake.client(t)
			_, pollErr := google.NewEmail(context.Background(), catalog.Call{Client: client, AccessToken: "secret-token"}, nil)
			_, startingErr := google.EventStarting(context.Background(), catalog.Call{Client: client, AccessToken: "secret-token", Now: at(0)}, nil)
			_, fileErr := google.NewFile(context.Background(), catalog.Call{Client: client, AccessToken: "secret-token", Params: map[string]any{"folder": watchedFolder}}, nil)
			_, sendErr := sendEmail(client, "ada@example.com", "Subject", "text")
			_, rowErr := addRow(client, nil)
			_, createErr := create(client, "key", meeting())
			for kind, err := range map[string]error{"row": rowErr, "send": sendErr, "file": fileErr, "starting": startingErr, "poll": pollErr, "create": createErr} {
				if err == nil || !test.want(err) || strings.Contains(err.Error(), "secret-token") {
					t.Errorf("%s error = %v", kind, err)
				}
			}
		})
	}
}

type transport func() (*http.Response, error)

func (t transport) RoundTrip(*http.Request) (*http.Response, error) { return t() }

type tooLarge struct{}

func (tooLarge) Read([]byte) (int, error) { return 0, egress.ErrResponseTooLarge }

func TestUnreachableOrUnreadable(t *testing.T) {
	answer := func(body io.Reader) transport {
		return func() (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(body)}, nil
		}
	}
	for name, test := range map[string]struct {
		transport transport
		want      apperr.Code
	}{
		"network":    {func() (*http.Response, error) { return nil, errors.New("connection reset") }, apperr.ProviderUnavailable},
		"unreadable": {answer(strings.NewReader("<html>")), apperr.ProviderUnavailable},
		"oversized":  {answer(tooLarge{}), apperr.ProviderRejected},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := google.NewEmail(context.Background(), catalog.Call{Client: &http.Client{Transport: test.transport}}, nil)
			if apperr.From(err).Code != test.want {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestNewEmailReadsOnceAndStopsAtItsPageBound(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	// Many history records of one email: the bound on emails is never reached.
	for range 90 {
		f.receive(email{id: "same"})
	}
	batch := poll(cursor)
	if diff := cmp.Diff([]string{"same"}, ids(batch)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if !batch.HasMore {
		t.Error("the pages left unread are forgotten")
	}
}

func TestNewEmailKeepsTheCursorWhenAnEmailFails(t *testing.T) {
	f := &fake{broken: []string{"broken"}}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	f.receive(email{id: "kept"}, email{id: "broken"})
	batch, err := google.NewEmail(context.Background(), catalog.Call{Client: f.client(t), AccessToken: "access"}, cursor)
	if err == nil || len(batch.Cursor) != 0 || len(batch.Events) != 0 {
		t.Fatalf("NewEmail() = %+v, %v, want an error and nothing else", batch, err)
	}
}

func TestNewEmailReportsAFailureOfTheHistory(t *testing.T) {
	f := &fake{}
	cursor := poller(t, f)(nil).Cursor
	f.status = http.StatusInternalServerError
	batch, err := google.NewEmail(context.Background(), catalog.Call{Client: f.client(t), AccessToken: "access"}, cursor)
	if err == nil || len(batch.Cursor) != 0 {
		t.Fatalf("NewEmail() = %+v, %v, want an error and no cursor", batch, err)
	}
}
