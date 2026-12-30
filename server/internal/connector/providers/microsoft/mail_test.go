package microsoft_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func ids(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, event.ExternalID)
	}
	return got
}

// mailPoller polls the inbox of a fake server.
func mailPoller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	client := f.client(t)
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := microsoft.NewEmail(context.Background(), catalog.Call{Client: client, AccessToken: "access", Now: now}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func TestNewEmail(t *testing.T) {
	f := &fake{}
	f.receive("old", -60)
	poll := mailPoller(t, f)
	first := poll(nil)
	if len(first.Events) != 0 || first.HasMore {
		t.Fatalf("the first poll replays the past: %v", ids(first))
	}

	f.receive("one", 5)
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: "one",
		OccurredAt: at(5),
		Outputs: map[string]any{
			"message_id": "one", "from": "grace@example.com", "from_name": "Grace ", "subject": "Subject  one",
			"preview": "Hello\r\nAda", "received_at": "2026-12-14T10:00:05Z", "url": "https://outlook.live.com/owa/?ItemID=one",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("an email is returned twice: %v", ids(again))
	}

	got := f.received()[0]
	if got.prefer != `IdType="ImmutableId", odata.maxpagesize=50` || got.authorization != "Bearer access" ||
		!strings.Contains(got.query, "changeType=created") || !strings.Contains(got.query, "receivedDateTime%20gt%202026-12-14T10%3A00%3A00Z") ||
		strings.Contains(got.query, "body%2C") {
		t.Errorf("request = %+v", got)
	}
}

func TestNewEmailGoesOnWhereItStopped(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	batch := poll(nil)
	var want, got []string
	for i := 1; i <= 230; i++ {
		f.receive(strconv.Itoa(i), i)
		want = append(want, strconv.Itoa(i))
	}
	for polls := 0; polls == 0 || batch.HasMore; polls++ {
		if polls > 5 {
			t.Fatal("the polls never end")
		}
		batch = poll(batch.Cursor)
		if len(batch.Events) > 100 {
			t.Errorf("%d emails in one poll", len(batch.Events))
		}
		got = append(got, ids(batch)...)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewEmailSkipsWhatIsNotNew(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	cursor := poll(nil).Cursor
	f.inbox = append(f.inbox, map[string]any{"id": "left", "@removed": map[string]any{"reason": "deleted"}},
		map[string]any{"id": "read", "isRead": true})
	f.receive("later", 9)
	f.receive("sooner", 8)
	if diff := cmp.Diff([]string{"sooner", "later"}, ids(poll(cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestNewEmailLosesNothingWhenTheTrackingIsForgotten(t *testing.T) {
	for name, answer := range map[string]struct {
		status int
		detail string
	}{
		"gone":        {http.StatusGone, `{"code":"resyncRequired"}`},
		"bad request": {http.StatusBadRequest, `{"code":"ErrorInvalidUrlQuery"}`},
		"not found":   {http.StatusNotFound, `{"code":"ErrorItemNotFound"}`},
		"nested code": {http.StatusForbidden, `{"code":"accessDenied","innererror":{"code":"other","innerError":{"code":"SyncStateNotFound"}}}`},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			poll := mailPoller(t, f)
			first := poll(nil).Cursor
			f.receive("long ago", 100)
			f.receive("seen", 600)
			cursor := poll(first).Cursor
			// Microsoft Graph dates to the second, and can list an email late.
			f.receive("late", 599)
			f.receive("same second", 600)
			f.receive("missed", 601)
			f.forgotten, f.forgottenError = answer.status, answer.detail
			batch := poll(cursor)
			if diff := cmp.Diff([]string{"late", "same second", "seen", "missed"}, ids(batch)); diff != "" {
				t.Errorf("events (-want +got):\n%s", diff)
			}
			f.forgotten = 0
			if again := poll(batch.Cursor); len(again.Events) != 0 {
				t.Errorf("an email is returned twice: %v", ids(again))
			}
		})
	}
}

// The emails that were there before the watch are not events, even just before it.
func TestNewEmailForgottenAtOnceReplaysNothing(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	f.receive("before", -10)
	cursor := poll(poll(nil).Cursor).Cursor
	f.receive("after", 10)
	f.forgotten, f.forgottenError, f.kept = http.StatusGone, `{"code":"syncStateNotFound"}`, true
	batch := poll(cursor)
	if diff := cmp.Diff([]string{"after"}, ids(batch)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	// Forgotten again: the start of the watch is still known.
	f.forgotten = http.StatusGone
	if diff := cmp.Diff([]string{"after"}, ids(poll(batch.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

// Microsoft Graph returns at most 5,000 emails to one tracking. engine drops the
// emails that the next tracking lists again.
func TestNewEmailRenewsALongTracking(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	batch := poll(nil)
	seen := map[string]bool{}
	for i := 1; i <= 4100; i++ {
		f.receive(strconv.Itoa(i), i)
	}
	for batch = poll(batch.Cursor); ; batch = poll(batch.Cursor) {
		for _, id := range ids(batch) {
			seen[id] = true
		}
		if !batch.HasMore {
			break
		}
	}
	f.receive("next", 5000)
	before := len(f.received())
	total := len(seen)
	var fresh []string
	for batch.HasMore = true; batch.HasMore; {
		batch = poll(batch.Cursor)
		for _, id := range ids(batch) {
			if !seen[id] {
				fresh = append(fresh, id)
			}
		}
	}
	if diff := cmp.Diff([]string{"next"}, fresh); diff != "" || total != 4100 {
		t.Errorf("%d emails, then events (-want +got):\n%s", total, diff)
	}
	if got := f.received()[before]; !strings.Contains(got.query, "filter") {
		t.Errorf("the tracking goes on: %+v", got)
	}
}

// The token of the user goes with the request.
func TestNewEmailFollowsNoLinkToAnotherHost(t *testing.T) {
	f := &fake{link: "https://example.com"}
	client := f.client(t)
	call := catalog.Call{Client: client, AccessToken: "access", Now: now}
	if _, err := microsoft.NewEmail(context.Background(), call, nil); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("error = %v", err)
	}
	f.link = ""
	cursor := []byte(`{"from":"2026-12-14T10:00:00Z","last":"2026-12-14T10:00:00Z","link":"https://example.com/v1.0/me"}`)
	batch, err := microsoft.NewEmail(context.Background(), call, cursor)
	if err != nil || len(batch.Events) != 0 {
		t.Errorf("events = %v, error = %v", ids(batch), err)
	}
	if got := f.received(); got[len(got)-1].path != "/v1.0/me/mailFolders/inbox/messages/delta" {
		t.Errorf("request = %+v", got[len(got)-1])
	}
}

// The rights are missing, not the tracking.
func TestNewEmailKeepsItsTrackingWhenItIsRefused(t *testing.T) {
	f := &fake{forgotten: http.StatusForbidden, forgottenError: `{"code":"accessDenied"}`}
	client := f.client(t)
	call := catalog.Call{Client: client, AccessToken: "access", Now: now}
	first, err := microsoft.NewEmail(context.Background(), call, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := microsoft.NewEmail(context.Background(), call, first.Cursor); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("error = %v", err)
	}
	if got := len(f.received()); got != 2 {
		t.Errorf("%d requests", got)
	}
}

// A round lists the emails in no known order: here the newest first.
func TestNewEmailForgottenWithinARoundLosesNoOlderEmail(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	cursor := poll(nil).Cursor
	want := map[string]bool{}
	for i := 130; i >= 1; i-- {
		f.receive(strconv.Itoa(i), i)
		want[strconv.Itoa(i)] = true
	}
	batch := poll(cursor)
	got := map[string]bool{}
	note := func() {
		for _, id := range ids(batch) {
			got[id] = true
		}
	}
	note()
	if !batch.HasMore || len(got) != 100 {
		t.Fatalf("%d emails, more %v", len(got), batch.HasMore)
	}
	f.forgotten, f.forgottenError = http.StatusGone, `{"code":"syncStateNotFound"}`
	// The restart reads its second page with a link too.
	f.kept = true
	batch = poll(batch.Cursor)
	note()
	f.forgotten = 0
	for batch.HasMore {
		batch = poll(batch.Cursor)
		note()
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("emails (-want +got):\n%s", diff)
	}
}

func TestNewEmailReceivedDuringTheFirstPoll(t *testing.T) {
	f := &fake{}
	poll := mailPoller(t, f)
	f.receive("old", 0)
	f.receive("during", 1)
	first := poll(nil)
	if len(first.Events) != 0 || first.HasMore {
		t.Errorf("first poll: %v, more %v", ids(first), first.HasMore)
	}
	next := poll(first.Cursor)
	if diff := cmp.Diff([]string{"during"}, ids(next)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("an email is returned twice: %v", ids(again))
	}
}
