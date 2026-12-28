package google

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// defaultMinutes is the duration of an event when none is given.
const defaultMinutes = 30

type eventTime struct {
	DateTime string `json:"dateTime"`
}

type calendarEvent struct {
	ID          string    `json:"id"`
	Summary     string    `json:"summary"`
	Description string    `json:"description,omitempty"`
	Start       eventTime `json:"start"`
	End         eventTime `json:"end"`
}

// CreateEvent adds an event to the primary calendar of the user. Its id comes
// from the idempotency key, so a repeated call finds the event instead of
// creating a second one.
func CreateEvent(ctx context.Context, call catalog.Call, key string) (map[string]any, error) {
	given, _ := call.Params["start"].(string)
	start, err := time.Parse(time.RFC3339, given)
	if err != nil {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "A start is written as 2026-12-31T09:00:00+01:00.")
	}
	minutes := float64(defaultMinutes)
	if value, ok := call.Params["duration_minutes"].(float64); ok {
		minutes = value
	}
	title, _ := call.Params["title"].(string)
	description, _ := call.Params["description"].(string)
	// Hexadecimal digits are among the characters that Google accepts in an id.
	id := hex.EncodeToString(crypto.Digest([]byte(key)))
	payload, err := json.Marshal(calendarEvent{
		ID: id, Summary: title, Description: description,
		Start: eventTime{start.Format(time.RFC3339)},
		End:   eventTime{start.Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339)},
	})
	if err != nil {
		return nil, fmt.Errorf("google: encode the event: %w", err)
	}

	var created struct {
		HTMLLink string `json:"htmlLink"`
		Status   string `json:"status"`
	}
	status, err := send(ctx, call, http.MethodPost, calendarURL, payload, &created)
	switch {
	case status == http.StatusConflict:
		// An earlier attempt created it: read its link.
		if _, err := send(ctx, call, http.MethodGet, calendarURL+"/"+id, nil, &created); err != nil {
			return nil, err
		}
		// A deleted event keeps its id: it cannot be created again, and the
		// step did not leave an event in the calendar.
		if created.Status == "cancelled" {
			return nil, apperr.New(apperr.ProviderRejected, "The event of this step was deleted from the calendar: it is not created again.")
		}
	// The event exists once Google accepts it: an unreadable answer must not
	// fail the step.
	case status < 200 || status >= 300:
		return nil, err
	}
	outputs := map[string]any{"event_id": id}
	if created.HTMLLink != "" {
		outputs["url"] = created.HTMLLink
	}
	return outputs, nil
}
