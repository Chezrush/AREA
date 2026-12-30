package github_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// history is the Git side of the fake repository.
type history struct {
	// commits are in the order of their dates.
	commits  []gitCommit
	branches map[string]string
}

type gitCommit struct {
	sha, message string
	parents      []string
	// written is the minute of its author date, which a rewrite keeps.
	written int
	// login is empty when no account has the address of the author.
	login string
}

// push adds commits to a branch, each one on top of the previous, and returns the
// sha of the last. A commit is written "sha" or "sha=message".
func (f *fake) push(branch string, commits ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, given := range commits {
		sha, message, _ := strings.Cut(given, "=")
		var parents []string
		if head := f.history.branches[branch]; head != "" {
			parents = []string{head}
		}
		f.history.add(gitCommit{sha: sha, message: message, parents: parents, written: len(f.history.commits), login: "ada"})
		f.history.move(branch, sha)
	}
}

// force moves a branch to a commit made of the given ones, as a forced push does.
func (f *fake) force(branch string, commits ...gitCommit) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range commits {
		f.history.add(c)
		f.history.move(branch, c.sha)
	}
}

func (h *history) add(c gitCommit) {
	if !slices.ContainsFunc(h.commits, func(known gitCommit) bool { return known.sha == c.sha }) {
		h.commits = append(h.commits, c)
	}
}

func (h *history) move(branch, sha string) {
	if h.branches == nil {
		h.branches = map[string]string{}
	}
	h.branches[branch] = sha
}

// reachable holds the commits that lead to sha; nil when it is unknown.
func (h *history) reachable(sha string) map[string]bool {
	found := map[string]bool{}
	pending := []string{sha}
	for len(pending) > 0 {
		i := slices.IndexFunc(h.commits, func(c gitCommit) bool { return c.sha == pending[0] })
		if i < 0 {
			return nil
		}
		found[pending[0]] = true
		pending = append(pending[1:], h.commits[i].parents...)
	}
	return found
}

// json lists the commits that keep accepts, the oldest first.
func (h *history) json(keep func(sha string) bool) []map[string]any {
	listed := []map[string]any{}
	for i, c := range h.commits {
		if !keep(c.sha) {
			continue
		}
		date := func(minute int) string {
			return time.Date(2026, 12, 14, 10, minute, 0, 0, time.UTC).Format(time.RFC3339)
		}
		commit := map[string]any{
			"sha": c.sha, "html_url": "https://github.com/octo/repo/commit/" + c.sha, "author": nil,
			"commit": map[string]any{
				"message":   c.message,
				"author":    map[string]any{"name": "Ada\u202e", "email": "ada@example.com", "date": date(c.written)},
				"committer": map[string]any{"name": "GitHub", "email": "noreply@github.com", "date": date(i)},
			},
		}
		if c.login != "" {
			commit["author"] = map[string]any{"login": c.login}
		}
		listed = append(listed, commit)
	}
	return listed
}

func (f *fake) commits(w http.ResponseWriter, r *http.Request) {
	if len(f.history.commits) == 0 {
		w.WriteHeader(http.StatusConflict)
		return
	}
	start := r.URL.Query().Get("sha")
	if start == "" {
		start = "main"
	}
	if head := f.history.branches[start]; head != "" {
		start = head
	}
	reachable := f.history.reachable(start)
	if reachable == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	listed := f.history.json(func(sha string) bool { return reachable[sha] })
	slices.Reverse(listed)
	f.page(w, r, listed)
}

// compare answers the commits of the head that the base does not have, by page,
// or the 250 most recent ones when no page is asked for.
func (f *fake) compare(w http.ResponseWriter, r *http.Request) {
	base, head, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/repos/octo/repo/compare/"), "...")
	from, to := f.history.reachable(base), f.history.reachable(head)
	related := false
	for sha := range from {
		related = related || to[sha]
	}
	if !related {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	ahead := f.history.json(func(sha string) bool { return to[sha] && !from[sha] })
	behind := f.history.json(func(sha string) bool { return from[sha] && !to[sha] })
	status := "identical"
	switch {
	case len(ahead) > 0 && len(behind) > 0:
		status = "diverged"
	case len(ahead) > 0:
		status = "ahead"
	case len(behind) > 0:
		status = "behind"
	}
	listed := ahead[max(0, len(ahead)-250):]
	if size, err := strconv.Atoi(r.URL.Query().Get("per_page")); err == nil {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		start := min((page-1)*size, len(ahead))
		listed = ahead[start:min(start+size, len(ahead))]
	}
	encoded, _ := json.Marshal(listed)
	// The changes of the files are not worth reading: here they cannot be.
	_, _ = fmt.Fprintf(w, `{"url":"x","merge_base_commit":{"sha":"x"},"status":%q,"total_commits":%d,"commits":%s,"files":[too large`, status, len(ahead), encoded)
}
