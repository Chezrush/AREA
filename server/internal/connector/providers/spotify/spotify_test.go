package spotify_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/spotify"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: spotify.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	provider := built.GetProviders()[0]
	if provider.GetId() != "spotify" || provider.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Fatalf("provider = %v", provider)
	}
}

func TestAccount(t *testing.T) {
	for answer, want := range map[string]catalog.Account{
		"":                                 {ID: "immutable", Label: "Ada"},
		`{"id":"ada","display_name":null}`: {ID: "ada", Label: "ada"},
	} {
		f := &fake{answer: answer}
		if answer != "" {
			f.status = http.StatusOK
		}
		account, err := spotify.Account(context.Background(), f.client(t), "access")
		if err != nil || account != want {
			t.Errorf("account = %+v, %v, want %+v", account, err, want)
		}
		if got := f.received()[0]; got.path != "/v1/me" || got.authorization != "Bearer access" {
			t.Errorf("request = %+v", got)
		}
	}
}

func TestAccountFailures(t *testing.T) {
	for name, f := range map[string]*fake{
		"revoked token":  {status: http.StatusUnauthorized},
		"not registered": {status: http.StatusForbidden},
		"no id":          {status: http.StatusOK, answer: `{}`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := spotify.Account(context.Background(), f.client(t), "access")
			if err == nil {
				t.Fatal("no error")
			}
			if errors.Is(err, catalog.ErrTokenRejected) != (name == "revoked token") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

// poller polls the liked songs of a fake server.
func poller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	client := f.client(t)
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := spotify.SavedTracks(context.Background(), catalog.Call{Client: client, AccessToken: "access"}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func ids(batch catalog.Batch) []string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, strings.TrimPrefix(fmt.Sprint(event.Outputs["track_uri"]), "spotify:track:"))
	}
	return got
}

func TestSavedTracks(t *testing.T) {
	f := &fake{}
	f.save("old", 1)
	poll := poller(t, f)

	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %v", ids(first))
	}
	if again := poll(first.Cursor); len(again.Events) != 0 {
		t.Errorf("nothing was saved: %v", ids(again))
	}

	f.save("one", 2)
	next := poll(first.Cursor)
	want := []catalog.Event{{
		ExternalID: "spotify:track:one@2026-12-14T10:00:02Z",
		OccurredAt: at(2),
		Outputs: map[string]any{
			"track_uri": "spotify:track:one", "track_name": "Song one", "artist_name": "Ada, Grace",
			"track_url": "https://open.spotify.com/track/one", "added_at": "2026-12-14T10:00:02Z",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}

	// A second track saved within the same second as the last one seen.
	f.save("two", 2)
	same := poll(next.Cursor)
	if diff := cmp.Diff([]string{"two"}, ids(same)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(same.Cursor); len(again.Events) != 0 {
		t.Errorf("a track is returned twice: %v", ids(again))
	}
}

func TestSavedTracksOfAnEmptyLibrary(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	first := poll(nil)
	f.save("first", 1)
	if diff := cmp.Diff([]string{"first"}, ids(poll(first.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestSavedTracksOnSeveralPages(t *testing.T) {
	f := &fake{}
	f.save("old", 0)
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	var want []string
	for i := 1; i <= 60; i++ {
		f.save(fmt.Sprint(i), i)
		want = append(want, fmt.Sprint(i))
	}
	// It shifts the last track of the first page to the second one.
	f.afterPage = func() {
		f.afterPage = nil
		f.add("late", 61)
	}
	first := poll(cursor)
	if diff := cmp.Diff(want, ids(first)); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"late"}, ids(poll(first.Cursor))); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestSavedTracksSkipsTheOldestPastItsBound(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	for i := 1; i <= 260; i++ {
		f.save(fmt.Sprint(i), i)
	}
	if got := ids(poll(cursor)); len(got) != 250 || got[0] != "11" {
		t.Errorf("%d events: %v", len(got), got)
	}
}

func TestSavedTracksOfTheSameSecondAcrossPages(t *testing.T) {
	f := &fake{}
	f.save("unseen", 1)
	f.save("seen", 1)
	var want []string
	for i := 2; i <= 50; i++ {
		f.save(fmt.Sprint(i), i)
		want = append(want, fmt.Sprint(i))
	}
	// The track already seen ends the first page, the other starts the second.
	got := ids(poller(t, f)([]byte(`{"since":"2026-12-14T10:00:01Z","seen":["spotify:track:seen"]}`)))
	if diff := cmp.Diff(append([]string{"unseen"}, want...), got); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
}

func TestSavedTracksLeavesOutAnItemWithoutTrack(t *testing.T) {
	f := &fake{}
	poll := poller(t, f)
	cursor := poll(nil).Cursor
	f.saved = []map[string]any{{"added_at": at(1).Format(time.RFC3339), "track": nil}}
	if batch := poll(cursor); len(batch.Events) != 0 {
		t.Errorf("events = %v", batch.Events)
	}
}

func TestSavedTracksWithAnUnreadableCursor(t *testing.T) {
	f := &fake{}
	f.save("old", 1)
	if batch := poller(t, f)([]byte("not a cursor")); len(batch.Events) != 0 {
		t.Errorf("events = %v", ids(batch))
	}
}

func add(client *http.Client, playlist, track string) (map[string]any, error) {
	return spotify.AddToPlaylist(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Params: map[string]any{"playlist": playlist, "track_uri": track},
	}, "run:node")
}

const (
	playlistID = "37i9dQZF1DXcBWIGoYBM5M"
	trackURI   = "spotify:track:4uLU6hMCjMI75M1A2tKUQC"
)

func TestAddToPlaylist(t *testing.T) {
	for _, playlist := range []string{
		playlistID,
		"spotify:playlist:" + playlistID,
		"https://open.spotify.com/playlist/" + playlistID + "?si=a1-b_2&pt=3",
		"https://open.spotify.com/intl-fr/playlist/" + playlistID,
	} {
		f := &fake{}
		outputs, err := add(f.client(t), playlist, trackURI)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(map[string]any{"snapshot_id": "snap"}, outputs); diff != "" {
			t.Errorf("outputs (-want +got):\n%s", diff)
		}
		want := []request{{
			method: http.MethodPost, path: "/v1/playlists/" + playlistID + "/items",
			authorization: "Bearer access", body: `{"uris":["` + trackURI + `"]}`,
		}}
		if diff := cmp.Diff(want, f.received(), cmp.AllowUnexported(request{})); diff != "" {
			t.Errorf("%q: requests (-want +got):\n%s", playlist, diff)
		}
	}
}

func TestAddToPlaylistAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := add((&fake{status: http.StatusCreated, answer: "<html>"}).client(t), playlistID, trackURI)
	if err != nil || len(outputs) != 0 {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}

func TestInvalidParamsSendNothing(t *testing.T) {
	for name, params := range map[string][2]string{
		"no playlist":   {"", trackURI},
		"path":          {"a/../../me", trackURI},
		"escape":        {"a%2Fb", trackURI},
		"other host":    {"https://example.org/playlist/a", trackURI},
		"no track":      {playlistID, ""},
		"not a track":   {playlistID, "spotify:album:a"},
		"two uris":      {playlistID, trackURI + "," + trackURI},
		"track as link": {playlistID, "https://open.spotify.com/track/a"},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{}
			_, err := add(f.client(t), params[0], params[1])
			if apperr.From(err).Code != apperr.WorkflowInvalidParam {
				t.Errorf("error = %v", err)
			}
			if len(f.received()) != 0 {
				t.Error("a request was sent")
			}
		})
	}
}

func TestFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	rejected := func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) }
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			var limited catalog.RateLimitedError
			return errors.As(err, &limited) && limited.RetryAfter == want
		}
	}
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"revoked token": {&fake{status: http.StatusUnauthorized}, rejected},
		"forbidden":     {&fake{status: http.StatusForbidden}, code(apperr.ProviderRejected)},
		"not found":     {&fake{status: http.StatusNotFound}, code(apperr.ProviderRejected)},
		"redirect": {
			&fake{status: http.StatusTemporaryRedirect, header: map[string]string{"Location": "https://example.org/"}},
			code(apperr.ProviderRejected),
		},
		"outage": {&fake{status: http.StatusBadGateway}, code(apperr.ProviderUnavailable)},
		"rate limit": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "12"}},
			waits(12 * time.Second),
		},
		"rate limit without delay": {&fake{status: http.StatusTooManyRequests}, waits(30 * time.Second)},
		"endless rate limit": {
			&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "999999999999"}},
			waits(24 * time.Hour),
		},
		"quota": {
			&fake{status: http.StatusTooManyRequests, answer: `{"error":{"status":429,"reason":"QUOTA_EXCEEDED"}}`},
			code(apperr.ProviderRejected),
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := test.fake.client(t)
			_, pollErr := spotify.SavedTracks(context.Background(), catalog.Call{Client: client}, nil)
			_, addErr := add(client, playlistID, trackURI)
			for kind, err := range map[string]error{"poll": pollErr, "add": addErr} {
				if err == nil || !test.want(err) {
					t.Errorf("%s error = %v", kind, err)
				}
			}
		})
	}
}

type transport func() (*http.Response, error)

func (t transport) RoundTrip(*http.Request) (*http.Response, error) { return t() }

type tooLarge struct{}

func (tooLarge) Read([]byte) (int, error) { return 0, egress.ErrResponseTooLarge }

func TestUnreachableOrUnreadable(t *testing.T) {
	answer := func(body io.Reader) transport {
		return func() (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(body)}, nil
		}
	}
	for name, test := range map[string]struct {
		transport transport
		want      apperr.Code
	}{
		"network":    {func() (*http.Response, error) { return nil, errors.New("connection reset") }, apperr.ProviderUnavailable},
		"unreadable": {answer(strings.NewReader("<html>")), apperr.ProviderUnavailable},
		"oversized":  {answer(tooLarge{}), apperr.ProviderRejected},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := spotify.SavedTracks(context.Background(), catalog.Call{Client: &http.Client{Transport: test.transport}}, nil)
			if apperr.From(err).Code != test.want {
				t.Errorf("error = %v", err)
			}
		})
	}
}
