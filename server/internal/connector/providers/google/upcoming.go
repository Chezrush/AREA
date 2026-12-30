package google

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

const (
	// defaultLead is the lead time in minutes when none is given.
	defaultLead = 15
	// maxCalendarPages bounds one poll, of calendarPageSize events a page.
	maxCalendarPages = 5
	calendarPageSize = "100"
)

// eventTypes are the events that a user attends; the others say where the user
// works, is away, or whose birthday it is.
var eventTypes = []string{"default", "focusTime", "fromGmail"}

// upcomingCursor holds the external ids of the events found by the last poll.
type upcomingCursor struct {
	Seen []string `json:"seen"`
}

type calendarItem struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Summary  string `json:"summary"`
	Location string `json:"location"`
	HTMLLink string `json:"htmlLink"`
	// DateTime is empty for an event that lasts whole days, which has dates.
	Start     eventTime `json:"start"`
	End       eventTime `json:"end"`
	Attendees []struct {
		Self     bool   `json:"self"`
		Response string `json:"responseStatus"`
	} `json:"attendees"`
}

// EventStarting returns the events of the primary calendar that start within the
// lead time. Without a readable cursor it returns none: those that are already
// that close come with the next poll. It reads the calendar as it is at each
// poll, because the lead time moves with the clock.
func EventStarting(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var last upcomingCursor
	baseline := json.Unmarshal(raw, &last) != nil || last.Seen == nil
	lead := float64(defaultLead)
	if value, ok := call.Params["lead_minutes"].(float64); ok {
		lead = value
	}
	found, err := upcoming(ctx, call, time.Duration(lead)*time.Minute)
	if err != nil {
		return catalog.Batch{}, err
	}
	next := upcomingCursor{Seen: []string{}}
	var batch catalog.Batch
	if !baseline {
		for _, event := range found {
			next.Seen = append(next.Seen, event.ExternalID)
			if !slices.Contains(last.Seen, event.ExternalID) {
				batch.Events = append(batch.Events, event)
			}
		}
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("google: encode the cursor: %w", err)
	}
	return batch, nil
}

// upcoming reads the events that start within lead, the soonest first.
func upcoming(ctx context.Context, call catalog.Call, lead time.Duration) ([]catalog.Event, error) {
	now, limit := call.Now.UTC(), call.Now.UTC().Add(lead)
	query := url.Values{
		"timeMin":      {now.Format(time.RFC3339)},
		"timeMax":      {limit.Format(time.RFC3339)},
		"singleEvents": {"true"},
		"orderBy":      {"startTime"},
		"eventTypes":   eventTypes,
		"maxResults":   {calendarPageSize},
		// Beyond one attendee, Google only gives the user.
		"maxAttendees": {"1"},
		"fields":       {"kind,nextPageToken,items(id,status,summary,location,htmlLink,start,end,attendees(self,responseStatus))"},
	}
	var events []catalog.Event
	for range maxCalendarPages {
		var page struct {
			Kind          string         `json:"kind"`
			Items         []calendarItem `json:"items"`
			NextPageToken string         `json:"nextPageToken"`
		}
		if _, err := send(ctx, call, http.MethodGet, calendarURL+"?"+query.Encode(), nil, &page); err != nil {
			return nil, err
		}
		// Google leaves out an empty list: only the kind tells it from another answer.
		if page.Kind != "calendar#events" {
			return nil, unreadable(catalog.ErrUnreadable)
		}
		for _, item := range page.Items {
			event, due, err := item.starting(now, limit, lead)
			if err != nil {
				return nil, err
			}
			if due {
				events = append(events, event)
			}
		}
		if page.NextPageToken == "" {
			break
		}
		query.Set("pageToken", page.NextPageToken)
	}
	slices.SortFunc(events, func(a, b catalog.Event) int {
		return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.ExternalID, b.ExternalID))
	})
	return slices.CompactFunc(events, func(a, b catalog.Event) bool { return a.ExternalID == b.ExternalID }), nil
}

// starting publishes an event that starts between now and limit, unless it lasts
// whole days, is cancelled or was declined. Its external id also holds the start:
// an event that is moved is about to start once more. It occurs when the lead
// time begins.
func (c calendarItem) starting(now, limit time.Time, lead time.Duration) (catalog.Event, bool, error) {
	if c.Start.DateTime == "" || c.Status == "cancelled" || c.declined() {
		return catalog.Event{}, false, nil
	}
	start, err := time.Parse(time.RFC3339, c.Start.DateTime)
	if err != nil {
		return catalog.Event{}, false, unreadable(err)
	}
	// The period also returns the events that are going on.
	if start.Before(now) || start.After(limit) {
		return catalog.Event{}, false, nil
	}
	end, err := time.Parse(time.RFC3339, c.End.DateTime)
	if err != nil {
		return catalog.Event{}, false, unreadable(err)
	}
	at := start.UTC().Format(time.RFC3339)
	outputs := map[string]any{
		"event_id": c.ID,
		"title":    singleLine(c.Summary),
		"start":    at,
		"end":      end.UTC().Format(time.RFC3339),
		"location": singleLine(c.Location),
	}
	if c.HTMLLink != "" {
		outputs["url"] = c.HTMLLink
	}
	id := hex.EncodeToString(crypto.Digest([]byte(c.ID + "@" + at)))
	return catalog.Event{ExternalID: id, OccurredAt: start.Add(-lead), Outputs: outputs}, true, nil
}

func (c calendarItem) declined() bool {
	for _, attendee := range c.Attendees {
		if attendee.Self && attendee.Response == "declined" {
			return true
		}
	}
	return false
}
