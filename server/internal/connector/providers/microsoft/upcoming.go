package microsoft

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

const (
	calendarViewURL = graphURL + "/me/calendar/calendarView"
	// defaultLead is the lead time in minutes when none is given.
	defaultLead = 15
	// maxCalendarPages bounds one poll.
	maxCalendarPages = 5
)

// eventTime is a date of the calendar: a local time and its time zone.
type eventTime struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone"`
}

// utc reads a date that Microsoft Graph gives, in UTC unless another zone is
// asked for.
func (e eventTime) utc() (time.Time, error) {
	at, err := time.Parse(localTime, e.DateTime)
	if err != nil || e.TimeZone != "UTC" {
		return time.Time{}, unreadable(catalog.ErrUnreadable)
	}
	return at, nil
}

// upcomingCursor holds the external ids of the events found by the last poll.
type upcomingCursor struct {
	Seen []string `json:"seen"`
}

type calendarItem struct {
	ID          string    `json:"id"`
	Subject     string    `json:"subject"`
	Start       eventTime `json:"start"`
	End         eventTime `json:"end"`
	IsAllDay    bool      `json:"isAllDay"`
	IsCancelled bool      `json:"isCancelled"`
	WebLink     string    `json:"webLink"`
	Location    struct {
		DisplayName string `json:"displayName"`
	} `json:"location"`
}

// EventStarting returns the events of the calendar that start within the lead
// time. Without a readable cursor it returns none: those that are already that
// close come with the next poll. It reads the calendar as it is at each poll,
// because a delta query keeps the period of its first request.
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
		return catalog.Batch{}, fmt.Errorf("microsoft: encode the cursor: %w", err)
	}
	return batch, nil
}

// upcoming reads the events that start within lead, the soonest first.
func upcoming(ctx context.Context, call catalog.Call, lead time.Duration) ([]catalog.Event, error) {
	now, limit := call.Now.UTC(), call.Now.UTC().Add(lead)
	link := calendarViewURL + "?" + url.Values{
		"startDateTime": {now.Format(time.RFC3339)},
		"endDateTime":   {limit.Format(time.RFC3339)},
		"$select":       {"subject,start,end,location,isAllDay,isCancelled,webLink"},
		"$top":          {"100"},
	}.Encode()
	var events []catalog.Event
	for range maxCalendarPages {
		var page struct {
			Value    []calendarItem `json:"value"`
			NextLink string         `json:"@odata.nextLink"`
		}
		if err := get(ctx, call, link, `IdType="ImmutableId"`, &page); err != nil {
			return nil, err
		}
		// Not a calendar without events, which has an empty list.
		if page.Value == nil {
			return nil, unreadable(catalog.ErrUnreadable)
		}
		for _, item := range page.Value {
			if item.IsAllDay || item.IsCancelled {
				continue
			}
			start, err := item.Start.utc()
			if err != nil {
				return nil, err
			}
			// The period also returns the events that are going on.
			if start.Before(now) || start.After(limit) {
				continue
			}
			event, err := item.event(start, lead)
			if err != nil {
				return nil, err
			}
			events = append(events, event)
		}
		if page.NextLink == "" {
			break
		}
		if !onGraph(page.NextLink) {
			return nil, unreadable(catalog.ErrUnreadable)
		}
		link = page.NextLink
	}
	slices.SortFunc(events, func(a, b catalog.Event) int {
		return cmp.Or(a.OccurredAt.Compare(b.OccurredAt), cmp.Compare(a.ExternalID, b.ExternalID))
	})
	return slices.CompactFunc(events, func(a, b catalog.Event) bool { return a.ExternalID == b.ExternalID }), nil
}

// event publishes an event of the calendar. Its external id also holds the
// start: an event that is moved is about to start once more. It occurs when the
// lead time begins.
func (c calendarItem) event(start time.Time, lead time.Duration) (catalog.Event, error) {
	end, err := c.End.utc()
	if err != nil {
		return catalog.Event{}, err
	}
	at := start.Format(time.RFC3339)
	outputs := map[string]any{
		"event_id": c.ID,
		"title":    singleLine(c.Subject),
		"start":    at,
		"end":      end.Format(time.RFC3339),
		"location": singleLine(c.Location.DisplayName),
	}
	if c.WebLink != "" {
		outputs["url"] = c.WebLink
	}
	id := hex.EncodeToString(crypto.Digest([]byte(c.ID + "@" + at)))
	return catalog.Event{ExternalID: id, OccurredAt: start.Add(-lead), Outputs: outputs}, nil
}
