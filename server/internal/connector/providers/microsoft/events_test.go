package microsoft_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func createEvent(client *http.Client, params map[string]any, key string) (map[string]any, error) {
	return microsoft.CreateEvent(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Now: now, Params: params,
	}, key)
}

// transaction removes the transaction id from the body of a request.
func transaction(t *testing.T, r request) (id string, body map[string]any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.body), &body); err != nil {
		t.Fatal(err)
	}
	id, _ = body["transactionId"].(string)
	delete(body, "transactionId")
	return id, body
}

func TestCreateEvent(t *testing.T) {
	date := func(at, zone string) map[string]any { return map[string]any{"dateTime": at, "timeZone": zone} }
	for name, test := range map[string]struct {
		params map[string]any
		want   map[string]any
	}{
		"defaults": {
			map[string]any{"title": "Review\nof the week", "start": "2026-12-31T09:00:00+01:00"},
			map[string]any{"subject": "Review of the week", "start": date("2026-12-31T08:00:00", "UTC"), "end": date("2026-12-31T08:30:00", "UTC")},
		},
		"time zone": {
			map[string]any{"title": "Review", "start": "2026-10-31T23:30:00Z", "duration_minutes": float64(120), "time_zone": "America/New_York"},
			map[string]any{"subject": "Review", "start": date("2026-10-31T19:30:00", "America/New_York"), "end": date("2026-10-31T21:30:00", "America/New_York")},
		},
		"across the change": {
			map[string]any{"title": "Review", "start": "2026-10-24T23:30:00Z", "duration_minutes": float64(180), "time_zone": "Europe/Paris"},
			map[string]any{"subject": "Review", "start": date("2026-10-25T01:30:00", "Europe/Paris"), "end": date("2026-10-25T03:30:00", "Europe/Paris")},
		},
		// The clocks of Paris show 02:00 to 03:00 twice that night.
		"first pass of the repeated hour": {
			map[string]any{"title": "Review", "start": "2026-10-25T00:30:00Z", "time_zone": "Europe/Paris"},
			map[string]any{"subject": "Review", "start": date("2026-10-25T00:30:00", "UTC"), "end": date("2026-10-25T01:00:00", "UTC")},
		},
		"second pass of the repeated hour": {
			map[string]any{"title": "Review", "start": "2026-10-25T01:30:00Z", "time_zone": "Europe/Paris"},
			map[string]any{"subject": "Review", "start": date("2026-10-25T01:30:00", "UTC"), "end": date("2026-10-25T02:00:00", "UTC")},
		},
		"end in the repeated hour": {
			map[string]any{"title": "Review", "start": "2026-10-24T23:45:00Z", "time_zone": "Europe/Paris"},
			map[string]any{"subject": "Review", "start": date("2026-10-24T23:45:00", "UTC"), "end": date("2026-10-25T00:15:00", "UTC")},
		},
		"skipped hour": {
			map[string]any{"title": "Review", "start": "2026-03-29T00:30:00Z", "duration_minutes": float64(60), "time_zone": "Europe/Paris"},
			map[string]any{"subject": "Review", "start": date("2026-03-29T01:30:00", "Europe/Paris"), "end": date("2026-03-29T03:30:00", "Europe/Paris")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			outputs, err := createEvent(f.client(t), test.params, "key")
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(map[string]any{"event_id": "made-1", "url": "https://outlook.live.com/calendar/item/made-1"}, outputs); diff != "" {
				t.Errorf("outputs (-want +got):\n%s", diff)
			}
			got := f.received()[0]
			_, body := transaction(t, got)
			if diff := cmp.Diff(test.want, body); diff != "" || got.method != http.MethodPost || got.contentType != "application/json" {
				t.Errorf("request %+v (-want +got):\n%s", got, diff)
			}
		})
	}
}

func TestCreateEventAgainKeepsOneEvent(t *testing.T) {
	params := map[string]any{"title": "Review", "start": "2026-12-14T10:20:00Z"}
	f := &fake{}
	client := f.client(t)
	first, err := createEvent(client, params, "key")
	if err != nil {
		t.Fatal(err)
	}
	// Microsoft Graph gives the event back.
	if again, err := createEvent(client, params, "key"); err != nil || cmp.Diff(first, again) != "" {
		t.Errorf("repeated: %v, %v", again, err)
	}
	if other, err := createEvent(client, params, "other key"); err != nil || cmp.Equal(first, other) {
		t.Errorf("another step: %v, %v", other, err)
	}

	// Or it refuses the second request: the event is looked for.
	id, _ := transaction(t, f.received()[0])
	f.conflict = true
	if _, err := createEvent(client, params, "key"); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("conflict without an event: %v", err)
	}
	// The fake gives two events a page: it is on the second one.
	f.plan("another", 20, 50, nil)
	f.plan("a third", 20, 50, nil)
	f.plan("there", 20, 50, map[string]any{"transactionId": id})
	found, err := createEvent(client, params, "key")
	want := map[string]any{"event_id": "there", "url": "https://outlook.live.com/calendar/item/there"}
	if diff := cmp.Diff(want, found); err != nil || diff != "" {
		t.Errorf("conflict: %v (-want +got):\n%s", err, diff)
	}
	got := f.received()
	query, err := url.ParseQuery(got[len(got)-2].query)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(url.Values{
		"startDateTime": {"2026-12-14T10:20:00Z"}, "endDateTime": {"2026-12-14T10:50:00Z"},
		"$select": {"webLink,transactionId"}, "$top": {"100"},
	}, query); diff != "" {
		t.Errorf("query (-want +got):\n%s", diff)
	}

	// The event may exist: the step is tried again.
	f.unlisted = true
	if _, err := createEvent(client, params, "key"); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("conflict, then an unreadable calendar: %v", err)
	}
	f.unlisted = false

	f.link = "https://example.com"
	f.plan("a fourth", 20, 50, nil)
	if _, err := createEvent(client, params, "one more key"); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("link to another host: %v", err)
	}
}

func TestCreateEventRefusesAnInvalidDate(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	for _, params := range []map[string]any{
		{"title": "Review"},
		{"title": "Review", "start": "tomorrow"},
		{"title": "Review", "start": "2026-12-31T09:00:00Z", "time_zone": "Mars/Olympus"},
	} {
		if _, err := createEvent(client, params, "key"); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%v: error = %v", params, err)
		}
	}
	if got := f.received(); len(got) != 0 {
		t.Errorf("requests = %+v", got)
	}
}

// Every time zone offered by the manifest is known to the server.
func TestTimeZones(t *testing.T) {
	_, list, _ := strings.Cut(string(microsoft.Manifest), "enum: [")
	list, _, _ = strings.Cut(list, "]")
	zones := strings.Fields(strings.ReplaceAll(list, ",", " "))
	if len(zones) < 50 {
		t.Fatalf("zones = %v", zones)
	}
	for _, zone := range zones {
		if _, err := time.LoadLocation(zone); err != nil {
			t.Error(err)
		}
	}
}
