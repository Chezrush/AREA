package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// runManifest declares one action and two reactions, with or without OAuth.
func runManifest(id, auth string) []byte {
	return []byte(`
id: ` + id + `
manifest_version: 1
name: { en: Fake, fr: Factice }
category: dev
display: { mark: Fk, color: cassis }
auth: ` + auth + `
actions:
  - id: new_item
    description: { en: New item, fr: Nouvel élément }
    detection: poll
    interval: { default: 60s, min: 30s }
    params:
      type: object
      required: [list]
      properties:
        list: { type: string, label: { en: List, fr: Liste } }
    outputs: { title: string, seen_at: datetime }
reactions:
  - id: send
    description: { en: Send, fr: Envoyer }
    side_effect: true
    idempotency: none
    params:
      type: object
      required: [text]
      properties:
        text: { type: string, label: { en: Text, fr: Texte }, maxLength: 20 }
    outputs: { message_id: string }
  - id: send_again
    description: { en: Send again, fr: Renvoyer }
    side_effect: true
    idempotency: none
    params:
      type: object
      properties:
        text: { type: string, label: { en: Text, fr: Texte } }
`)
}

// running is a Runner over fake handlers.
type running struct {
	*fixture
	runner *app.Runner
	// poll and execute are what the handlers do.
	poll    func(catalog.Call, []byte) (catalog.Batch, error)
	execute func(context.Context, catalog.Call, string) (map[string]any, error)
	sent    atomic.Int32
}

func newRunning(t *testing.T, settings app.RunSettings) *running {
	t.Helper()
	r := &running{fixture: newFixture(t)}
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) { return catalog.Batch{Cursor: []byte("c1")}, nil }
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
		return map[string]any{"message_id": "m" + strconv.Itoa(int(r.sent.Load()))}, nil
	}
	poll := func(_ context.Context, call catalog.Call, cursor []byte) (catalog.Batch, error) {
		return r.poll(call, cursor)
	}
	send := func(ctx context.Context, call catalog.Call, key string) (map[string]any, error) {
		r.sent.Add(1)
		return r.execute(ctx, call, key)
	}
	account := func(context.Context, *http.Client, string) (catalog.Account, error) { return catalog.Account{}, nil }
	module := func(id, auth string) catalog.Module {
		return catalog.Module{
			Manifest:  runManifest(id, auth),
			Account:   account,
			Actions:   map[string]catalog.Poll{"new_item": poll},
			Reactions: map[string]catalog.Execute{"send": send, "send_again": send},
		}
	}
	oauth := "{ type: oauth2, authorize_url: https://fake.example/a, token_url: https://fake.example/t, client_id_env: A, client_secret_env: B }"
	handlers, err := catalog.Registry([]catalog.Module{module("fake", oauth), module("open", "{ type: none }")})
	if err != nil {
		t.Fatal(err)
	}
	r.runner = app.NewRunner(r.connections, r.store, handlers, settings)
	return r
}

var limits = app.RunSettings{BatchEvents: 100, BatchBytes: 1 << 20, Lease: time.Minute, Retention: 24 * time.Hour}

func (r *running) trigger() app.Component {
	return app.Component{UserID: r.user, ProviderID: "fake", ID: "new_item", Params: map[string]any{"list": "inbox"}}
}

func (r *running) reaction() app.Component {
	return app.Component{UserID: r.user, ProviderID: "fake", ID: "send", Params: map[string]any{"text": "hello"}}
}

func (r *running) mustPoll(t *testing.T, trigger app.Component, cursor []byte) app.Batch {
	t.Helper()
	batch, err := r.runner.Poll(context.Background(), trigger, cursor)
	if err != nil {
		t.Fatalf("Poll(): %v", err)
	}
	return batch
}

func items(ids ...string) []catalog.Event {
	events := make([]catalog.Event, len(ids))
	for i, id := range ids {
		events[i] = catalog.Event{
			ExternalID: id, OccurredAt: time.Unix(int64(i+1), 0),
			Outputs: map[string]any{"title": "title\x00 " + id, "seen_at": time.Unix(0, 0).UTC(), "undeclared": "x"},
		}
	}
	return events
}

func ids(batch app.Batch) string {
	var all []string
	for _, e := range batch.Events {
		all = append(all, e.ExternalID)
	}
	return strings.Join(all, ",")
}

func TestPollAnswersABaselineThenTheEvents(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	var calls []catalog.Call
	var cursors []string
	r.poll = func(call catalog.Call, cursor []byte) (catalog.Batch, error) {
		calls, cursors = append(calls, call), append(cursors, string(cursor))
		return catalog.Batch{Events: items("1"), Cursor: []byte("c" + strconv.Itoa(len(calls))), HasMore: true}, nil
	}

	baseline := r.mustPoll(t, r.trigger(), nil)
	if len(baseline.Events) != 0 || baseline.HasMore || len(baseline.Cursor) == 0 {
		t.Fatalf("baseline: %+v", baseline)
	}
	batch := r.mustPoll(t, r.trigger(), baseline.Cursor)
	if ids(batch) != "1" || !batch.HasMore {
		t.Fatalf("batch: %+v", batch)
	}
	want := map[string]any{"title": "title 1", "seen_at": "1970-01-01T00:00:00Z"}
	if got := batch.Events[0].Outputs.AsMap(); !maps.Equal(got, want) {
		t.Errorf("outputs: %v", got)
	}
	if !slices.Equal(cursors, []string{"", "c1"}) {
		t.Errorf("handler cursors: %q", cursors)
	}
	call := calls[0]
	if !call.Now.Equal(r.clock.Now()) {
		t.Errorf("call time: %v, want %v", call.Now, r.clock.Now())
	}
	if call.AccessToken != "access-1" || call.Secret != webhookURL || call.Client == nil || call.Params["list"] != "inbox" {
		t.Errorf("call: %+v", call)
	}
}

func TestPollAnswersANewBaselineWhenWhatTheCursorIsBoundToChanges(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	var last string
	r.poll = func(_ catalog.Call, cursor []byte) (catalog.Batch, error) {
		last = string(cursor)
		return catalog.Batch{Events: items("1"), Cursor: []byte("c")}, nil
	}
	first := r.mustPoll(t, r.trigger(), nil).Cursor
	wantBaseline := func(what string, trigger app.Component, cursor []byte) {
		t.Helper()
		batch := r.mustPoll(t, trigger, cursor)
		if len(batch.Events) != 0 || last != "" {
			t.Errorf("%s: %+v, handler cursor %q", what, batch, last)
		}
	}
	changed := r.trigger()
	changed.Params = map[string]any{"list": "other"}
	wantBaseline("params", changed, first)
	wantBaseline("unreadable", r.trigger(), []byte("garbage"))

	// The same account authorized again keeps the cursor, another one does not.
	r.connect(t, "fake")
	if batch := r.mustPoll(t, r.trigger(), first); ids(batch) != "1" {
		t.Errorf("same account: %+v", batch)
	}
	r.account = "43"
	r.connect(t, "fake")
	wantBaseline("account", r.trigger(), first)
}

func TestPollCapsABatchAndGoesOnWhereItStopped(t *testing.T) {
	for name, settings := range map[string]app.RunSettings{
		"in number": {BatchEvents: 2, BatchBytes: 1 << 20},
		// One event is its id and about 75 bytes of outputs.
		"in size": {BatchEvents: 100, BatchBytes: 160},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRunning(t, settings)
			r.connect(t, "fake")
			r.poll = func(_ catalog.Call, cursor []byte) (catalog.Batch, error) {
				switch string(cursor) {
				case "":
					return catalog.Batch{Cursor: []byte("start")}, nil
				case "start":
					return catalog.Batch{Events: items("1", "2", "3", "4", "5"), Cursor: []byte("end")}, nil
				}
				return catalog.Batch{Cursor: []byte("end")}, nil
			}
			cursor := r.mustPoll(t, r.trigger(), nil).Cursor
			var got []string
			for {
				batch := r.mustPoll(t, r.trigger(), cursor)
				got, cursor = append(got, ids(batch)), batch.Cursor
				if !batch.HasMore || len(got) > 5 {
					break
				}
			}
			if !slices.Equal(got, []string{"1,2", "3,4", "5"}) {
				t.Errorf("batches: %q", got)
			}
			if batch := r.mustPoll(t, r.trigger(), cursor); len(batch.Events) != 0 {
				t.Errorf("after the end: %+v", batch)
			}
		})
	}
}

// An event that can never be sent does not block the ones after it.
func TestPollDropsAnEventThatCannotBeSent(t *testing.T) {
	r := newRunning(t, app.RunSettings{BatchEvents: 10, BatchBytes: 200})
	r.connect(t, "fake")
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) {
		events := items("1", "", "3", "4", "5")
		events[0].Outputs["title"] = strings.Repeat("x", 300)
		events[2].OccurredAt = time.Time{}
		events[3].Outputs["title"] = math.NaN()
		events[4].Outputs["seen_at"] = time.Date(2026, 12, 14, 13, 0, 0, 0, time.FixedZone("", 3600))
		return catalog.Batch{Events: events, Cursor: []byte("c")}, nil
	}
	cursor := r.mustPoll(t, r.trigger(), nil).Cursor
	batch := r.mustPoll(t, r.trigger(), cursor)
	if ids(batch) != "5" || batch.HasMore {
		t.Fatalf("batch: %+v", batch)
	}
	if got := batch.Events[0].Outputs.AsMap()["seen_at"]; got != "2026-12-14T12:00:00Z" {
		t.Errorf("a time is sent in UTC, got %v", got)
	}
}

func TestOnlyTheConnectionOfTheUserIsUsed(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	ctx := context.Background()
	own := r.list(t)[0].ID.String()

	named := r.trigger()
	named.ConnectionID = strings.ToUpper(own)
	r.mustPoll(t, named, nil)
	owner, intruder := r.user, uuid.NewV7()
	r.user = intruder
	r.connect(t, "fake")
	r.user = owner

	for name, change := range map[string]func(*app.Component){
		"another connection": func(c *app.Component) { c.ConnectionID = uuid.NewV7().String() },
		"not an id":          func(c *app.Component) { c.ConnectionID = "nonsense" },
		"another user":       func(c *app.Component) { c.UserID, c.ConnectionID = intruder, own },
		"not connected":      func(c *app.Component) { c.UserID = uuid.NewV7() },
	} {
		trigger := r.trigger()
		change(&trigger)
		_, err := r.runner.Poll(ctx, trigger, nil)
		if apperr.From(err).Code != apperr.ConnectionNotFound {
			t.Errorf("Poll(%s) = %v", name, err)
		}
		reaction := r.reaction()
		reaction.UserID, reaction.ConnectionID = trigger.UserID, trigger.ConnectionID
		_, err = r.runner.Execute(ctx, reaction, "run:"+name)
		if apperr.From(err).Code != apperr.ConnectionNotFound {
			t.Errorf("Execute(%s) = %v", name, err)
		}
	}
	if r.sent.Load() != 0 {
		t.Errorf("%d reactions ran", r.sent.Load())
	}

	// A provider without authentication ignores it.
	open := r.trigger()
	open.ProviderID, open.UserID, open.ConnectionID = "open", uuid.NewV7(), "nonsense"
	r.poll = func(call catalog.Call, _ []byte) (catalog.Batch, error) {
		if call.AccessToken != "" || call.Secret != "" {
			t.Errorf("call: %+v", call)
		}
		return catalog.Batch{Cursor: []byte("c")}, nil
	}
	r.mustPoll(t, open, nil)
}

func TestComponentsAndParamsAreChecked(t *testing.T) {
	r := newRunning(t, limits)
	ctx := context.Background()
	trigger, reaction := r.trigger(), r.reaction()
	trigger.ID, reaction.ProviderID = "send", "unknown"
	_, err := r.runner.Poll(ctx, trigger, nil)
	wantCode(t, err, apperr.WorkflowUnknownComponent)
	_, err = r.runner.Execute(ctx, reaction, "k")
	wantCode(t, err, apperr.WorkflowUnknownComponent)

	trigger = r.trigger()
	trigger.Params = map[string]any{"list": 3.0}
	_, err = r.runner.Poll(ctx, trigger, nil)
	wantCode(t, err, apperr.WorkflowInvalidParam)
	reaction = r.reaction()
	reaction.Params["text"] = strings.Repeat("x", 21)
	_, err = r.runner.Execute(ctx, reaction, "k")
	wantCode(t, err, apperr.WorkflowInvalidParam)

	for _, key := range []string{"", "a\x00b", strings.Repeat("k", 513)} {
		_, err = r.runner.Execute(ctx, r.reaction(), key)
		wantCode(t, err, apperr.RequestInvalid)
	}
	if r.sent.Load() != 0 {
		t.Errorf("%d reactions ran", r.sent.Load())
	}
}

func TestARejectedTokenAsksForANewAuthorization(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
		return nil, catalog.ErrTokenRejected
	}
	_, err := r.runner.Execute(context.Background(), r.reaction(), "k")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if c := r.list(t)[0]; c.Status != app.StatusNeedsReauth {
		t.Errorf("status %q", c.Status)
	}
	_, err = r.runner.Poll(context.Background(), r.trigger(), nil)
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	// The refused call was tried once more with a new token, which was refused too.
	if refreshes := r.provider.usedRefreshTokens(); r.sent.Load() != 2 || len(refreshes) != 1 {
		t.Errorf("%d calls, refreshes %v", r.sent.Load(), refreshes)
	}
}

// GitHub answers 200 with its own error code.
func TestTheRefusalOfGitHubAsksForANewAuthorization(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusOK, "bad_refresh_token" })

	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if c := f.list(t)[0]; c.Status != app.StatusNeedsReauth {
		t.Errorf("status %q", c.Status)
	}
}

// The answer to a refresh holds no secret: the one of the authorization stays.
func TestARefreshKeepsTheSecret(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	var secrets []string
	r.execute = func(_ context.Context, call catalog.Call, _ string) (map[string]any, error) {
		secrets = append(secrets, call.AccessToken+" "+call.Secret)
		return nil, nil
	}
	for i := range 3 {
		r.clock.Advance(2 * time.Hour)
		if _, err := r.runner.Execute(context.Background(), r.reaction(), strconv.Itoa(i)); err != nil {
			t.Fatalf("Execute(): %v", err)
		}
	}
	want := []string{"access-2 " + webhookURL, "access-3 " + webhookURL, "access-4 " + webhookURL}
	if !slices.Equal(secrets, want) || r.secretReads.Load() != 1 {
		t.Errorf("calls %q, %d reads of the secret", secrets, r.secretReads.Load())
	}
}

// A component cannot say that it only needs the secret: without a usable token,
// none runs. The caller retries, and nothing is lost.
func TestAFailedRefreshStopsAReactionUntilItSucceeds(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	r.clock.Advance(2 * time.Hour)
	r.provider.set(func() { r.provider.status = http.StatusInternalServerError })
	_, err := r.runner.Execute(context.Background(), r.reaction(), "k")
	wantCode(t, err, apperr.ProviderUnavailable)
	if c := r.list(t)[0]; c.Status != app.StatusConnected || r.sent.Load() != 0 {
		t.Errorf("status %q after %d calls", c.Status, r.sent.Load())
	}
	r.provider.set(func() { r.provider.status = 0 })
	if _, err := r.runner.Execute(context.Background(), r.reaction(), "k"); err != nil || r.sent.Load() != 1 {
		t.Errorf("after the outage: %v, %d calls", err, r.sent.Load())
	}
}

// A handler leaves out a key that the provider did not give.
func TestMissingOutputKeysAreAccepted(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) { return map[string]any{}, nil }
	for range 2 {
		outputs, err := r.runner.Execute(context.Background(), r.reaction(), "k")
		if err != nil || len(outputs.AsMap()) != 0 {
			t.Fatalf("Execute() = %v, %v", outputs, err)
		}
	}
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) {
		events := items("1")
		events[0].Outputs = nil
		return catalog.Batch{Events: events, Cursor: []byte("c")}, nil
	}
	cursor := r.mustPoll(t, r.trigger(), nil).Cursor
	if batch := r.mustPoll(t, r.trigger(), cursor); ids(batch) != "1" || len(batch.Events[0].Outputs.AsMap()) != 0 {
		t.Errorf("batch: %+v", batch)
	}
}

// The user authorized again while the call was running: the new token was not
// refused.
func TestARejectedOldTokenKeepsTheNewConnection(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) {
		r.connect(t, "fake")
		return catalog.Batch{}, catalog.ErrTokenRejected
	}
	_, err := r.runner.Poll(context.Background(), r.trigger(), nil)
	wantCode(t, err, apperr.ProviderUnavailable)
	if c := r.list(t)[0]; c.Status != app.StatusConnected {
		t.Errorf("status %q", c.Status)
	}
}

// A token refreshed for the call is the one that a refusal is about.
func TestARejectedRefreshedTokenIsMarkedToo(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	r.clock.Advance(2 * time.Hour)
	var used []string
	r.poll = func(call catalog.Call, _ []byte) (catalog.Batch, error) {
		used = append(used, call.AccessToken+" "+call.Secret)
		return catalog.Batch{}, catalog.ErrTokenRejected
	}
	_, err := r.runner.Poll(context.Background(), r.trigger(), nil)
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if !slices.Equal(used, []string{"access-2 " + webhookURL, "access-3 " + webhookURL}) {
		t.Errorf("calls: %q", used)
	}
}

func TestHandlerErrors(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	for name, test := range map[string]struct {
		err  error
		want apperr.Code
	}{
		"rate limit": {catalog.RateLimitedError{RetryAfter: time.Minute}, apperr.ProviderRateLimited},
		"by pointer": {&catalog.RateLimitedError{RetryAfter: time.Minute}, apperr.ProviderRateLimited},
		"cancelled":  {context.Canceled, apperr.ProviderUnavailable},
		"quoted URL": {&url.Error{Op: "Post", URL: "https://hooks.example/part-of-a-secret", Err: errors.New("reset")}, apperr.ServerInternal},
		"refusal":    {apperr.New(apperr.ProviderRejected, "No such channel."), apperr.ProviderRejected},
		"deadline":   {context.DeadlineExceeded, apperr.ProviderUnavailable},
		"unexpected": {errors.New(`Post "` + webhookURL + `": Bearer access-1`), apperr.ServerInternal},
	} {
		r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) { return nil, test.err }
		before := r.sent.Load()
		for range 2 {
			// A failure frees the key: the retry calls the provider again.
			_, err := r.runner.Execute(context.Background(), r.reaction(), "run:"+name)
			wantCode(t, err, test.want)
			var limited catalog.RateLimitedError
			if errors.As(err, &limited) != (test.want == apperr.ProviderRateLimited) ||
				(test.want == apperr.ProviderRateLimited && limited.RetryAfter != time.Minute) {
				t.Errorf("%s: retry delay of %v", name, err)
			}
		}
		if r.sent.Load()-before != 2 {
			t.Errorf("%s: %d calls", name, r.sent.Load()-before)
		}
	}
	if c := r.list(t)[0]; c.Status != app.StatusConnected {
		t.Errorf("status %q", c.Status)
	}
	logs := r.logs.String()
	if !strings.Contains(logs, "the handler failed") || !strings.Contains(logs, "[redacted]") {
		t.Errorf("logs: %s", logs)
	}
	for _, secret := range []string{webhookURL, "access-1", "part-of-a-secret"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the logs hold %q: %s", secret, logs)
		}
	}
}

func TestExecuteRunsOncePerKey(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	ctx := context.Background()
	execute := func(reaction app.Component, key string) (string, error) {
		outputs, err := r.runner.Execute(ctx, reaction, key)
		if err != nil {
			return "", err
		}
		encoded, err := json.Marshal(outputs.AsMap())
		return string(encoded), err
	}
	var key string
	r.execute = func(_ context.Context, call catalog.Call, idempotencyKey string) (map[string]any, error) {
		key = idempotencyKey
		if call.Client == nil || call.Secret != webhookURL || call.Params["text"] != "hello" {
			t.Errorf("call: %+v", call)
		}
		return map[string]any{"message_id": "m1", "undeclared": webhookURL}, nil
	}
	first, err := execute(r.reaction(), "run:node")
	if err != nil || first != `{"message_id":"m1"}` || key != "run:node" {
		t.Fatalf("Execute() = %s, %v with %q", first, err, key)
	}
	// Stored outputs need no connection anymore.
	if _, err := r.pool.Exec(ctx, `UPDATE connections SET status = 'needs_reauth'`); err != nil {
		t.Fatal(err)
	}
	if again, err := execute(r.reaction(), "run:node"); err != nil || again != first || r.sent.Load() != 1 {
		t.Fatalf("replay = %s, %v after %d calls", again, err, r.sent.Load())
	}

	for name, change := range map[string]func(*app.Component){
		"user":     func(c *app.Component) { c.UserID = uuid.NewV7() },
		"provider": func(c *app.Component) { c.ProviderID = "open" },
		"reaction": func(c *app.Component) { c.ID = "send_again" },
		"params":   func(c *app.Component) { c.Params = map[string]any{"text": "bye"} },
	} {
		other := r.reaction()
		change(&other)
		if _, err := execute(other, "run:node"); apperr.From(err).Code != apperr.IdempotencyKeyReused {
			t.Errorf("another %s: %v", name, err)
		}
	}
	if r.sent.Load() != 1 {
		t.Errorf("%d calls", r.sent.Load())
	}

	// Once the retention is over, the key is forgotten.
	open := r.reaction()
	open.ProviderID = "open"
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) { return nil, nil }
	r.clock.Advance(limits.Retention)
	if outputs, err := execute(open, "run:node"); err != nil || outputs != `{}` || r.sent.Load() != 2 {
		t.Errorf("after the retention = %s, %v", outputs, err)
	}
}

// block makes the next reaction wait for the returned release.
func (r *running) block() (started <-chan struct{}, release func()) {
	begun, done := make(chan struct{}), make(chan struct{})
	var once sync.Once
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
		blocked := false
		once.Do(func() { blocked = true })
		if !blocked {
			return map[string]any{"message_id": "second"}, nil
		}
		close(begun)
		<-done
		return map[string]any{"message_id": "first"}, nil
	}
	return begun, func() { close(done) }
}

func TestARunningCallHoldsItsKeyUntilTheLeaseExpires(t *testing.T) {
	r := newRunning(t, limits)
	ctx := context.Background()
	open := r.reaction()
	open.ProviderID = "open"
	started, release := r.block()
	first := make(chan error)
	go func() {
		_, err := r.runner.Execute(ctx, open, "k")
		first <- err
	}()
	<-started

	_, err := r.runner.Execute(ctx, open, "k")
	wantCode(t, err, apperr.IdempotencyInProgress)

	// The holder is taken for dead.
	r.clock.Advance(limits.Lease)
	outputs, err := r.runner.Execute(ctx, open, "k")
	if err != nil || outputs.AsMap()["message_id"] != "second" {
		t.Fatalf("after the lease: %v, %v", outputs, err)
	}
	release()
	if err := <-first; err != nil {
		t.Fatalf("the first call: %v", err)
	}
	// The outputs stored first stay.
	outputs, err = r.runner.Execute(ctx, open, "k")
	if err != nil || outputs.AsMap()["message_id"] != "second" || r.sent.Load() != 2 {
		t.Errorf("replay: %v, %v after %d calls", outputs, err, r.sent.Load())
	}
}

// A call that fails after another took its key over does not free it.
func TestAFailureDoesNotFreeTheKeyOfAnotherCall(t *testing.T) {
	r := newRunning(t, limits)
	ctx := context.Background()
	open := r.reaction()
	open.ProviderID = "open"
	started := []chan error{make(chan error), make(chan error)}
	var calls atomic.Int32
	entered := make(chan struct{})
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
		n := calls.Add(1) - 1
		entered <- struct{}{}
		return nil, <-started[n]
	}
	results := make(chan error)
	run := func() {
		_, err := r.runner.Execute(ctx, open, "k")
		results <- err
	}
	refused := apperr.New(apperr.ProviderRejected, "no")

	go run()
	<-entered
	r.clock.Advance(limits.Lease)
	go run()
	<-entered
	started[0] <- refused
	wantCode(t, <-results, apperr.ProviderRejected)

	_, err := r.runner.Execute(ctx, open, "k")
	wantCode(t, err, apperr.IdempotencyInProgress)
	started[1] <- refused
	wantCode(t, <-results, apperr.ProviderRejected)
}

func TestConcurrentCallsWithOneKeyRunOnce(t *testing.T) {
	r := newRunning(t, limits)
	open := r.reaction()
	open.ProviderID = "open"
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := r.runner.Execute(context.Background(), open, "k")
			if err != nil && apperr.From(err).Code != apperr.IdempotencyInProgress {
				t.Errorf("Execute() = %v", err)
			}
		})
	}
	wg.Wait()
	if r.sent.Load() != 1 {
		t.Errorf("%d calls", r.sent.Load())
	}
}

// The retry of a caller that gave up finds the outputs.
func TestACallerThatGivesUpFindsTheOutputsLater(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.execute = func(run context.Context, _ catalog.Call, _ string) (map[string]any, error) {
		cancel()
		if run.Err() != nil {
			return nil, run.Err()
		}
		if _, bounded := run.Deadline(); !bounded {
			return nil, errors.New("no deadline")
		}
		return map[string]any{"message_id": "m1"}, nil
	}
	if _, err := r.runner.Execute(ctx, r.reaction(), "k"); err != nil {
		t.Fatalf("Execute(): %v", err)
	}
	outputs, err := r.runner.Execute(context.Background(), r.reaction(), "k")
	if err != nil || outputs.AsMap()["message_id"] != "m1" || r.sent.Load() != 1 {
		t.Errorf("replay: %v, %v", outputs, err)
	}
}

func TestTheHandlerUsesTheClientOfTheService(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	var client *http.Client
	r.poll = func(call catalog.Call, _ []byte) (catalog.Batch, error) {
		client = call.Client
		return catalog.Batch{Cursor: []byte("c")}, nil
	}
	r.mustPoll(t, r.trigger(), nil)
	response, err := client.Get(r.provider.URL) //nolint:noctx // a test of which client is given
	if err != nil {
		t.Fatalf("the client does not trust the fake provider, so it is not the one given: %v", err)
	}
	_ = response.Body.Close()
}
