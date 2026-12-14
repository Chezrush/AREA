package github_test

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
	method, path, query, authorization, ifNoneMatch, body string
}

// fake is a GitHub server. With a status it gives that answer to every request;
// without one it serves the account, the issues of a repository and comments.
type fake struct {
	status int
	header map[string]string
	answer string
	// afterPage runs once a page of issues is served.
	afterPage func()

	mu       sync.Mutex
	items    []map[string]any // newest first
	requests []request
}

// open adds an issue, or a pull request, with the next number.
func (f *fake) open(pullRequest bool, title string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.add(pullRequest, title)
}

// add is open for a caller that holds the lock.
func (f *fake) add(pullRequest bool, title string) {
	number := len(f.items) + 1
	item := map[string]any{
		"id": 1000 + number, "number": number, "title": title, "body": nil,
		"html_url":   "https://github.com/octo/repo/issues/" + strconv.Itoa(number),
		"created_at": time.Date(2026, 12, 14, 10, 0, number, 0, time.UTC).Format(time.RFC3339),
		"user":       map[string]any{"login": "ada"},
	}
	if pullRequest {
		item["pull_request"] = map[string]any{"url": "x"}
	}
	f.items = slices.Insert(f.items, 0, item)
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{
		method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery,
		authorization: r.Header.Get("Authorization"), ifNoneMatch: r.Header.Get("If-None-Match"), body: string(body),
	})
	for name, value := range f.header {
		w.Header().Set(name, value)
	}
	switch {
	case f.status != 0:
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.answer)
	case r.URL.Path == "/user":
		_, _ = io.WriteString(w, `{"id":42,"login":"ada"}`)
	case r.Method == http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":7,"html_url":"https://github.com/octo/repo/issues/1#issuecomment-7"}`)
	default:
		etag := `"` + strconv.Itoa(len(f.items)) + f.header["X-Test-Edit"] + `"`
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		from := min((page-1)*size, len(f.items))
		_ = json.NewEncoder(w).Encode(f.items[from:min(from+size, len(f.items))])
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
