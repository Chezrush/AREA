package microsoft_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// starting polls the calendar at a minute.
func starting(t *testing.T, client *http.Client, minute int, params map[string]any, cursor []byte) catalog.Batch {
	t.Helper()
	call := catalog.Call{Client: client, AccessToken: "access", Now: at(minute * 60), Params: params}
	batch, err := microsoft.EventStarting(context.Background(), call, cursor)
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
	batch = starting(t, client, 5, nil, batch.Cursor)
	if len(batch.Events) != 1 {
		t.Fatalf("events 15 minutes before: %v", titles(batch))
	}
	got := batch.Events[0]
	want := map[string]any{
		"event_id": "one", "title": "Meeting one", "start": "2026-12-14T10:20:00Z", "end": "2026-12-14T10:50:00Z",
		"location": "Room 1", "url": "https://outlook.live.com/calendar/item/one",
	}
	if diff := cmp.Diff(want, got.Outputs); diff != "" || got.ExternalID == "" || !got.OccurredAt.Equal(at(5*60)) {
		t.Errorf("event at %v (-want +got):\n%s", got.OccurredAt, diff)
	}
	if again := starting(t, client, 6, nil, batch.Cursor); len(again.Events) != 0 {
		t.Errorf("an event is returned twice: %v", titles(again))
	}

	// Any other id can change, and the external id with it.
	for _, r := range f.received() {
		if r.prefer != `IdType="ImmutableId"` {
			t.Errorf("request = %+v", r)
		}
	}

	// A poll that is repeated names the same occurrence.
	if repeated := starting(t, client, 6, nil, cursor); repeated.Events[0].ExternalID != got.ExternalID {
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

func TestEventStartingWithALeadTime(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	f.plan("late", 60, 90, nil)
	f.plan("later", 61, 90, nil)
	f.plan("cancelled", 30, 40, map[string]any{"isCancelled": true})
	f.plan("whole day", 30, 40, map[string]any{"isAllDay": true})
	f.plan("going on", -5, 40, nil)
	f.plan("soon", 1, 40, nil)
	params := map[string]any{"lead_minutes": float64(60)}
	batch := starting(t, client, 0, params, starting(t, client, 0, params, nil).Cursor)
	if diff := cmp.Diff([]string{"soon", "late"}, titles(batch)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestEventStartingRefusesWhatItCannotTrust(t *testing.T) {
	for name, prepare := range map[string]func(*fake){
		"link to another host": func(f *fake) { f.link = "https://example.com" },
		"start": func(f *fake) {
			f.plan("bad", 1, 2, map[string]any{"start": map[string]any{"dateTime": at(60).Format("2006-01-02T15:04:05"), "timeZone": "Pacific Standard Time"}})
		},
		"end": func(f *fake) {
			f.plan("bad", 1, 2, map[string]any{"end": map[string]any{"dateTime": at(120).Format("2006-01-02T15:04:05"), "timeZone": ""}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			prepare(f)
			for range 3 {
				f.plan("one", 3, 4, nil)
			}
			_, err := microsoft.EventStarting(context.Background(), catalog.Call{Client: f.client(t), Now: at(0).Add(time.Second)}, nil)
			if apperr.From(err).Code != apperr.ProviderUnavailable {
				t.Errorf("error = %v", err)
			}
		})
	}
}
