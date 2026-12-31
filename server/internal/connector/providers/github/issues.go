package github

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const (
	// pageSize keeps a page of items with the longest bodies below the response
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

// item is an issue or a pull request.
type item struct {
	ID        int64     `json:"id"`
	Number    int64     `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	URL       string    `json:"html_url"`
	CreatedAt time.Time `json:"created_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	// PullRequest is set for a pull request in the list of issues, which holds
	// both.
	PullRequest *struct{} `json:"pull_request"`
	// Base and Head are the branches of a pull request, in the list of pull
	// requests only.
	Base branchRef `json:"base"`
	Head branchRef `json:"head"`
}

type branchRef struct {
	Ref string `json:"ref"`
}

// NewIssue returns the issues opened since the cursor, pull requests excluded.
// Without a readable cursor it only notes where the repository stands.
func NewIssue(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	name, path, err := repository(call.Params)
	if err != nil {
		return catalog.Batch{}, err
	}
	fresh, batch, err := opened(ctx, call, path+"/issues", raw)
	if err != nil {
		return catalog.Batch{}, err
	}
	for _, issue := range fresh {
		outputs := issue.outputs(name)
		outputs["issue_number"] = strconv.FormatInt(issue.Number, 10)
		batch.Events = append(batch.Events, issue.event(outputs))
	}
	return batch, nil
}

// outputs returns the keys that an issue and a pull request share.
func (i item) outputs(repository string) map[string]any {
	return map[string]any{
		"repository": repository,
		"title":      storable(i.Title),
		"body":       storable(i.Body),
		"author":     i.User.Login,
		"url":        i.URL,
		"created_at": i.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (i item) event(outputs map[string]any) catalog.Event {
	return catalog.Event{ExternalID: strconv.FormatInt(i.ID, 10), OccurredAt: i.CreatedAt, Outputs: outputs}
}

// opened reads the items of a list, issues or pull requests, opened since the
// cursor, the oldest first. It returns them with a batch that only lacks its
// events.
func opened(ctx context.Context, call catalog.Call, list string, raw []byte) ([]item, catalog.Batch, error) {
	var previous cursor
	baseline := json.Unmarshal(raw, &previous) != nil
	if baseline {
		previous = cursor{}
	}
	found, err := listItems(ctx, call, list, previous, baseline)
	if err != nil {
		return nil, catalog.Batch{}, err
	}
	if found.unchanged {
		return nil, catalog.Batch{Cursor: raw}, nil
	}
	fresh, next := found.fresh, found.next
	batch := catalog.Batch{}
	if len(fresh) > pageSize {
		fresh = fresh[:pageSize]
		// No ETag: the next poll has to read the rest, though nothing changed.
		next = cursor{Last: fresh[len(fresh)-1].Number}
		batch.HasMore = true
	}
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return nil, catalog.Batch{}, fmt.Errorf("github: encode the cursor: %w", err)
	}
	return fresh, batch, nil
}

// itemList is what one poll reads of the newest items.
type itemList struct {
	// unchanged: GitHub answered that the first page is the one already read.
	unchanged bool
	next      cursor
	// fresh holds the items opened since the cursor, oldest first.
	fresh []item
}

// listItems reads the pages of a list down to the last item already seen.
func listItems(ctx context.Context, call catalog.Call, list string, previous cursor, baseline bool) (itemList, error) {
	found := itemList{next: cursor{Last: previous.Last}}
	for page := 1; page <= maxPages; page++ {
		etag := ""
		if page == 1 {
			etag = previous.ETag
		}
		query := fmt.Sprintf("?state=all&sort=created&direction=desc&per_page=%d&page=%d", pageSize, page)
		var items []item
		changed, tag, err := readList(ctx, call, list+query, etag, &items)
		if err != nil {
			return itemList{}, err
		}
		if !changed {
			return itemList{unchanged: true}, nil
		}
		if page == 1 {
			found.next.ETag = tag
		}
		reached := len(items) < pageSize
		for _, item := range items {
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

	// Oldest first. An item opened between two pages shifts one of them to the
	// next page, where it is read a second time.
	slices.SortFunc(found.fresh, func(a, b item) int { return cmp.Compare(a.Number, b.Number) })
	found.fresh = slices.CompactFunc(found.fresh, func(a, b item) bool { return a.Number == b.Number })
	return found, nil
}

// storable drops U+0000, which the database cannot keep.
func storable(text string) string { return strings.ReplaceAll(text, "\x00", "") }
