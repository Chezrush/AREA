package spotify_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/spotify"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const wantedID = "3Tu7uWBecS6GsLsL8UONKn"

func playing(id string, isPlaying bool, progress int) string {
	return fmt.Sprintf(`{"is_playing":%t,"progress_ms":%d,"item":{"id":%q,"uri":"spotify:track:%s","name":"Song","artists":[{"name":"Ada"},{"name":"Grace"}],"external_urls":{"spotify":"https://open.spotify.com/track/%s"}}}`,
		isPlaying, progress, id, id, id)
}

// seenAt is the time of every poll of these tests.
var seenAt = time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)

func watch(client *http.Client, track string, cursor []byte) (catalog.Batch, error) {
	return spotify.PlayingTrack(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Params: map[string]any{"track": track}, Now: seenAt,
	}, cursor)
}

// listen polls once per step and returns how many events each step gave.
func listen(t *testing.T, steps ...string) []int {
	t.Helper()
	f := &fake{}
	client := f.client(t)
	var cursor []byte
	var got []int
	seen := map[string]bool{}
	for _, step := range steps {
		f.playing = step
		batch, err := watch(client, wantedID, cursor)
		if err != nil {
			t.Fatal(err)
		}
		for _, event := range batch.Events {
			if seen[event.ExternalID] {
				t.Errorf("id %q is used twice", event.ExternalID)
			}
			seen[event.ExternalID] = true
		}
		cursor = batch.Cursor
		got = append(got, len(batch.Events))
	}
	return got
}

func TestPlayingTrackStarts(t *testing.T) {
	other := playing("other", true, 5000)
	on := func(progress int) string { return playing(wantedID, true, progress) }
	paused := func(progress int) string { return playing(wantedID, false, progress) }
	const nothing = ""
	for name, test := range map[string]struct {
		steps []string
		want  []int
	}{
		"starts once":                  {[]string{other, on(1000), on(20000)}, []int{0, 1, 0}},
		"from silence":                 {[]string{nothing, on(1000)}, []int{0, 1}},
		"already playing at baseline":  {[]string{on(1000), on(20000)}, []int{0, 0}},
		"paused at baseline":           {[]string{paused(1000), on(1000)}, []int{0, 0}},
		"pause and resume":             {[]string{other, on(1000), paused(9000), on(9000)}, []int{0, 1, 0, 0}},
		"long pause and resume":        {[]string{other, on(30000), paused(40000), nothing, on(41000)}, []int{0, 1, 0, 0, 0}},
		"loaded paused, then played":   {[]string{other, paused(0), on(2000)}, []int{0, 0, 1}},
		"again after another track":    {[]string{other, on(1000), other, on(1000)}, []int{0, 1, 0, 1}},
		"again after nothing":          {[]string{other, on(90000), nothing, on(3000)}, []int{0, 1, 0, 1}},
		"an advertisement in between":  {[]string{other, on(30000), `{"is_playing":true,"item":null}`, on(31000)}, []int{0, 1, 0, 0}},
		"another track never counts":   {[]string{nothing, other, other}, []int{0, 0, 0}},
		"seeking back is not a replay": {[]string{other, on(60000), on(1000)}, []int{0, 1, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			if diff := cmp.Diff(test.want, listen(t, test.steps...)); diff != "" {
				t.Errorf("events per poll (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlayingTrackEvent(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	baseline := func() []byte {
		f.playing = ""
		batch, err := watch(client, wantedID, nil)
		if err != nil {
			t.Fatal(err)
		}
		f.playing = playing(wantedID, true, 100)
		return batch.Cursor
	}
	one := func(cursor []byte) catalog.Event {
		batch, err := watch(client, wantedID, cursor)
		if err != nil || len(batch.Events) != 1 {
			t.Fatalf("batch = %+v, %v", batch, err)
		}
		return batch.Events[0]
	}

	cursor := baseline()
	first := one(cursor)
	want := map[string]any{
		"title": "Song", "artists": "Ada, Grace", "url": "https://open.spotify.com/track/" + wantedID,
		"track_uri": "spotify:track:" + wantedID,
	}
	if diff := cmp.Diff(want, first.Outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	if !first.OccurredAt.Equal(seenAt) || first.ExternalID == "" {
		t.Errorf("event = %+v", first)
	}
	if again := one(cursor); again.ExternalID != first.ExternalID {
		t.Errorf("the same poll gives %q then %q", first.ExternalID, again.ExternalID)
	}
	if after := one(baseline()); after.ExternalID == first.ExternalID {
		t.Errorf("a new baseline reuses %q", after.ExternalID)
	}
}

func TestPlayingTrackForms(t *testing.T) {
	for _, track := range []string{
		wantedID,
		"spotify:track:" + wantedID,
		"https://open.spotify.com/track/" + wantedID + "?si=a1-b_2",
		"https://open.spotify.com/intl-fr/track/" + wantedID,
	} {
		f := &fake{}
		client := f.client(t)
		first, err := watch(client, track, nil)
		if err != nil {
			t.Fatalf("%q: %v", track, err)
		}
		f.playing = playing(wantedID, true, 100)
		if next, err := watch(client, track, first.Cursor); err != nil || len(next.Events) != 1 {
			t.Errorf("%q: batch = %+v, %v", track, next, err)
		}
	}
}

func TestPlayingTrackFailures(t *testing.T) {
	for _, track := range []string{"", "spotify:album:a", "https://example.org/track/a", "a/b"} {
		f := &fake{}
		if _, err := watch(f.client(t), track, nil); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", track, err)
		}
		if len(f.received()) != 0 {
			t.Errorf("%q: a request was sent", track)
		}
	}
	revoked := &fake{status: http.StatusUnauthorized}
	if _, err := watch(revoked.client(t), wantedID, nil); !errors.Is(err, catalog.ErrTokenRejected) {
		t.Errorf("error = %v", err)
	}
}
