package github

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

const (
	// pageSize keeps a page of issues with the longest bodies below the response
	// limit of the client, and a batch below the message limit of gRPC.
	pageSize = 10
	// maxPages bounds one poll: past pageSize*maxPages issues and pull requests
	// opened since the previous one, the oldest are skipped.
	maxPages = 10
)

// cursor is where the polling of one repository stands.
type cursor struct {
	// ETag of the first page, to ask only for what changed.
	ETag string `json:"etag,omitempty"`
	// Last is the highest number seen. GitHub numbers issues and pull requests
	// of a repository in one increasing sequence.
	Last int64 `json:"last"`
}

type issue struct {
	ID        int64     `json:"id"`
	Number    int64     `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	URL       string    `json:"html_url"`
	CreatedAt time.Time `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	// PullRequest is set when the item is a pull request: the list holds both.
	PullRequest *struct{} `json:"pull_request"`
}

// NewIssue returns the issues opened since the cursor, pull requests excluded.
// Without a readable cursor it only notes where the repository stands.
func NewIssue(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	name, path, err := repository(call.Params)
	if err != nil {
		return catalog.Batch{}, err
	}
	var previous cursor
	baseline := json.Unmarshal(raw, &previous) != nil
	if baseline {
		previous = cursor{}
	}
	found, err := listIssues(ctx, call, path, previous, baseline)
	if err != nil {
		return catalog.Batch{}, err
	}
	if found.unchanged {
		return catalog.Batch{Cursor: raw}, nil
	}
	fresh, next := found.fresh, found.next
	batch := catalog.Batch{}
	if len(fresh) > pageSize {
		fresh = fresh[:pageSize]
		// No ETag: the next poll has to read the rest, though nothing changed.
		next = cursor{Last: fresh[len(fresh)-1].Number}
		batch.HasMore = true
	}
	for _, item := range fresh {
		batch.Events = append(batch.Events, issueEvent(name, item))
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("github: encode the cursor: %w", err)
	}
	return batch, nil
}

// issueList is what one poll reads of the newest issues.
type issueList struct {
	// unchanged: GitHub answered that the first page is the one already read.
	unchanged bool
	next      cursor
	// fresh holds the issues opened since the cursor, oldest first.
	fresh []issue
}

// listIssues reads the pages of issues down to the last one already seen.
func listIssues(ctx context.Context, call catalog.Call, path string, previous cursor, baseline bool) (issueList, error) {
	found := issueList{next: cursor{Last: previous.Last}}
	for page := 1; page <= maxPages; page++ {
		etag := ""
		if page == 1 {
			etag = previous.ETag
		}
		read, err := readIssuePage(ctx, call, path, page, etag)
		if err != nil {
			return issueList{}, err
		}
		if read.unchanged {
			return issueList{unchanged: true}, nil
		}
		if page == 1 {
			found.next.ETag = read.etag
		}
		reached := len(read.items) < pageSize
		for _, item := range read.items {
			found.next.Last = max(found.next.Last, item.Number)
			if item.Number <= previous.Last {
				reached = true
			} else if item.PullRequest == nil && !baseline {
				found.fresh = append(found.fresh, item)
			}
		}
		if baseline || reached {
			break
		}
	}

	// Oldest first. An issue opened between two pages shifts one of them to the
	// next page, where it is read a second time.
	slices.SortFunc(found.fresh, func(a, b issue) int { return cmp.Compare(a.Number, b.Number) })
	found.fresh = slices.CompactFunc(found.fresh, func(a, b issue) bool { return a.Number == b.Number })
	return found, nil
}

type issuePage struct {
	unchanged bool
	etag      string
	items     []issue
}

func readIssuePage(ctx context.Context, call catalog.Call, path string, page int, etag string) (issuePage, error) {
	query := fmt.Sprintf("/issues?state=all&sort=created&direction=desc&per_page=%d&page=%d", pageSize, page)
	resp, err := send(ctx, call, http.MethodGet, path+query, nil, etag)
	if err != nil {
		return issuePage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return issuePage{unchanged: true}, nil
	}
	read := issuePage{etag: resp.Header.Get("ETag")}
	err = json.NewDecoder(resp.Body).Decode(&read.items)
	if errors.Is(err, egress.ErrResponseTooLarge) {
		// The same page would be too large again: retrying cannot succeed.
		return issuePage{}, apperr.Wrap(apperr.ProviderRejected, err, "The answer of GitHub is too large to be read.")
	}
	if err != nil {
		return issuePage{}, apperr.Wrap(apperr.ProviderUnavailable, err, "The answer of GitHub is unreadable.")
	}
	return read, nil
}

func issueEvent(repositoryName string, item issue) catalog.Event {
	return catalog.Event{
		ExternalID: strconv.FormatInt(item.ID, 10),
		OccurredAt: item.CreatedAt,
		Outputs: map[string]any{
			"repository":   repositoryName,
			"issue_number": strconv.FormatInt(item.Number, 10),
			"title":        storable(item.Title),
			"body":         storable(item.Body),
			"author":       item.User.Login,
			"url":          item.URL,
			"created_at":   item.CreatedAt.UTC().Format(time.RFC3339),
		},
	}
}

// storable drops U+0000, which the database cannot keep.
func storable(text string) string { return strings.ReplaceAll(text, "\x00", "") }

// CommentIssue comments on an issue. It takes no idempotency key: GitHub has
// none for comments.
func CommentIssue(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	_, path, err := repository(call.Params)
	if err != nil {
		return nil, err
	}
	number, _ := call.Params["issue_number"].(string)
	if !numberPattern.MatchString(number) {
		return nil, apperr.New(apperr.WorkflowInvalidParam, "An issue number is a positive integer.")
	}
	text, _ := call.Params["body"].(string)
	payload, err := json.Marshal(map[string]string{"body": text})
	if err != nil {
		return nil, fmt.Errorf("github: encode the comment: %w", err)
	}
	resp, err := send(ctx, call, http.MethodPost, path+"/issues/"+number+"/comments", bytes.NewReader(payload), "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var created struct {
		ID  int64  `json:"id"`
		URL string `json:"html_url"`
	}
	// The comment exists once GitHub accepts it: an unreadable answer must not
	// fail the step, which could then comment again.
	_ = json.NewDecoder(resp.Body).Decode(&created)
	// A key that GitHub did not give is left out: a later reference to it then
	// fails as missing, instead of being replaced by a made-up value.
	outputs := map[string]any{}
	if created.ID != 0 {
		outputs["comment_id"] = strconv.FormatInt(created.ID, 10)
	}
	if created.URL != "" {
		outputs["url"] = created.URL
	}
	return outputs, nil
}
