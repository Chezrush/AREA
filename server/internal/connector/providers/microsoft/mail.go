package microsoft

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const (
	// mailPreference asks for ids that stay the same when an email is moved, and
	// for the size of a page.
	mailPreference = `IdType="ImmutableId", odata.maxpagesize=50`
	// maxMailPages bounds one poll; the rest follows at the next one.
	maxMailPages = 2
	// maxTracked is when a new tracking starts: Microsoft Graph returns at most
	// 5,000 emails to a tracking that starts at a date.
	maxTracked = 4000
	// restartMargin is how far before the newest email seen a new tracking goes back:
	// Microsoft Graph dates the emails to the second and can list a late one after a
	// newer one. engine drops the emails that it already has.
	restartMargin = 5 * time.Minute
)

// mailCursor is where the watch of the inbox stands.
type mailCursor struct {
	// From is the date that the tracking starts at. An older email that comes up
	// was only changed.
	From time.Time `json:"from"`
	// Last is when the newest email seen before the current round was received.
	// The order within a round is not known, so a new tracking starts there.
	Last time.Time `json:"last"`
	// Newest is Last with the emails of the current round.
	Newest time.Time `json:"newest"`
	// Link is where Microsoft Graph said to go on; empty to start a tracking.
	Link string `json:"link,omitempty"`
	// Tracked counts the emails that the tracking returned.
	Tracked int `json:"tracked,omitempty"`
}

// trackingFrom starts a tracking of the emails received after date.
func trackingFrom(date time.Time) mailCursor {
	return mailCursor{From: date, Last: date, Newest: date}
}

// restarted starts another tracking, which never goes back before the watch began.
func (c mailCursor) restarted() mailCursor {
	from := c.Last.Add(-restartMargin)
	if from.Before(c.From) {
		from = c.From
	}
	return mailCursor{From: from, Last: c.Last, Newest: c.Last}
}

type email struct {
	ID         string    `json:"id"`
	Subject    string    `json:"subject"`
	Preview    string    `json:"bodyPreview"`
	ReceivedAt time.Time `json:"receivedDateTime"`
	WebLink    string    `json:"webLink"`
	From       struct {
		EmailAddress struct {
			Name    string `json:"name"`
			Address string `json:"address"`
		} `json:"emailAddress"`
	} `json:"from"`
	// Removed is set when the email only left the folder.
	Removed json.RawMessage `json:"@removed"`
}

// NewEmail returns the emails received in the inbox since the cursor. Without a
// readable cursor it only starts to track the inbox from now on. When Microsoft
// Graph has forgotten the tracking, a new one starts shortly before the last email
// seen: some emails are then returned again.
func NewEmail(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var from mailCursor
	baseline := json.Unmarshal(raw, &from) != nil || from.From.IsZero() || from.Link != "" && !onGraph(from.Link)
	if baseline {
		// Microsoft Graph dates the emails to the second.
		from = trackingFrom(call.Now.UTC().Truncate(time.Second))
	}
	found, next, err := track(ctx, call, from)
	if from.Link != "" && forgotten(err) {
		found, next, err = track(ctx, call, from.restarted())
	}
	if err != nil {
		return catalog.Batch{}, err
	}

	batch := catalog.Batch{HasMore: next.more}
	switch {
	case baseline && len(found) > 0:
		// Received since the poll began: the next one lists them again.
		next.mailCursor, batch.HasMore = from, false
	// A new tracking only starts between two rounds: the changes of the current
	// one would be lost.
	case !next.more && next.Tracked >= maxTracked:
		next.mailCursor = next.restarted()
	}
	if !baseline {
		for _, item := range found {
			batch.Events = append(batch.Events, item.event())
		}
	}
	batch.Cursor, err = json.Marshal(next.mailCursor)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("microsoft: encode the cursor: %w", err)
	}
	return batch, nil
}

// tracking is where track stopped.
type tracking struct {
	mailCursor
	// more says that the changes known to Microsoft Graph are not all read.
	more bool
}

// track reads the next changes of the inbox and returns the new emails, oldest
// first.
func track(ctx context.Context, call catalog.Call, from mailCursor) ([]email, tracking, error) {
	next := tracking{mailCursor: from, more: true}
	if next.Link == "" {
		next.Link = graphURL + "/me/mailFolders/inbox/messages/delta?" + strings.ReplaceAll(url.Values{
			"changeType": {"created"},
			"$select":    {"subject,from,receivedDateTime,bodyPreview,webLink"},
			"$filter":    {"receivedDateTime gt " + from.From.Format(time.RFC3339)},
		}.Encode(), "+", "%20")
	}
	var found []email
	for range maxMailPages {
		var page struct {
			Value     []email `json:"value"`
			NextLink  string  `json:"@odata.nextLink"`
			DeltaLink string  `json:"@odata.deltaLink"`
		}
		if err := get(ctx, call, next.Link, mailPreference, &page); err != nil {
			return nil, tracking{}, err
		}
		next.Tracked += len(page.Value)
		for _, item := range page.Value {
			if item.ID == "" || item.Removed != nil || !item.ReceivedAt.After(from.From) {
				continue
			}
			found = append(found, item)
			if item.ReceivedAt.After(next.Newest) {
				next.Newest = item.ReceivedAt
			}
		}
		next.more = page.NextLink != ""
		next.Link = cmp.Or(page.NextLink, page.DeltaLink)
		if !onGraph(next.Link) {
			return nil, tracking{}, unreadable(catalog.ErrUnreadable)
		}
		if !next.more {
			next.Last = next.Newest
			break
		}
	}
	slices.SortFunc(found, func(a, b email) int {
		return cmp.Or(a.ReceivedAt.Compare(b.ReceivedAt), cmp.Compare(a.ID, b.ID))
	})
	return slices.CompactFunc(found, func(a, b email) bool { return a.ID == b.ID }), next, nil
}

// forgotten tells that Microsoft Graph refuses the link of a cursor for good: the
// state that it names is gone, whatever the code says.
func forgotten(err error) bool {
	refused, ok := errors.AsType[refusalError](err)
	if !ok {
		return false
	}
	switch refused.status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusGone:
		return true
	}
	return refused.status < http.StatusInternalServerError &&
		slices.ContainsFunc(refused.codes, func(code string) bool { return strings.EqualFold(code, "syncStateNotFound") })
}

func (e email) event() catalog.Event {
	outputs := map[string]any{
		"message_id":  e.ID,
		"from":        e.From.EmailAddress.Address,
		"from_name":   singleLine(e.From.EmailAddress.Name),
		"subject":     singleLine(e.Subject),
		"preview":     e.Preview,
		"received_at": e.ReceivedAt.UTC().Format(time.RFC3339),
	}
	if e.WebLink != "" {
		outputs["url"] = e.WebLink
	}
	return catalog.Event{ExternalID: e.ID, OccurredAt: e.ReceivedAt, Outputs: outputs}
}
