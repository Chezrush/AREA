package spotify

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const (
	// pageSize is the largest page that Spotify gives.
	pageSize = 50
	// maxPages bounds one poll: past pageSize*maxPages tracks saved since the
	// previous one, the oldest are skipped.
	maxPages = 5
)

// cursor is where the polling of the liked songs stands.
type cursor struct {
	// Since is when the newest track seen was saved; zero for an empty library.
	Since time.Time `json:"since"`
	// Seen holds the tracks saved at Since: several can share a second.
	Seen []string `json:"seen,omitempty"`
}

type savedTrack struct {
	AddedAt time.Time `json:"added_at"`
	Track   track     `json:"track"`
}

// track is what both actions read of a track.
type track struct {
	ID      string `json:"id"`
	URI     string `json:"uri"`
	Name    string `json:"name"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	URLs struct {
		Spotify string `json:"spotify"`
	} `json:"external_urls"`
}

func (t track) artistNames() string {
	names := make([]string, len(t.Artists))
	for i, artist := range t.Artists {
		names[i] = artist.Name
	}
	return strings.Join(names, ", ")
}

// SavedTracks returns the tracks saved to the liked songs since the cursor.
// Without a readable cursor it only notes where the library stands. Spotify
// lists the newest first.
func SavedTracks(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	var previous cursor
	baseline := json.Unmarshal(raw, &previous) != nil
	if baseline {
		previous = cursor{}
	}
	found, err := savedSince(ctx, call, previous, baseline)
	if err != nil {
		return catalog.Batch{}, err
	}
	batch := catalog.Batch{}
	if !baseline {
		for _, item := range found {
			batch.Events = append(batch.Events, event(item))
		}
	}
	batch.Cursor, err = json.Marshal(advance(previous, found))
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("spotify: encode the cursor: %w", err)
	}
	return batch, nil
}

// savedSince returns the tracks saved since the cursor, oldest first. For a
// baseline it reads the newest page only.
func savedSince(ctx context.Context, call catalog.Call, previous cursor, baseline bool) ([]savedTrack, error) {
	var found []savedTrack
	for page := range maxPages {
		items, err := savedPage(ctx, call, page*pageSize)
		if err != nil {
			return nil, err
		}
		reached := len(items) < pageSize
		for _, item := range items {
			switch {
			// Only an older track ends the reading: those of the same second are
			// in no known order.
			case item.AddedAt.Before(previous.Since):
				reached = true
			case item.Track.URI == "":
			case item.AddedAt.Equal(previous.Since) && slices.Contains(previous.Seen, item.Track.URI):
			default:
				found = append(found, item)
			}
		}
		if baseline || reached {
			break
		}
	}

	// Oldest first. A track saved between two pages shifts one of them to the
	// next page, where it is read a second time.
	slices.SortStableFunc(found, func(a, b savedTrack) int {
		return cmp.Or(a.AddedAt.Compare(b.AddedAt), strings.Compare(a.Track.URI, b.Track.URI))
	})
	return slices.CompactFunc(found, func(a, b savedTrack) bool {
		return a.AddedAt.Equal(b.AddedAt) && a.Track.URI == b.Track.URI
	}), nil
}

// advance moves the cursor past the tracks found, which are oldest first.
func advance(previous cursor, found []savedTrack) cursor {
	next := previous
	for _, item := range found {
		if item.AddedAt.After(next.Since) {
			next = cursor{Since: item.AddedAt}
		}
		if item.AddedAt.Equal(next.Since) {
			next.Seen = append(next.Seen, item.Track.URI)
		}
	}
	return next
}

func savedPage(ctx context.Context, call catalog.Call, offset int) ([]savedTrack, error) {
	resp, err := send(ctx, call, http.MethodGet, fmt.Sprintf("/me/tracks?limit=%d&offset=%d", pageSize, offset), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var page struct {
		Items []savedTrack `json:"items"`
	}
	if err := decode(resp, &page); err != nil {
		return nil, err
	}
	return page.Items, nil
}

func event(item savedTrack) catalog.Event {
	at := item.AddedAt.UTC().Format(time.RFC3339)
	return catalog.Event{
		// A track saved again is a new occurrence.
		ExternalID: item.Track.URI + "@" + at,
		OccurredAt: item.AddedAt,
		Outputs: map[string]any{
			"track_uri":   item.Track.URI,
			"track_name":  item.Track.Name,
			"artist_name": item.Track.artistNames(),
			"track_url":   item.Track.URLs.Spotify,
			"added_at":    at,
		},
	}
}
