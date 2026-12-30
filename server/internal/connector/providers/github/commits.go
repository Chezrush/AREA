package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	commitPageSize = 50
	// maxCommitPages bounds the commits reported when the branch moves: past
	// commitPageSize*maxCommitPages, the oldest are skipped.
	maxCommitPages = 5
)

// branchPattern is the one of the manifest.
var branchPattern = regexp.MustCompile(`^[^\x00-\x20\x7f~^:?*\[\\]{1,255}$`)

// commitCursor is where the watch of one branch stands.
type commitCursor struct {
	// ETag of the head of the branch, to ask only for what changed.
	ETag string `json:"etag,omitempty"`
	// Last is the head whose history is reported; Empty replaces it for a
	// repository without any commit.
	Last  string `json:"last,omitempty"`
	Empty bool   `json:"empty,omitempty"`
	// Target is the head being reported and Page the next page of its commits,
	// when they do not fit in one poll.
	Target string `json:"target,omitempty"`
	Page   int    `json:"page,omitempty"`
}

type commit struct {
	SHA    string `json:"sha"`
	URL    string `json:"html_url"`
	Commit struct {
		Message   string    `json:"message"`
		Author    signature `json:"author"`
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
	// Author is the GitHub account; empty when no account has the address.
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
}

// signature is who wrote a commit, and when: both stay when it is rewritten.
type signature struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

// NewCommit returns the commits that reached a branch since the cursor, in the
// order of GitHub. Without a readable cursor, or when GitHub no longer knows the
// commit it names, it only notes the head of the branch.
func NewCommit(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	name, path, err := repository(call.Params)
	if err != nil {
		return catalog.Batch{}, err
	}
	branch, given := call.Params["branch"].(string)
	if given && !branchPattern.MatchString(branch) {
		return catalog.Batch{}, apperr.New(apperr.WorkflowInvalidParam, "This is not the name of a branch.")
	}
	var from commitCursor
	baseline := json.Unmarshal(raw, &from) != nil || from.Last == "" && !from.Empty
	if baseline {
		from = commitCursor{}
	}
	if from.Target == "" {
		head, tag, err := branchHead(ctx, call, path, branch, from.ETag)
		if err != nil {
			return catalog.Batch{}, err
		}
		if baseline || head == "" || head == from.Last {
			return commitBatch(commitCursor{ETag: tag, Last: cmp.Or(head, from.Last), Empty: head == "" && from.Last == ""}, nil)
		}
		from.ETag, from.Target = tag, head
	}

	fresh, next, err := pushed(ctx, call, path, from)
	if status, ok := errors.AsType[catalog.StatusError](err); ok && status == http.StatusNotFound {
		// The last commit is gone, or shares no history with the new head.
		return commitBatch(commitCursor{ETag: from.ETag, Last: from.Target}, nil)
	}
	if err != nil {
		return catalog.Batch{}, err
	}
	events := make([]catalog.Event, len(fresh))
	for i, c := range fresh {
		events[i] = catalog.Event{
			// A commit is in many repositories and branches.
			ExternalID: name + "@" + branch + ":" + c.SHA,
			// GitHub does not say when a commit was pushed: its own dates can be
			// much older.
			OccurredAt: call.Now,
			Outputs:    c.outputs(name),
		}
	}
	return commitBatch(next, events)
}

func commitBatch(next commitCursor, events []catalog.Event) (catalog.Batch, error) {
	raw, err := json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("github: encode the cursor: %w", err)
	}
	return catalog.Batch{Events: events, Cursor: raw, HasMore: next.Target != ""}, nil
}

func (c commit) outputs(repository string) map[string]any {
	message, _, _ := strings.Cut(strings.TrimSpace(c.Commit.Message), "\n")
	outputs := map[string]any{
		"repository": repository,
		"sha":        c.SHA,
		"author":     cmp.Or(c.Author.Login, singleLine(c.Commit.Author.Name)),
		"message":    singleLine(strings.TrimSpace(message)),
		"url":        c.URL,
	}
	if !c.Commit.Committer.Date.IsZero() {
		outputs["committed_at"] = c.Commit.Committer.Date.UTC().Format(time.RFC3339)
	}
	return outputs
}

// singleLine makes a text that GitHub took from Git safe to reuse in a title:
// Git accepts any character in it.
func singleLine(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
			r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069' {
			return ' '
		}
		return r
	}, text)
}

// branchHead returns the last commit of a branch, the default one without a
// name, and the ETag of the answer. The commit is empty when nothing changed
// since etag, and in a repository without any commit.
func branchHead(ctx context.Context, call catalog.Call, path, branch, etag string) (sha, tag string, err error) {
	query := url.Values{"per_page": {"1"}}
	if branch != "" {
		query.Set("sha", branch)
	}
	var commits []commit
	changed, tag, err := readList(ctx, call, path+"/commits?"+query.Encode(), etag, &commits)
	if status, ok := errors.AsType[catalog.StatusError](err); ok && status == http.StatusConflict {
		return "", "", nil
	}
	switch {
	case err != nil:
		return "", "", err
	case !changed:
		return "", tag, nil
	case len(commits) == 0 || commits[0].SHA == "":
		return "", "", unreadable(catalog.ErrUnreadable)
	}
	return commits[0].SHA, tag, nil
}

// pushed reads the next page of the commits that lead to the target of the
// cursor, the oldest first, and returns where to go on. After a forced push it
// leaves out the commits that only rewrite one that the push removed.
func pushed(ctx context.Context, call catalog.Call, path string, from commitCursor) ([]commit, commitCursor, error) {
	done := commitCursor{ETag: from.ETag, Last: from.Target}
	if from.Empty {
		// There is nothing to compare the first commits with.
		var commits []commit
		_, _, err := readList(ctx, call, fmt.Sprintf("%s/commits?sha=%s&per_page=%d", path, url.QueryEscape(from.Target), commitPageSize), "", &commits)
		slices.Reverse(commits)
		return commits, done, err
	}
	page := max(from.Page, 1)
	compared, err := compare(ctx, call, path, from.Last, from.Target, page)
	if err != nil {
		return nil, commitCursor{}, err
	}
	pages := (compared.Total + commitPageSize - 1) / commitPageSize
	if oldest := pages - maxCommitPages + 1; page < oldest {
		page = oldest
		if compared, err = compare(ctx, call, path, from.Last, from.Target, page); err != nil {
			return nil, commitCursor{}, err
		}
	}
	if len(compared.Commits) == 0 && page <= pages {
		return nil, commitCursor{}, unreadable(catalog.ErrUnreadable)
	}
	fresh := compared.Commits
	if compared.Status == "diverged" {
		removed, err := compare(ctx, call, path, from.Target, from.Last, 0)
		if err != nil {
			return nil, commitCursor{}, err
		}
		rewritten := map[signature]bool{}
		for _, c := range removed.Commits {
			rewritten[c.Commit.Author] = true
		}
		// Without an author nothing says that two commits are the same work.
		delete(rewritten, signature{})
		fresh = slices.DeleteFunc(fresh, func(c commit) bool { return rewritten[c.Commit.Author] })
	}
	if page < pages {
		from.Page = page + 1
		return fresh, from, nil
	}
	return fresh, done, nil
}

// comparison is the part of a comparison that is read.
type comparison struct {
	Status  string
	Total   int
	Commits []commit
}

// compare reads a page of the commits of head that base does not have. Page 0
// gives the most recent ones, 250 at most.
func compare(ctx context.Context, call catalog.Call, path, base, head string, page int) (comparison, error) {
	address := path + "/compare/" + url.PathEscape(base) + "..." + url.PathEscape(head)
	if page > 0 {
		address += fmt.Sprintf("?per_page=%d&page=%d", commitPageSize, page)
	}
	resp, err := send(ctx, call, http.MethodGet, address, nil, "")
	if err != nil {
		return comparison{}, err
	}
	defer resp.Body.Close()
	var c comparison
	if err := c.read(resp.Body); err != nil {
		return comparison{}, unreadable(err)
	}
	return c, nil
}

// read stops once it has the commits: the changes of up to 300 files follow,
// which can be larger than what the client accepts.
func (c *comparison) read(body io.Reader) error {
	decoder := json.NewDecoder(body)
	start, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("github: read a comparison: %w", err)
	}
	if start != json.Delim('{') {
		return catalog.ErrUnreadable
	}
	total := false
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("github: read a comparison: %w", err)
		}
		var into any = new(json.RawMessage)
		switch key {
		case "status":
			into = &c.Status
		case "total_commits":
			into, total = &c.Total, true
		case "commits":
			into = &c.Commits
		}
		if err := decoder.Decode(into); err != nil {
			return fmt.Errorf("github: read a comparison: %w", err)
		}
		if c.Status != "" && total && c.Commits != nil {
			return nil
		}
	}
	return catalog.ErrUnreadable
}
