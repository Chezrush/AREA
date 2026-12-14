package spotify_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

// request is what the fake server received.
type request struct {
	method, path, authorization, body string
}

// fake is a Spotify server. With a status it gives that answer to every request;
// without one it serves the account, the liked songs and the playlists.
type fake struct {
	status int
	header map[string]string
	answer string
	// afterPage runs once a page of liked songs is served.
	afterPage func()

	// playing is the answer of the player; empty: nothing plays.
	playing string

	mu       sync.Mutex
	saved    []map[string]any // newest first
	requests []request
}

func at(second int) time.Time { return time.Date(2026, 12, 14, 10, 0, second, 0, time.UTC) }

// save adds a track to the liked songs at the given second.
func (f *fake) save(id string, second int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.add(id, second)
}

// add is save for a caller that holds the lock.
func (f *fake) add(id string, second int) {
	f.saved = slices.Insert(f.saved, 0, map[string]any{
		"added_at": at(second).Format(time.RFC3339),
		"track": map[string]any{
			"uri": "spotify:track:" + id, "name": "Song " + id,
			"artists":       []map[string]any{{"name": "Ada"}, {"name": "Grace"}},
			"external_urls": map[string]any{"spotify": "https://open.spotify.com/track/" + id},
		},
	})
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.EscapedPath(),
		authorization: r.Header.Get("Authorization"), body: string(body),
	})
	for name, value := range f.header {
		w.Header().Set(name, value)
	}
	switch {
	case f.status != 0:
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.answer)
	case r.URL.Path == "/v1/me":
		_, _ = io.WriteString(w, `{"id":"ada","account_id":"immutable","display_name":"Ada"}`)
	case r.URL.Path == "/v1/me/player/currently-playing":
		if f.playing == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.WriteString(w, f.playing)
	case r.Method == http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"snapshot_id":"snap"}`)
	default:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		from := min(offset, len(f.saved))
		_ = json.NewEncoder(w).Encode(map[string]any{"items": f.saved[from:min(from+limit, len(f.saved))]})
		if f.afterPage != nil {
			f.afterPage()
		}
	}
}

// client returns a client that reaches the fake server, whatever host is asked.
func (f *fake) client(t *testing.T) *http.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{
		Transport: redirected{to: target, next: server.Client().Transport},
		// As the production client, it hands a redirect back.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (f *fake) received() []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

type redirected struct {
	to   *url.URL
	next http.RoundTripper
}

func (r redirected) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = r.to.Scheme, r.to.Host
	return r.next.RoundTrip(clone)
}
