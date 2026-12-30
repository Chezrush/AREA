package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

const (
	releasePageSize = 10
	// smallReleasePageSize is for a repository whose releases hold many files: each
	// one is described in the list, up to megabytes a release.
	smallReleasePageSize = 2
	// maxReleasePages bounds one poll to the releases that GitHub lists first.
	maxReleasePages = 5
	// maxSeenReleases bounds the cursor, well above what a poll reads.
	maxSeenReleases = 200
	// excerptLength is the longest excerpt of the notes, in characters.
	excerptLength = 1000
)

// releaseCursor is where the watch of the releases of one repository stands.
type releaseCursor struct {
	// ETags are those of the pages: GitHub does not list the releases by date of
	// publication, so a new one can come up on any page.
	ETags []string `json:"etags"`
	// Small says that the pages are the small ones.
	Small bool `json:"small,omitempty"`
	// Since is the last publication before the watch: an older release that comes
	// up later, because another one was deleted, is not new.
	Since time.Time `json:"since"`
	Seen  []int64   `json:"seen"`
}

type release struct {
	ID          int64     `json:"id"`
	Tag         string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	URL         string    `json:"html_url"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
}

// NewRelease returns the releases published since the cursor, the oldest first,
// drafts excluded. Without a readable cursor it only notes the current ones.
func NewRelease(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	name, path, err := repository(call.Params)
	if err != nil {
		return catalog.Batch{}, err
	}
	var from releaseCursor
	baseline := json.Unmarshal(raw, &from) != nil || len(from.ETags) == 0
	if baseline {
		from = releaseCursor{}
	}
	changed, etags, err := changedReleases(ctx, call, path, from)
	if errors.Is(err, egress.ErrResponseTooLarge) && !from.Small {
		from.Small, from.ETags = true, nil
		changed, etags, err = changedReleases(ctx, call, path, from)
	}
	if err != nil {
		return catalog.Batch{}, err
	}
	next := releaseCursor{ETags: etags, Small: from.Small, Since: from.Since, Seen: from.Seen}
	var batch catalog.Batch
	for _, r := range changed {
		if slices.Contains(next.Seen, r.ID) {
			continue
		}
		next.Seen = append(next.Seen, r.ID)
		switch {
		case baseline:
			next.Since = r.PublishedAt
		case !r.PublishedAt.Before(from.Since):
			batch.Events = append(batch.Events, r.event(name))
		}
	}
	next.Seen = next.Seen[max(0, len(next.Seen)-maxSeenReleases):]
	batch.Cursor, err = json.Marshal(next)
	if err != nil {
		return catalog.Batch{}, fmt.Errorf("github: encode the cursor: %w", err)
	}
	return batch, nil
}

// changedReleases returns the published releases of the pages that changed since
// the cursor, by date of publication, and the ETags of every page.
func changedReleases(ctx context.Context, call catalog.Call, path string, from releaseCursor) ([]release, []string, error) {
	etags, size := from.ETags, releasePageSize
	if from.Small {
		size = smallReleasePageSize
	}
	var published []release
	var tags []string
	for page := 1; page <= maxReleasePages; page++ {
		etag := ""
		if page <= len(etags) {
			etag = etags[page-1]
		}
		var releases []release
		changed, tag, err := readList(ctx, call, fmt.Sprintf("%s/releases?per_page=%d&page=%d", path, size, page), etag, &releases)
		if err != nil {
			return nil, nil, err
		}
		tags = append(tags, tag)
		for _, r := range releases {
			if !r.Draft && !r.PublishedAt.IsZero() {
				published = append(published, r)
			}
		}
		// A page that did not change is followed by the same pages as before.
		if changed && len(releases) < size || !changed && page >= len(etags) {
			break
		}
	}
	slices.SortFunc(published, func(a, b release) int {
		return cmp.Or(a.PublishedAt.Compare(b.PublishedAt), cmp.Compare(a.ID, b.ID))
	})
	return published, tags, nil
}

func (r release) event(repository string) catalog.Event {
	return catalog.Event{
		ExternalID: strconv.FormatInt(r.ID, 10),
		OccurredAt: r.PublishedAt,
		Outputs: map[string]any{
			"repository":   repository,
			"tag":          r.Tag,
			"name":         cmp.Or(storable(r.Name), r.Tag),
			"body":         excerpt(storable(r.Body)),
			"prerelease":   r.Prerelease,
			"author":       r.Author.Login,
			"url":          r.URL,
			"published_at": r.PublishedAt.UTC().Format(time.RFC3339),
		},
	}
}

// excerpt returns the start of a text, up to excerptLength characters.
func excerpt(text string) string {
	characters := []rune(strings.TrimSpace(text))
	if len(characters) <= excerptLength {
		return string(characters)
	}
	return string(characters[:excerptLength-1]) + "…"
}
