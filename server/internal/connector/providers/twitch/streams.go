package twitch

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// maxStreamPages covers the whole list: Twitch looks at the first 2,000 channels
// that a user follows.
const maxStreamPages = 20

// liveCursor is where the polling of the streams stands.
type liveCursor struct {
	// Since is when the first poll was made. A stream that started before it is
	// never new, even when it was missing from an answer.
	Since time.Time `json:"since"`
	// Live holds the streams that were live at the previous poll.
	Live []string `json:"live"`
}

type stream struct {
	ID        string    `json:"id"`
	UserLogin string    `json:"user_login"`
	UserName  string    `json:"user_name"`
	GameName  string    `json:"game_name"`
	Title     string    `json:"title"`
	StartedAt time.Time `json:"started_at"`
}

// StreamOnline returns the streams of the followed channels that started since
// the cursor. Without a readable cursor it only notes which ones are live.
func StreamOnline(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var previous liveCursor
	baseline := json.Unmarshal(raw, &previous) != nil || previous.Since.IsZero()
	if baseline {
		// Twitch dates the streams to the second.
		previous = liveCursor{Since: call.Now.UTC().Truncate(time.Second)}
	}
	s, err := open(ctx, call, "user:read:follows")
	if err != nil {
		return catalog.Batch{}, err
	}
	live, err := s.followedStreams(ctx)
	if err != nil {
		return catalog.Batch{}, err
	}

	next := liveCursor{Since: previous.Since, Live: make([]string, 0, len(live))}
	batch := catalog.Batch{}
	for _, item := range live {
		next.Live = append(next.Live, item.ID)
		if !baseline && !item.StartedAt.Before(previous.Since) && !slices.Contains(previous.Live, item.ID) {
			batch.Events = append(batch.Events, item.event())
		}
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("twitch: encode the cursor: %w", err)
	}
	return batch, nil
}

// followedStreams lists the live streams of the followed channels once each,
// oldest first.
func (s session) followedStreams(ctx context.Context) ([]stream, error) {
	query := url.Values{"user_id": {s.UserID}, "first": {strconv.Itoa(pageSize)}}
	var live []stream
	for range maxStreamPages {
		var page struct {
			Data       []stream   `json:"data"`
			Pagination pagination `json:"pagination"`
		}
		if _, err := s.send(ctx, http.MethodGet, "/streams/followed?"+query.Encode(), nil, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Data {
			if item.ID != "" {
				live = append(live, item)
			}
		}
		if page.Pagination.Cursor == "" {
			break
		}
		query.Set("after", page.Pagination.Cursor)
	}
	// The pages follow the number of viewers, which changes while they are read:
	// a stream can be there twice.
	slices.SortFunc(live, func(a, b stream) int {
		return cmp.Or(a.StartedAt.Compare(b.StartedAt), cmp.Compare(a.ID, b.ID))
	})
	return slices.CompactFunc(live, func(a, b stream) bool { return a.ID == b.ID }), nil
}

func (s stream) event() catalog.Event {
	return catalog.Event{
		ExternalID: s.ID,
		OccurredAt: s.StartedAt,
		Outputs: map[string]any{
			"channel":       s.UserName,
			"channel_login": s.UserLogin,
			"title":         s.Title,
			"game":          s.GameName,
			"url":           channelURL + s.UserLogin,
			"started_at":    s.StartedAt.UTC().Format(time.RFC3339),
		},
	}
}
