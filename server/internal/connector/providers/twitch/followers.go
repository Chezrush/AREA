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

// maxFollowerPages bounds one poll: past pageSize*maxFollowerPages follows since
// the previous one, the oldest are skipped.
const maxFollowerPages = 5

// followCursor is where the polling of the followers stands.
type followCursor struct {
	// Since is when the newest follow seen was made; zero for a channel that
	// nobody followed.
	Since time.Time `json:"since"`
	// Seen holds the users who followed at Since: several can share a second.
	Seen []string `json:"seen,omitempty"`
}

type follower struct {
	UserID     string    `json:"user_id"`
	UserLogin  string    `json:"user_login"`
	UserName   string    `json:"user_name"`
	FollowedAt time.Time `json:"followed_at"`
}

// NewFollower returns the follows of the channel of the user since the cursor.
// Without a readable cursor it only notes the newest one. Twitch lists the most
// recent first.
func NewFollower(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var previous followCursor
	baseline := json.Unmarshal(raw, &previous) != nil
	if baseline {
		previous = followCursor{}
	}
	s, err := open(ctx, call, "moderator:read:followers")
	if err != nil {
		return catalog.Batch{}, err
	}
	pages := maxFollowerPages
	if baseline {
		pages = 1
	}
	found, err := s.followersSince(ctx, previous, pages)
	if err != nil {
		return catalog.Batch{}, err
	}

	next := previous
	batch := catalog.Batch{}
	for _, item := range found {
		if item.FollowedAt.After(next.Since) {
			next = followCursor{Since: item.FollowedAt}
		}
		next.Seen = append(next.Seen, item.UserID)
		if !baseline {
			batch.Events = append(batch.Events, item.event())
		}
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("twitch: encode the cursor: %w", err)
	}
	return batch, nil
}

// followersSince reads at most pages pages of the follows that previous has not
// seen, once each, and returns them oldest first.
func (s session) followersSince(ctx context.Context, previous followCursor, pages int) ([]follower, error) {
	query := url.Values{"broadcaster_id": {s.UserID}, "first": {strconv.Itoa(pageSize)}}
	var found []follower
	for range pages {
		var page struct {
			Total      int        `json:"total"`
			Data       []follower `json:"data"`
			Pagination pagination `json:"pagination"`
		}
		if _, err := s.send(ctx, http.MethodGet, "/channels/followers?"+query.Encode(), nil, &page); err != nil {
			return nil, err
		}
		// Twitch hides the list from who may not read it, and only gives the
		// total: taken as a channel without followers, it would make all of them
		// new later.
		if page.Data == nil || page.Total > 0 && len(page.Data) == 0 && !query.Has("after") {
			return nil, unreadable(catalog.ErrUnreadable)
		}
		reached := page.Pagination.Cursor == ""
		for _, item := range page.Data {
			switch {
			// Only an older follow ends the reading: those of the same second
			// are in no known order.
			case item.FollowedAt.Before(previous.Since):
				reached = true
			case item.UserID == "" || item.FollowedAt.Equal(previous.Since) && slices.Contains(previous.Seen, item.UserID):
			default:
				found = append(found, item)
			}
		}
		if reached {
			break
		}
		query.Set("after", page.Pagination.Cursor)
	}
	// A follow made between two pages shifts one of them to the next page, where
	// it is read a second time.
	slices.SortFunc(found, func(a, b follower) int {
		return cmp.Or(a.FollowedAt.Compare(b.FollowedAt), cmp.Compare(a.UserID, b.UserID))
	})
	return slices.CompactFunc(found, func(a, b follower) bool {
		return a.UserID == b.UserID && a.FollowedAt.Equal(b.FollowedAt)
	}), nil
}

func (f follower) event() catalog.Event {
	at := f.FollowedAt.UTC().Format(time.RFC3339)
	return catalog.Event{
		// Someone who follows again is a new occurrence.
		ExternalID: f.UserID + "@" + at,
		OccurredAt: f.FollowedAt,
		Outputs:    map[string]any{"follower": f.UserName, "follower_login": f.UserLogin, "followed_at": at},
	}
}
