package google_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// paris is the zone in which the fake writes its dates.
var paris = time.FixedZone("CET", 3600)

func at(minute int) time.Time {
	return time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC).Add(time.Duration(minute) * time.Minute)
}

// plan adds an event to the calendar, from a minute to another; changes replace
// some of its properties.
func (f *fake) plan(id string, from, to int, changes map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	date := func(minute int) map[string]any {
		return map[string]any{"dateTime": at(minute).In(paris).Format(time.RFC3339)}
	}
	item := map[string]any{
		"id": id, "status": "confirmed", "eventType": "default", "summary": "Meeting\n" + id, "location": "Room 1",
		"htmlLink": "https://www.google.com/calendar/event?eid=" + id, "start": date(from), "end": date(to),
	}
	maps.Copy(item, changes)
	f.calendar = append(f.calendar, item)
}

// listEvents answers the events that overlap a period, as Google does: the ends
// after timeMin and the starts before timeMax.
func (f *fake) listEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from, fromErr := time.Parse(time.RFC3339, query.Get("timeMin"))
	to, toErr := time.Parse(time.RFC3339, query.Get("timeMax"))
	if fromErr != nil || toErr != nil || !to.After(from) || query.Get("orderBy") == "startTime" && query.Get("singleEvents") != "true" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	bound := func(item map[string]any, name string) time.Time {
		given, _ := item[name].(map[string]any)
		text, _ := given["dateTime"].(string)
		if day, ok := given["date"].(string); ok {
			text = day + "T00:00:00Z"
		}
		date, _ := time.Parse(time.RFC3339, text)
		return date
	}
	var items []map[string]any
	for _, item := range f.calendar {
		if bound(item, "end").After(from) && bound(item, "start").Before(to) && slices.Contains(query["eventTypes"], item["eventType"].(string)) {
			items = append(items, item)
		}
	}
	size := f.pageSize
	if size == 0 {
		size, _ = strconv.Atoi(query.Get("maxResults"))
	}
	start, _ := strconv.Atoi(query.Get("pageToken"))
	end := min(start+size, len(items))
	// An empty list is left out of a partial answer.
	answer := map[string]any{"kind": "calendar#events"}
	if end > start {
		answer["items"] = items[start:end]
	}
	if end < len(items) {
		answer["nextPageToken"] = strconv.Itoa(end)
	}
	_ = json.NewEncoder(w).Encode(answer)
}

// starting polls the calendar at a minute.
func starting(t *testing.T, client *http.Client, minute int, params map[string]any, cursor []byte) catalog.Batch {
	t.Helper()
	batch, err := google.EventStarting(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Now: at(minute), Params: params,
	}, cursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Cursor) == 0 {
		t.Fatal("the cursor is empty")
	}
	return batch
}

func titles(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		title, _ := event.Outputs["title"].(string)
		got = append(got, strings.TrimPrefix(title, "Meeting "))
	}
	return got
}

func TestEventStarting(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	f.plan("one", 20, 50, nil)
	cursor := starting(t, client, 0, nil, nil).Cursor
	batch := starting(t, client, 4, nil, cursor)
	if len(batch.Events) != 0 {
		t.Errorf("events 16 minutes before: %v", titles(batch))
	}
	batch = starting(t, client, 6, nil, batch.Cursor)
	if len(batch.Events) != 1 {
		t.Fatalf("events 14 minutes before: %v", titles(batch))
	}
	got := batch.Events[0]
	want := map[string]any{
		"event_id": "one", "title": "Meeting one", "start": "2026-12-14T10:20:00Z", "end": "2026-12-14T10:50:00Z",
		"location": "Room 1", "url": "https://www.google.com/calendar/event?eid=one",
	}
	if diff := cmp.Diff(want, got.Outputs); diff != "" || got.ExternalID == "" || !got.OccurredAt.Equal(at(5)) {
		t.Errorf("event at %v (-want +got):\n%s", got.OccurredAt, diff)
	}
	if again := starting(t, client, 7, nil, batch.Cursor); len(again.Events) != 0 {
		t.Errorf("an event is returned twice: %v", titles(again))
	}

	// The same moment written in another zone is the same occurrence.
	f.calendar = nil
	f.plan("one", 20, 50, map[string]any{"start": map[string]any{"dateTime": "2026-12-14T05:20:00-05:00"}})
	if repeated := starting(t, client, 7, nil, cursor); repeated.Events[0].ExternalID != got.ExternalID {
		t.Error("the external id changes")
	}
	// An event that is moved is about to start once more.
	f.calendar = nil
	f.plan("one", 30, 60, nil)
	moved := starting(t, client, 16, nil, batch.Cursor)
	if len(moved.Events) != 1 || moved.Events[0].ExternalID == got.ExternalID {
		t.Errorf("events once moved: %v", titles(moved))
	}
}

func TestEventStartingReportsTheNearEventsAtTheSecondPoll(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	f.plan("near", 10, 20, nil)
	first := starting(t, client, 0, nil, nil)
	if len(first.Events) != 0 {
		t.Errorf("the first poll returns events: %v", titles(first))
	}
	if diff := cmp.Diff([]string{"near"}, titles(starting(t, client, 1, nil, first.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestEventStartingKeepsWhatTheUserAttends(t *testing.T) {
	f := &fake{pageSize: 2}
	client := f.client(t)
	attendee := func(self bool, response string) map[string]any {
		return map[string]any{"attendees": []map[string]any{{"self": self, "responseStatus": response}}}
	}
	day := map[string]any{"date": "2026-12-14"}
	f.plan("late", 59, 90, nil)
	f.plan("too late", 61, 90, nil)
	f.plan("cancelled", 30, 40, map[string]any{"status": "cancelled"})
	f.plan("whole day", 0, 0, map[string]any{"start": day, "end": map[string]any{"date": "2026-12-15"}})
	f.plan("office", 30, 40, map[string]any{"eventType": "workingLocation"})
	f.plan("going on", -5, 40, nil)
	f.plan("declined", 30, 40, attendee(true, "declined"))
	f.plan("other declined", 31, 40, attendee(false, "declined"))
	f.plan("accepted", 32, 40, attendee(true, "accepted"))
	f.plan("soon", 1, 40, nil)
	f.plan("soon", 1, 40, nil)
	params := map[string]any{"lead_minutes": float64(60)}
	batch := starting(t, client, 0, params, starting(t, client, 0, params, nil).Cursor)
	if diff := cmp.Diff([]string{"soon", "other declined", "accepted", "late"}, titles(batch)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestEventStartingRefusesWhatItCannotTrust(t *testing.T) {
	for name, answer := range map[string]string{
		"another answer": `{}`,
		"no list":        `{"items":[]}`,
		"start":          `{"kind":"calendar#events","items":[{"id":"a","start":{"dateTime":"2026-12-14T10:01:00"},"end":{"dateTime":"2026-12-14T10:02:00Z"}}]}`,
		"end":            `{"kind":"calendar#events","items":[{"id":"a","start":{"dateTime":"2026-12-14T10:01:00Z"},"end":{}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{status: http.StatusOK, answer: answer}
			_, err := google.EventStarting(context.Background(), catalog.Call{Client: f.client(t), Now: at(0)}, nil)
			if apperr.From(err).Code != apperr.ProviderUnavailable {
				t.Errorf("error = %v", err)
			}
		})
	}
}

// Google lets the user refuse a permission and still connects the service.
func TestAMissingPermissionSaysWhatToDo(t *testing.T) {
	f := &fake{scopes: []string{"gmail.metadata"}}
	call := catalog.Call{Client: f.client(t), Now: at(0), Params: map[string]any{"folder": watchedFolder}}
	for name, poll := range map[string]catalog.Poll{"calendar": google.EventStarting, "drive": google.NewFile} {
		_, err := poll(context.Background(), call, nil)
		if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, "connect the service again") {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	if _, err := sendEmail(call.Client, "ada@example.com", "Subject", "text"); !strings.Contains(apperr.From(err).Message, "connect the service again") {
		t.Errorf("send: error = %v", err)
	}
	if _, err := addRow(call.Client, nil); !strings.Contains(apperr.From(err).Message, "connect the service again") {
		t.Errorf("row: error = %v", err)
	}
}

func TestRefusalMessages(t *testing.T) {
	const reconnect, administrator, account, missing = "connect the service again", "administrator", "this account may not", "does not find"
	for name, test := range map[string]struct {
		status         int
		answer, reason string
		message        string
	}{
		"scope, older API": {403, `{"error":{"errors":[{"reason":"insufficientPermissions"}]}}`, "insufficientPermissions", reconnect},
		"scope": {
			403, `{"error":{"status":"PERMISSION_DENIED","details":[{"@type":"x"},{"reason":"ACCESS_TOKEN_SCOPE_INSUFFICIENT"}]}}`,
			"ACCESS_TOKEN_SCOPE_INSUFFICIENT", reconnect,
		},
		"API not enabled": {403, `{"error":{"status":"PERMISSION_DENIED","details":[{"reason":"SERVICE_DISABLED"}]}}`, "SERVICE_DISABLED", administrator},
		"not shared":      {403, `{"error":{"status":"PERMISSION_DENIED"}}`, "PERMISSION_DENIED", account},
		"no body":         {403, ``, "", account},
		"missing":         {404, `{"error":{"errors":[{"reason":"notFound"}]}}`, "notFound", missing},
		"unknown reason":  {400, `{"error":{"errors":[{"reason":"ada@example.com"}]}}`, "", "Google refuses the request."},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{status: test.status, answer: test.answer}
			_, err := google.EventStarting(context.Background(), catalog.Call{Client: f.client(t), Now: at(0)}, nil)
			if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, test.message) {
				t.Errorf("error = %v", err)
			}
			var reason catalog.ReasonError
			errors.As(err, &reason)
			if string(reason) != test.reason {
				t.Errorf("reason = %q, want %q", reason, test.reason)
			}
		})
	}
}
