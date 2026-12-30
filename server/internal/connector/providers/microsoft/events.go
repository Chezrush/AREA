package microsoft

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
	_ "time/tzdata" // the image of a service may hold no time zone
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// defaultMinutes is the duration of an event when none is given.
const defaultMinutes = 30

// localTime is how Microsoft Graph takes a date: its time zone goes apart.
const localTime = "2006-01-02T15:04:05"

type newEvent struct {
	Subject       string    `json:"subject"`
	Start         eventTime `json:"start"`
	End           eventTime `json:"end"`
	TransactionID string    `json:"transactionId"`
}

type createdEvent struct {
	ID            string `json:"id"`
	WebLink       string `json:"webLink"`
	TransactionID string `json:"transactionId"`
}

// CreateEvent adds an event to the default calendar of the user. Its transaction
// id comes from the idempotency key: Microsoft Graph uses it to avoid creating
// the event again when the request is repeated.
func CreateEvent(ctx context.Context, call catalog.Call, key string) (map[string]any, error) {
	given, _ := call.Params["start"].(string)
	start, err := time.Parse(time.RFC3339, given)
	if err != nil {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A start is written as 2026-12-31T09:00:00+01:00.")
	}
	zone, _ := call.Params["time_zone"].(string)
	if zone == "" {
		zone = "UTC"
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "This time zone is unknown.")
	}
	minutes := float64(defaultMinutes)
	if value, ok := call.Params["duration_minutes"].(float64); ok {
		minutes = value
	}
	end := start.Add(time.Duration(minutes) * time.Minute)
	if repeated(start, location) || repeated(end, location) {
		zone, location = "UTC", time.UTC
	}
	title, _ := call.Params["title"].(string)
	event := newEvent{
		Subject:       singleLine(title),
		Start:         eventTime{start.In(location).Format(localTime), zone},
		End:           eventTime{end.In(location).Format(localTime), zone},
		TransactionID: uuid.UUID(crypto.Digest([]byte(key))[:16]).String(),
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("microsoft: encode the event: %w", err)
	}

	var created createdEvent
	status, err := send(ctx, call, http.MethodPost, graphURL+"/me/events", "application/json", payload, &created)
	if status == http.StatusConflict {
		// An earlier attempt may have created it.
		found, findErr := findEvent(ctx, call, event.TransactionID, start, end)
		if findErr != nil {
			return nil, findErr
		}
		if found.ID != "" {
			created, err = found, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if created.ID == "" {
		return nil, unreadable(catalog.ErrUnreadable)
	}
	outputs := map[string]any{"event_id": created.ID}
	if created.WebLink != "" {
		outputs["url"] = created.WebLink
	}
	return outputs, nil
}

// repeated tells that the clocks of location show the local time of at twice, when
// they go back. Without its offset, it would name two moments.
func repeated(at time.Time, location *time.Location) bool {
	local := at.In(location)
	_, offset := local.Zone()
	for _, near := range []time.Duration{-3 * time.Hour, 3 * time.Hour} {
		_, other := at.Add(near).In(location).Zone()
		twin := at.Add(time.Duration(offset-other) * time.Second)
		if other != offset && twin.In(location).Format(localTime) == local.Format(localTime) {
			return true
		}
	}
	return false
}

// findEvent looks for the event of a transaction in its period; the id is empty
// when there is none.
func findEvent(ctx context.Context, call catalog.Call, transaction string, start, end time.Time) (createdEvent, error) {
	link := calendarViewURL + "?" + url.Values{
		"startDateTime": {start.UTC().Format(time.RFC3339)},
		"endDateTime":   {end.UTC().Format(time.RFC3339)},
		"$select":       {"webLink,transactionId"},
		"$top":          {"100"},
	}.Encode()
	for range maxCalendarPages {
		var page struct {
			Value    []createdEvent `json:"value"`
			NextLink string         `json:"@odata.nextLink"`
		}
		if err := get(ctx, call, link, "", &page); err != nil {
			return createdEvent{}, err
		}
		if page.Value == nil {
			return createdEvent{}, unreadable(catalog.ErrUnreadable)
		}
		for _, event := range page.Value {
			if event.TransactionID == transaction {
				return event, nil
			}
		}
		if page.NextLink == "" {
			break
		}
		if !onGraph(page.NextLink) {
			return createdEvent{}, unreadable(catalog.ErrUnreadable)
		}
		link = page.NextLink
	}
	return createdEvent{}, nil
}
