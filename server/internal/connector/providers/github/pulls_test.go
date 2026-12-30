package github_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func pulls(t *testing.T, client *http.Client, cursor []byte) catalog.Batch {
	t.Helper()
	batch, err := github.NewPullRequest(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Params: map[string]any{"repository": "octo/repo"},
	}, cursor)
	if err != nil {
		t.Fatal(err)
	}
	return batch
}

func TestNewPullRequest(t *testing.T) {
	f := &fake{}
	f.open(true, "old pull request")
	client := f.client(t)
	first := pulls(t, client, nil)
	if len(first.Events) != 0 || first.HasMore {
		t.Fatalf("the first poll replays the past: %v", first.Events)
	}

	f.open(false, "an issue")
	f.open(true, "Fix the login")
	next := pulls(t, client, first.Cursor)
	want := []catalog.Event{{
		ExternalID: "1003",
		OccurredAt: time.Date(2026, 12, 14, 10, 0, 3, 0, time.UTC),
		Outputs: map[string]any{
			"repository": "octo/repo", "pull_request_number": "3", "title": "Fix the login", "body": "", "author": "ada",
			"base": "main", "head": "topic/3", "url": "https://github.com/octo/repo/issues/3", "created_at": "2026-12-14T10:00:03Z",
		},
	}}
	if diff := cmp.Diff(want, next.Events); diff != "" {
		t.Errorf("events (-want +got):\n%s", diff)
	}
	if again := pulls(t, client, next.Cursor); len(again.Events) != 0 {
		t.Errorf("the pull request is returned twice: %v", again.Events)
	}
}

func TestNewPullRequestInSeveralBatches(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	batch := pulls(t, client, nil)
	var want, got []string
	for i := 1; i <= 25; i++ {
		f.open(true, "pull request")
		want = append(want, fmt.Sprint(i))
	}
	for polls := 0; polls == 0 || batch.HasMore; polls++ {
		batch = pulls(t, client, batch.Cursor)
		for _, event := range batch.Events {
			got = append(got, fmt.Sprint(event.Outputs["pull_request_number"]))
		}
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("pull requests (-want +got):\n%s", diff)
	}
}

// A baseline taken from such an answer would report every old item later.
func TestAnAnswerThatIsNoListStartsNoTracking(t *testing.T) {
	for _, answer := range []string{"null", "{}", "", "<html>"} {
		client := (&fake{status: http.StatusOK, answer: answer}).client(t)
		call := catalog.Call{Client: client, Params: map[string]any{"repository": "octo/repo"}}
		for name, poll := range map[string]catalog.Poll{"issues": github.NewIssue, "pull requests": github.NewPullRequest, "releases": github.NewRelease} {
			if _, err := poll(context.Background(), call, nil); apperr.From(err).Code != apperr.ProviderUnavailable {
				t.Errorf("%s from %q: error = %v", name, answer, err)
			}
		}
	}
}
