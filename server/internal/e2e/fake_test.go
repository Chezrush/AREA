package e2e

import (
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

// fakeProviders is one server that plays GitHub and Discord: their routes do
// not overlap. It records every request as "METHOD path body".
type fakeProviders struct {
	mu       sync.Mutex
	issues   []map[string]any // newest first
	requests []string
	// discordDown answers 503 to every message, recorded as "REFUSED POST ...".
	discordDown bool
	// commentsDown does the same to the comments on GitHub.
	commentsDown bool
}

func newFakeProviders(t *testing.T) *fakeProviders {
	t.Helper()
	f := &fakeProviders{}
	// Issue 1 exists before the workflow: it must never start a run.
	f.open("An issue opened before the workflow")
	return f
}

// open adds an issue to octo/repo with the next number.
func (f *fakeProviders) open(title string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	number := len(f.issues) + 1
	f.issues = slices.Insert(f.issues, 0, map[string]any{
		"id": 1000 + number, "number": number, "title": title, "body": nil,
		"html_url":   "https://github.com/octo/repo/issues/" + strconv.Itoa(number),
		"created_at": time.Now().UTC().Format(time.RFC3339),
		"user":       map[string]any{"login": "ada"},
	})
}

func (f *fakeProviders) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+" "+string(body))
	w.Header().Set("Content-Type", "application/json")
	answer := func(status int, v any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	switch path := r.URL.Path; {
	case path == "/login/oauth/access_token":
		answer(http.StatusOK, map[string]any{"access_token": "github-token", "token_type": "bearer", "scope": "public_repo"})
	case path == "/user/repos":
		answer(http.StatusOK, []map[string]any{{"full_name": "octo/repo"}})
	case path == "/applications/fake-github_client_id/token" && r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	case path == "/user":
		answer(http.StatusOK, map[string]any{"id": 42, "login": "ada"})
	case path == "/repos/octo/repo/issues" && r.Method == http.MethodGet:
		answer(http.StatusOK, f.issues)
	case strings.HasPrefix(path, "/repos/octo/repo/issues/") && r.Method == http.MethodPost && f.commentsDown:
		f.requests[len(f.requests)-1] = "REFUSED " + f.requests[len(f.requests)-1]
		answer(http.StatusServiceUnavailable, map[string]any{"message": "Service Unavailable"})
	case strings.HasPrefix(path, "/repos/octo/repo/issues/") && strings.HasSuffix(path, "/comments") && r.Method == http.MethodPost:
		answer(http.StatusCreated, map[string]any{"id": 7, "html_url": "https://github.com" + path + "#issuecomment-7"})
	case path == "/api/oauth2/token":
		answer(http.StatusOK, map[string]any{
			"access_token": "discord-token", "token_type": "Bearer", "expires_in": 604800,
			"refresh_token": "discord-refresh", "scope": "identify webhook.incoming",
			"webhook": map[string]any{"url": "https://discord.com/api/webhooks/123/webhook-token"},
		})
	case path == "/api/v10/users/@me":
		answer(http.StatusOK, map[string]any{"id": "77", "username": "ada"})
	case path == "/api/webhooks/123/webhook-token" && r.Method == http.MethodPost && f.discordDown:
		f.requests[len(f.requests)-1] = "REFUSED " + f.requests[len(f.requests)-1]
		answer(http.StatusServiceUnavailable, map[string]any{"message": "Service Unavailable"})
	case path == "/api/webhooks/123/webhook-token" && r.Method == http.MethodPost:
		answer(http.StatusOK, map[string]any{"id": "900", "channel_id": "800"})
	default:
		answer(http.StatusNotFound, map[string]any{"message": "Not Found"})
	}
}

// client sends every request to the fake server, whatever host it names, and
// hands a redirect back as the client of egress does.
func (f *fakeProviders) client(t *testing.T) *http.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{
		Timeout:       callTimeout,
		Transport:     redirected{to: target, next: server.Client().Transport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// setDiscordDown makes Discord refuse the messages, or accept them again.
func (f *fakeProviders) setDiscordDown(down bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.discordDown = down
}

// setCommentsDown makes GitHub refuse the comments, or accept them again.
func (f *fakeProviders) setCommentsDown(down bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commentsDown = down
}

// received returns the requests that start with prefix.
func (f *fakeProviders) received(prefix string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var found []string
	for _, r := range f.requests {
		if strings.HasPrefix(r, prefix) {
			found = append(found, r)
		}
	}
	return found
}

// issueReads counts the polls of the repository.
func (f *fakeProviders) issueReads() int {
	return len(f.received("GET /repos/octo/repo/issues "))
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
