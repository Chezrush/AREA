package twitch_test

import (
	"cmp"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// request is what the fake server received.
type request struct {
	method, path, query, authorization, clientID, body string
}

// fake is a Twitch server. With a status it gives that answer to every request
// of the API, and with revoked it refuses the token when it is validated.
type fake struct {
	status  int
	header  map[string]string
	answer  string
	revoked bool
	// scopes are those of the token; nil for all that the provider asks for.
	scopes []string
	// posted replaces the answer to a chat message.
	posted string

	mu   sync.Mutex
	live []map[string]any // most viewers first
	// followers holds the most recent one first.
	followers []map[string]any
	requests  []request
}

var categories = []map[string]string{
	{"id": "1", "name": "Chess Boxing"}, {"id": "743", "name": "Chess"}, {"id": "2", "name": "God of War"}, {"id": "65360", "name": "Go"},
}

func at(second int) time.Time { return time.Date(2026, 12, 14, 10, 0, second, 0, time.UTC) }

// goLive starts a stream, which has more viewers than the others.
func (f *fake) goLive(id string, second int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.live = slices.Insert(f.live, 0, map[string]any{
		"id": id, "user_login": "ada" + id, "user_name": "Ada" + id, "game_name": "Chess", "title": "Stream " + id,
		"started_at": at(second).Format(time.RFC3339),
	})
}

// follow adds a follower to the channel of the user.
func (f *fake) follow(id string, second int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.followers = slices.Insert(f.followers, 0, map[string]any{
		"user_id": id, "user_login": "ada" + id, "user_name": "Ada" + id, "followed_at": at(second).Format(time.RFC3339),
	})
}

func (f *fake) granted() []string {
	if f.scopes == nil {
		return []string{"user:read:follows", "moderator:read:followers", "user:write:chat", "channel:manage:broadcast"}
	}
	return f.scopes
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, authorization: r.Header.Get("Authorization"),
		clientID: r.Header.Get("Client-Id"), body: string(body),
	})
	if r.URL.Path == "/oauth2/validate" {
		if f.revoked {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"status":401,"message":"invalid access token"}`)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id": "client", "login": "grace", "user_id": "42", "scopes": f.granted(), "expires_in": 5000,
		})
		return
	}
	for name, value := range f.header {
		w.Header().Set(name, value)
	}
	switch {
	case f.status != 0:
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.answer)
	case r.URL.Path == "/helix/streams/followed":
		page(w, r, f.live)
	case r.URL.Path == "/helix/users":
		users := []map[string]string{}
		if r.URL.Query().Get("login") == "ada" {
			users = append(users, map[string]string{"id": "7", "login": "ada", "display_name": "Ada"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": users})
	case r.URL.Path == "/helix/search/categories":
		// A search also returns what only looks like the query, and here never
		// reaches the category "Go".
		found := []map[string]string{}
		for _, item := range categories {
			if strings.Contains(strings.ToLower(item["name"]), strings.ToLower(r.URL.Query().Get("query"))) && item["name"] != "Go" {
				found = append(found, item)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": found, "pagination": map[string]string{}})
	case r.URL.Path == "/helix/games":
		found := []map[string]string{}
		for _, item := range categories {
			if item["name"] == r.URL.Query().Get("name") {
				found = append(found, item)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": found})
	case r.URL.Path == "/helix/channels" && r.Method == http.MethodPatch:
		w.WriteHeader(http.StatusNoContent)
	case r.URL.Path == "/helix/chat/messages":
		_, _ = io.WriteString(w, cmp.Or(f.posted, `{"data":[{"message_id":"abc","is_sent":true,"drop_reason":null}]}`))
	case r.URL.Path == "/helix/channels/followers":
		page(w, r, f.followers)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// page answers one page of a list. As Twitch does, a full page has a cursor even
// when nothing follows.
func page(w http.ResponseWriter, r *http.Request, items []map[string]any) {
	size, _ := strconv.Atoi(r.URL.Query().Get("first"))
	from, _ := strconv.Atoi(r.URL.Query().Get("after"))
	to := min(from+size, len(items))
	pagination := map[string]string{}
	if to-from == size {
		pagination["cursor"] = strconv.Itoa(to)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"total": len(items), "data": append([]map[string]any{}, items[from:to]...), "pagination": pagination})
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
	return &http.Client{Transport: redirected{to: target, next: server.Client().Transport}}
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
