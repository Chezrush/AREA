package github_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var pollTime = time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)

// branchPoller polls a branch of the fake repository, the default one without a
// name.
func branchPoller(t *testing.T, f *fake, branch string) func([]byte) catalog.Batch {
	t.Helper()
	call := catalog.Call{Client: f.client(t), AccessToken: "access", Now: pollTime, Params: map[string]any{"repository": "octo/repo"}}
	if branch != "" {
		call.Params["branch"] = branch
	}
	return func(cursor []byte) catalog.Batch {
		t.Helper()
		batch, err := github.NewCommit(context.Background(), call, cursor)
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.Cursor) == 0 {
			t.Fatal("the cursor is empty")
		}
		return batch
	}
}

func shas(batch catalog.Batch) string {
	var got []string
	for _, event := range batch.Events {
		got = append(got, fmt.Sprint(event.Outputs["sha"]))
	}
	return strings.Join(got, " ")
}

func TestNewCommit(t *testing.T) {
	f := &fake{}
	f.push("main", "a")
	f.push("topic/x+y", "b", "c")
	poll := branchPoller(t, f, "topic/x+y")
	first := poll(nil)
	if len(first.Events) != 0 || first.HasMore {
		t.Fatalf("the first poll replays the past: %s", shas(first))
	}
	unchanged := poll(first.Cursor)
	if len(unchanged.Events) != 0 || f.received()[1].ifNoneMatch == "" {
		t.Errorf("unchanged = %s, request %+v", shas(unchanged), f.received()[1])
	}

	f.push("main", "other branch")
	f.push("topic/x+y", "d= Fix\tthe login \r\n\nLong text", "e")
	// A poll without a change keeps the last commit seen.
	next := poll(unchanged.Cursor)
	if got := shas(next); got != "d e" {
		t.Fatalf("commits = %q, want the oldest first", got)
	}
	want := catalog.Event{
		ExternalID: "octo/repo@topic/x+y:d",
		OccurredAt: pollTime,
		Outputs: map[string]any{
			"repository": "octo/repo", "sha": "d", "author": "ada", "message": "Fix the login",
			"url": "https://github.com/octo/repo/commit/d", "committed_at": "2026-12-14T10:04:00Z",
		},
	}
	if diff := cmp.Diff(want, next.Events[0]); diff != "" {
		t.Errorf("event (-want +got):\n%s", diff)
	}
	if again := poll(next.Cursor); len(again.Events) != 0 {
		t.Errorf("a commit is returned twice: %s", shas(again))
	}
}

func TestNewCommitOfTheDefaultBranch(t *testing.T) {
	f := &fake{}
	f.push("main", "a")
	poll := branchPoller(t, f, "")
	cursor := poll(nil).Cursor
	f.force("main", gitCommit{sha: "b", parents: []string{"a"}, written: 9})
	batch := poll(cursor)
	if shas(batch) != "b" || batch.Events[0].Outputs["author"] != "Ada " {
		t.Errorf("events = %v", batch.Events)
	}
}

// The commits of a merged branch can be older than the last one seen.
func TestNewCommitFindsTheOldCommitsOfAMerge(t *testing.T) {
	f := &fake{}
	f.push("main", "a")
	f.force("topic", gitCommit{sha: "old", parents: []string{"a"}, written: 1, login: "ada"})
	f.push("main", "b")
	poll := branchPoller(t, f, "main")
	cursor := poll(nil).Cursor
	f.force("main", gitCommit{sha: "merge", parents: []string{"b", "old"}, written: 5, login: "ada"})
	if got := shas(poll(cursor)); got != "old merge" {
		t.Errorf("commits = %q", got)
	}
}

func TestNewCommitAfterAForcedPush(t *testing.T) {
	f := &fake{}
	f.push("main", "a", "b", "c")
	poll := branchPoller(t, f, "main")
	cursor := poll(nil).Cursor

	// b and c are rebased on x, which is new, and followed by y.
	f.force(
		"main",
		gitCommit{sha: "x", parents: []string{"a"}, written: 20, login: "ada"},
		gitCommit{sha: "b2", parents: []string{"x"}, written: 1, login: "ada"},
		gitCommit{sha: "c2", parents: []string{"b2"}, written: 2, login: "ada"},
		gitCommit{sha: "y", parents: []string{"c2"}, written: 21, login: "ada"},
	)
	batch := poll(cursor)
	if got := shas(batch); got != "x y" {
		t.Errorf("commits = %q, want the new ones only", got)
	}

	// The branch goes back: nothing is new.
	f.force("main", gitCommit{sha: "a"})
	batch = poll(batch.Cursor)
	if len(batch.Events) != 0 {
		t.Errorf("commits = %q after the branch went back", shas(batch))
	}
	f.push("main", "z")
	if got := shas(poll(batch.Cursor)); got != "z" {
		t.Errorf("commits = %q", got)
	}
}

func TestNewCommitInSeveralBatches(t *testing.T) {
	for _, pushed := range []int{49, 50, 51, 250, 330} {
		t.Run(fmt.Sprint(pushed), func(t *testing.T) {
			f := &fake{}
			f.push("main", "start")
			poll := branchPoller(t, f, "main")
			batch := poll(nil)
			var want, got []string
			for i := range pushed {
				sha := fmt.Sprintf("c%03d", i)
				f.push("main", sha)
				want = append(want, sha)
			}
			for polls := 0; polls == 0 || batch.HasMore; polls++ {
				if polls > 10 {
					t.Fatal("the polls never end")
				}
				batch = poll(batch.Cursor)
				got = append(got, strings.Fields(shas(batch))...)
				if polls == 0 {
					// It waits for the end of what is being reported.
					f.push("main", "late")
				}
			}
			if pushed == 330 {
				// The oldest are skipped, by whole pages.
				want = want[100:]
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("commits (-want +got):\n%s", diff)
			}
			if late := shas(poll(batch.Cursor)); late != "late" {
				t.Errorf("commits = %q after the last batch", late)
			}
		})
	}
}

func TestNewCommitOfAnEmptyRepository(t *testing.T) {
	f := &fake{}
	poll := branchPoller(t, f, "main")
	first := poll(poll(nil).Cursor)
	if len(first.Events) != 0 {
		t.Fatalf("commits = %q", shas(first))
	}
	f.push("main", "a", "b")
	batch := poll(first.Cursor)
	if got := shas(batch); got != "a b" {
		t.Errorf("commits = %q", got)
	}
	if again := poll(batch.Cursor); len(again.Events) != 0 {
		t.Errorf("commits = %q twice", shas(again))
	}
}

func TestNewCommitStartsAgainWhenItsLastCommitIsGone(t *testing.T) {
	f := &fake{}
	f.push("main", "a", "b")
	poll := branchPoller(t, f, "main")
	cursor := poll(nil).Cursor
	f.history = history{}
	f.push("main", "x", "y")
	batch := poll(cursor)
	if len(batch.Events) != 0 {
		t.Errorf("commits = %q", shas(batch))
	}
	f.push("main", "z")
	if got := shas(poll(batch.Cursor)); got != "z" {
		t.Errorf("commits = %q", got)
	}
}

func TestNewCommitRefusals(t *testing.T) {
	f := &fake{}
	f.push("main", "a")
	client := f.client(t)
	poll := func(branch string) error {
		_, err := github.NewCommit(context.Background(), catalog.Call{
			Client: client, Now: pollTime, Params: map[string]any{"repository": "octo/repo", "branch": branch},
		}, nil)
		return err
	}
	if err := poll("missing"); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("missing branch: error = %v", err)
	}
	sent := len(f.received())
	for _, branch := range []string{"", "a b", "a\nb", "a:b", "a~1", strings.Repeat("a", 256)} {
		if err := poll(branch); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", branch, err)
		}
	}
	if len(f.received()) != sent {
		t.Error("a request was sent for an invalid branch")
	}
}

func TestNewCommitDoesNotTrustAnIncompleteAnswer(t *testing.T) {
	const cursor = `{"last":"a","target":"b","page":1}`
	for name, test := range map[string]struct{ cursor, answer string }{
		"no head":           {"", `[]`},
		"head without sha":  {"", `[{}]`},
		"head is no list":   {"", `null`},
		"list":              {cursor, `[]`},
		"no commits":        {cursor, `{"status":"ahead","total_commits":2}`},
		"null commits":      {cursor, `{"status":"ahead","total_commits":2,"commits":null}`},
		"announced commits": {cursor, `{"status":"ahead","total_commits":2,"commits":[]}`},
		"no total":          {cursor, `{"status":"ahead","commits":[{"sha":"b"}]}`},
		"cut short":         {cursor, `{"status":"ahead","total_commits":2,"commits":[{"sha":"b"`},
		"no status":         {cursor, `{"total_commits":1,"commits":[{"sha":"b"}]}`},
	} {
		t.Run(name, func(t *testing.T) {
			client := (&fake{status: http.StatusOK, answer: test.answer}).client(t)
			batch, err := github.NewCommit(context.Background(), catalog.Call{
				Client: client, Now: pollTime, Params: map[string]any{"repository": "octo/repo"},
			}, []byte(test.cursor))
			if apperr.From(err).Code != apperr.ProviderUnavailable {
				t.Errorf("batch = %+v, error = %v", batch, err)
			}
		})
	}
	// The order of the fields is not a promise.
	client := (&fake{status: http.StatusOK, answer: `{"files":[{"patch":"@@"}],"commits":[{"sha":"b"}],"total_commits":1,"status":"ahead"}`}).client(t)
	batch, err := github.NewCommit(context.Background(), catalog.Call{
		Client: client, Now: pollTime, Params: map[string]any{"repository": "octo/repo"},
	}, []byte(cursor))
	if err != nil || shas(batch) != "b" {
		t.Errorf("batch = %+v, error = %v", batch, err)
	}
}
