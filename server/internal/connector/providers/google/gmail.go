package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const (
	// maxMessages bounds the emails read by one poll, one request each. A
	// history record is never cut, so a poll can read a few more.
	maxMessages = 20
	// maxPages bounds the pages of history read by one poll.
	maxPages = 5
)

// cursor is where the watch of the inbox stands: a history id of the mailbox.
type cursor struct {
	History string `json:"history"`
}

type profile struct {
	EmailAddress string `json:"emailAddress"`
	HistoryID    string `json:"historyId"`
}

func readProfile(ctx context.Context, call catalog.Call) (profile, error) {
	var p profile
	_, err := send(ctx, call, http.MethodGet, gmailURL+"/profile", nil, &p)
	return p, err
}

type historyRecord struct {
	ID            string `json:"id"`
	MessagesAdded []struct {
		Message struct {
			ID string `json:"id"`
		} `json:"message"`
	} `json:"messagesAdded"`
}

type historyPage struct {
	History       []historyRecord `json:"history"`
	HistoryID     string          `json:"historyId"`
	NextPageToken string          `json:"nextPageToken"`
}

// NewEmail returns the emails added to the inbox since the cursor. Without a
// cursor, or with one that Gmail no longer keeps, it only notes where the
// mailbox stands.
func NewEmail(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var from cursor
	if json.Unmarshal(raw, &from) != nil || from.History == "" {
		return baseline(ctx, call)
	}
	reading := inboxReading{call: call, next: from, seen: map[string]bool{}}
	token := ""
	for read := 1; ; read++ {
		page, status, err := historyAfter(ctx, call, from.History, token)
		if status == http.StatusNotFound {
			return baseline(ctx, call)
		}
		if err != nil {
			return catalog.Batch{}, err
		}
		full, err := reading.add(ctx, page.History)
		if err != nil {
			return catalog.Batch{}, err
		}
		if full {
			reading.batch.HasMore = true
			break
		}
		token = page.NextPageToken
		if token == "" {
			if page.HistoryID != "" {
				reading.next.History = page.HistoryID
			}
			break
		}
		if read == maxPages {
			reading.batch.HasMore = true
			break
		}
	}
	var err error
	reading.batch.Cursor, err = json.Marshal(reading.next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("google: encode the cursor: %w", err)
	}
	return reading.batch, nil
}

// historyAfter reads one page of what was added to the inbox after a history id.
func historyAfter(ctx context.Context, call catalog.Call, history, token string) (historyPage, int, error) {
	query := url.Values{"startHistoryId": {history}, "historyTypes": {"messageAdded"}, "labelId": {"INBOX"}}
	if token != "" {
		query.Set("pageToken", token)
	}
	var page historyPage
	status, err := send(ctx, call, http.MethodGet, gmailURL+"/history?"+query.Encode(), nil, &page)
	return page, status, err
}

// inboxReading gathers the emails of one poll.
type inboxReading struct {
	call  catalog.Call
	seen  map[string]bool
	next  cursor
	batch catalog.Batch
}

// add reads the emails of the records, and moves the cursor past each record
// read whole. It reports whether the poll is full, records left aside.
func (r *inboxReading) add(ctx context.Context, records []historyRecord) (bool, error) {
	for _, record := range records {
		if len(r.seen) > 0 && len(r.seen)+len(record.MessagesAdded) > maxMessages {
			return true, nil
		}
		for _, added := range record.MessagesAdded {
			id := added.Message.ID
			if id == "" || r.seen[id] {
				continue
			}
			r.seen[id] = true
			event, found, err := readEmail(ctx, r.call, id)
			if err != nil {
				return false, err
			}
			if found {
				r.batch.Events = append(r.batch.Events, event)
			}
		}
		r.next.History = record.ID
	}
	return false, nil
}

func baseline(ctx context.Context, call catalog.Call) (catalog.Batch, error) {
	p, err := readProfile(ctx, call)
	if err != nil {
		return catalog.Batch{}, err
	}
	if p.HistoryID == "" {
		return catalog.Batch{}, errors.New("google: the mailbox has no history id")
	}
	raw, err := json.Marshal(cursor{History: p.HistoryID})
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("google: encode the cursor: %w", err)
	}
	return catalog.Batch{Cursor: raw}, nil
}

// readEmail reads the headers of an email. It is not found when it was deleted
// meanwhile.
func readEmail(ctx context.Context, call catalog.Call, id string) (catalog.Event, bool, error) {
	var message struct {
		InternalDate string `json:"internalDate"`
		Payload      struct {
			Headers []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"headers"`
		} `json:"payload"`
	}
	address := gmailURL + "/messages/" + url.PathEscape(id) + "?format=metadata&metadataHeaders=From&metadataHeaders=Subject"
	status, err := send(ctx, call, http.MethodGet, address, nil, &message)
	if status == http.StatusNotFound {
		return catalog.Event{}, false, nil
	}
	if err != nil {
		return catalog.Event{}, false, err
	}
	at := call.Now.UTC()
	if milliseconds, err := strconv.ParseInt(message.InternalDate, 10, 64); err == nil {
		at = time.UnixMilli(milliseconds).UTC()
	}
	outputs := map[string]any{"message_id": id, "received_at": at.Format(time.RFC3339)}
	for _, header := range message.Payload.Headers {
		switch key := strings.ToLower(header.Name); key {
		case "from", "subject":
			outputs[key] = headerText(header.Value)
		}
	}
	return catalog.Event{ExternalID: id, OccurredAt: at, Outputs: outputs}, true, nil
}

// headerText makes a header written by the sender safe to reuse, once its encoded
// words are decoded.
func headerText(value string) string {
	if decoded, err := new(mime.WordDecoder).DecodeHeader(value); err == nil {
		value = decoded
	}
	return singleLine(value)
}

// singleLine makes a text written by a stranger safe to reuse in a title: it
// replaces the control characters, the line and paragraph separators and the
// characters that reorder text.
func singleLine(text string) string {
	return strings.Map(func(r rune) rune {
		// The zero width joiner is kept: emojis need it.
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
			r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069' {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(text, "�"))
}
