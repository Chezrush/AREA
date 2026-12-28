package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// wantedPattern accepts what a user can copy from Spotify and captures the id.
var wantedPattern = regexp.MustCompile(`^(?:spotify:track:|https://open\.spotify\.com/(?:intl-[a-z]{2}(?:-[A-Za-z]{2})?/)?track/)?([A-Za-z0-9]{1,64})(?:\?[A-Za-z0-9=&_-]*)?$`)

// playback is where the watch of one track stands.
type playback struct {
	// Base is drawn with each baseline, so that a new one never reuses an event
	// id.
	Base string `json:"base"`
	// Starts counts the events since the baseline.
	Starts int `json:"starts"`
	// On says that the track has started and no other one was seen since.
	On bool `json:"on,omitempty"`
	// Gap says that Spotify reported nothing playing since the track was seen.
	Gap bool `json:"gap,omitempty"`
	// Progress is how far into the track it was last seen playing, in
	// milliseconds.
	Progress int64 `json:"progress,omitempty"`
}

type nowPlaying struct {
	IsPlaying bool  `json:"is_playing"`
	Progress  int64 `json:"progress_ms"`
	// Item is nil during an advertisement.
	Item *track `json:"item"`
}

// PlayingTrack returns one event when the wanted track starts playing. A track
// that is already there on the first poll gives none, and neither do a pause and
// its resume.
func PlayingTrack(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	param, _ := call.Params["track"].(string)
	wanted := wantedPattern.FindStringSubmatch(param)
	if wanted == nil {
		return catalog.Batch{}, apperr.New(apperr.WorkflowInvalidParam, "A track is given by its link, its URI or its id.")
	}
	var state playback
	baseline := json.Unmarshal(raw, &state) != nil || state.Base == ""
	if baseline {
		state = playback{Base: uuid.NewV4().String()}
	}
	current, err := currentlyPlaying(ctx, call)
	if err != nil {
		return catalog.Batch{}, err
	}

	batch := catalog.Batch{}
	switch {
	case current.Item == nil:
		// The track may only be paused for long, or an advertisement plays.
		state.Gap = state.On
	case current.Item.ID != wanted[1]:
		state.On, state.Gap, state.Progress = false, false, 0
	case baseline:
		state.On, state.Progress = true, current.Progress
	case current.IsPlaying:
		// After a gap, a track that went back is a new listening, not a resume.
		if !state.On || state.Gap && current.Progress < state.Progress {
			state.Starts++
			batch.Events = []catalog.Event{started(state, *current.Item, call.Now)}
		}
		state.On, state.Gap, state.Progress = true, false, current.Progress
	}
	batch.Cursor, err = json.Marshal(state)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("spotify: encode the cursor: %w", err)
	}
	return batch, nil
}

// currentlyPlaying returns a zero value when nothing plays.
func currentlyPlaying(ctx context.Context, call catalog.Call) (nowPlaying, error) {
	var current nowPlaying
	resp, err := send(ctx, call, http.MethodGet, "/me/player/currently-playing", nil)
	if err != nil {
		return current, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return current, nil
	}
	return current, decode(resp, &current)
}

func started(state playback, item track, now time.Time) catalog.Event {
	return catalog.Event{
		// The same poll of the same cursor names the same occurrence.
		ExternalID: fmt.Sprintf("%s:%d", state.Base, state.Starts),
		OccurredAt: now.UTC(),
		Outputs: map[string]any{
			"title":     item.Name,
			"artists":   item.artistNames(),
			"url":       item.URLs.Spotify,
			"track_uri": item.URI,
		},
	}
}
