package github_test

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// release adds a release at a place of the list, which GitHub does not order by
// date of publication. Minute 0 leaves it a draft.
func (f *fake) release(place, id, minute int, changes map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := map[string]any{
		"id": id, "tag_name": fmt.Sprintf("v%d", id), "name": nil, "body": nil, "draft": minute == 0, "prerelease": false,
		"html_url": fmt.Sprintf("https://github.com/octo/repo/releases/tag/v%d", id), "author": map[string]any{"login": "ada"},
	}
	maps.Copy(r, changes)
	f.releases = slices.Insert(f.releases, place, r)
	f.publish(id, minute)
}

// publish dates a release, for a caller that holds the lock.
func (f *fake) publish(id, minute int) {
	for _, r := range f.releases {
		if r["id"] == id {
			r["draft"], r["published_at"] = minute == 0, nil
			if minute > 0 {
				r["published_at"] = time.Date(2026, 12, 14, 10, minute, 0, 0, time.UTC).Format(time.RFC3339)
			}
		}
	}
}

func releasePoller(t *testing.T, f *fake) func([]byte) catalog.Batch {
	t.Helper()
	call := catalog.Call{Client: f.client(t), AccessToken: "access", Params: map[string]any{"repository": "octo/repo"}}
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := github.NewRelease(context.Background(), call, cursor)
		if err != nil {
			t.Fatal(err)
		}
		return batch
	}
}

func tags(batch catalog.Batch) string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, fmt.Sprint(event.Outputs["tag"]))
	}
	return strings.Join(got, " ")
}

func TestNewRelease(t *testing.T) {
	f := &fake{}
	f.release(0, 1, 1, nil)
	poll := releasePoller(t, f)
	first := poll(nil)
	if len(first.Events) != 0 {
		t.Fatalf("the first poll replays the past: %s", tags(first))
	}
	unchanged := poll(first.Cursor)
	if len(unchanged.Events) != 0 || f.received()[1].ifNoneMatch == "" || !bytes.Equal(unchanged.Cursor, first.Cursor) {
		t.Errorf("unchanged = %s, cursor %s", tags(unchanged), unchanged.Cursor)
	}

	f.release(0, 2, 2, map[string]any{"name": "Two", "body": " " + strings.Repeat("é", 1001), "prerelease": true})
	f.release(0, 3, 0, nil)
	next := poll(unchanged.Cursor)
	want := []catalog.Event{{
		ExternalID: "2",
		OccurredAt: time.Date(2026, 12, 14, 10, 2, 0, 0, time.UTC),
		Outputs: map[string]any{
			"repository": "octo/repo", "tag": "v2", "name": "Two", "body": strings.Repeat("é", 999) + "…", "prerelease": true,
			"author": "ada", "url": "https://github.com/octo/repo/releases/tag/v2", "published_at": "2026-12-14T10:02:00Z",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("a release is returned twice: %s", tags(again))
	}
}

// The draft is older than the last release seen, and lower in the list.
func TestNewReleaseFindsADraftOnceItIsPublished(t *testing.T) {
	f := &fake{}
	f.release(0, 5, 0, nil)
	for id := 10; id < 35; id++ {
		f.release(0, id, id-9, nil)
	}
	poll := releasePoller(t, f)
	cursor := poll(nil).Cursor
	f.publish(5, 40)
	batch := poll(cursor)
	if got := tags(batch); got != "v5" {
		t.Errorf("releases = %q", got)
	}
	if batch.Events[0].Outputs["name"] != "v5" {
		t.Errorf("name = %v, want the tag", batch.Events[0].Outputs["name"])
	}
}

func TestNewReleaseOfTheSameSecond(t *testing.T) {
	f := &fake{}
	f.release(0, 1, 1, nil)
	poll := releasePoller(t, f)
	cursor := poll(nil).Cursor
	f.release(0, 3, 1, nil)
	f.release(0, 2, 1, nil)
	if got := tags(poll(cursor)); got != "v2 v3" {
		t.Errorf("releases = %q", got)
	}
}

func TestNewReleaseIgnoresAnOldOneThatComesUp(t *testing.T) {
	f := &fake{}
	for id := 1; id <= 52; id++ {
		f.release(0, id, id, nil)
	}
	poll := releasePoller(t, f)
	cursor := poll(nil).Cursor
	// Releases 1 and 2 were beyond the pages read: a deletion brings one up.
	f.releases = f.releases[1:]
	batch := poll(cursor)
	if len(batch.Events) != 0 {
		t.Errorf("releases = %q", tags(batch))
	}
	f.release(0, 53, 53, nil)
	if got := tags(poll(batch.Cursor)); got != "v53" {
		t.Errorf("releases = %q", got)
	}
}

func TestNewReleaseOfARepositoryWithoutAny(t *testing.T) {
	f := &fake{}
	poll := releasePoller(t, f)
	cursor := poll(nil).Cursor
	f.release(0, 1, 1, nil)
	if got := tags(poll(cursor)); got != "v1" {
		t.Errorf("releases = %q", got)
	}
}

// heavy refuses the pages of ten releases, as the client does above its limit.
type heavy struct{ next http.RoundTripper }

func (h heavy) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Query().Get("per_page") == "10" {
		return oversized{}.RoundTrip(req)
	}
	return h.next.RoundTrip(req)
}

// The list describes every file of a release.
func TestNewReleaseOfARepositoryWithManyFiles(t *testing.T) {
	f := &fake{}
	for id := 1; id <= 12; id++ {
		f.release(0, id, id, nil)
	}
	client := f.client(t)
	call := catalog.Call{Client: client, Params: map[string]any{"repository": "octo/repo"}}
	light, err := github.NewRelease(context.Background(), call, nil)
	if err != nil {
		t.Fatal(err)
	}
	client.Transport = heavy{client.Transport}
	first, err := github.NewRelease(context.Background(), call, nil)
	if err != nil || len(first.Events) != 0 {
		t.Fatalf("first poll = %s, %v", tags(first), err)
	}
	f.release(0, 13, 13, nil)
	// A watch that began with the usual pages goes on too.
	for name, cursor := range map[string][]byte{"small": first.Cursor, "usual": light.Cursor} {
		batch, err := github.NewRelease(context.Background(), call, cursor)
		if err != nil || tags(batch) != "v13" {
			t.Errorf("%s pages: releases = %q, %v", name, tags(batch), err)
			continue
		}
		before := len(f.received())
		again, err := github.NewRelease(context.Background(), call, batch.Cursor)
		if err != nil || len(again.Events) != 0 {
			t.Errorf("%s pages: again %q, %v", name, tags(again), err)
		}
		if got := f.received()[before]; got.ifNoneMatch == "" {
			t.Errorf("%s pages: the size is not kept: %+v", name, got)
		}
	}
}

// One page that fails must not hide what the others hold.
func TestNewReleaseKeepsNothingOfAPollThatFails(t *testing.T) {
	f := &fake{}
	for id := 1; id <= 12; id++ {
		f.release(0, id, id, nil)
	}
	client := f.client(t)
	call := catalog.Call{Client: client, Params: map[string]any{"repository": "octo/repo"}}
	f.afterPage = func() { f.status = 502 }
	if batch, err := github.NewRelease(context.Background(), call, nil); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("batch = %+v, error = %v", batch, err)
	}
}
