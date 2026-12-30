package github_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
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
	method, path, query, authorization, ifNoneMatch, body string
}

// fake is a GitHub server. With a status it gives that answer to every request;
// without one it serves the account and the repository octo/repo.
type fake struct {
	status int
	header map[string]string
	answer string
	// afterPage runs once a page of issues is served.
	afterPage func()

	mu       sync.Mutex
	items    []map[string]any // issues and pull requests, newest first
	history  history
	releases []map[string]any
	labels   []string
	// labelsDropped says that the account may not label an issue.
	labelsDropped bool
	requests      []request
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
		"state":      "open",
	}
	if pullRequest {
		item["pull_request"] = map[string]any{"url": "x"}
		// GitHub only lists the open ones unless it is asked for all.
		item["state"] = "closed"
		item["base"], item["head"] = map[string]any{"ref": "main"}, map[string]any{"ref": "topic/" + strconv.Itoa(number)}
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
	case r.Method == http.MethodPost && r.URL.Path == "/repos/octo/repo/issues":
		var issue struct {
			Title string `json:"title"`
		}
		if json.Unmarshal(body, &issue) != nil || issue.Title == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		f.add(false, issue.Title)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(f.items[0])
	case strings.HasPrefix(r.URL.Path, "/repos/octo/repo/labels/"), strings.HasSuffix(r.URL.Path, "/labels"):
		f.label(w, r, body)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/comments"):
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":7,"html_url":"https://github.com/octo/repo/issues/1#issuecomment-7"}`)
	case r.URL.Path == "/repos/octo/repo/issues":
		f.list(w, r, f.items)
	case r.URL.Path == "/repos/octo/repo/pulls":
		var pulls []map[string]any
		for _, item := range f.items {
			if item["pull_request"] != nil {
				pull := maps.Clone(item)
				delete(pull, "pull_request")
				pulls = append(pulls, pull)
			}
		}
		f.list(w, r, pulls)
	case r.URL.Path == "/repos/octo/repo/releases":
		f.page(w, r, f.releases)
	case r.URL.Path == "/repos/octo/repo/commits":
		f.commits(w, r)
	case strings.HasPrefix(r.URL.Path, "/repos/octo/repo/compare/"):
		f.compare(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// list answers a page of items, which are the newest first, with the defaults
// of GitHub for what the query leaves out.
func (f *fake) list(w http.ResponseWriter, r *http.Request, items []map[string]any) {
	query := r.URL.Query()
	listed := []map[string]any{}
	for _, item := range items {
		if query.Get("state") == "all" || item["state"] == "open" {
			listed = append(listed, item)
		}
	}
	if query.Get("sort") != "created" || query.Get("direction") != "desc" {
		slices.Reverse(listed)
	}
	f.page(w, r, listed)
}

// page answers the page asked for, or 304 when nothing changed since the ETag of
// the request.
func (f *fake) page(w http.ResponseWriter, r *http.Request, listed []map[string]any) {
	size, err := strconv.Atoi(r.URL.Query().Get("per_page"))
	if err != nil {
		size = 30
	}
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}
	from := min((page-1)*size, len(listed))
	content, _ := json.Marshal(append([]map[string]any{}, listed[from:min(from+size, len(listed))]...))
	etag := fmt.Sprintf("%q", fmt.Sprintf("%x", sha256.Sum256(append(content, f.header["X-Test-Edit"]...))))
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(content)
	if f.afterPage != nil {
		f.afterPage()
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
