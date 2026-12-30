package e2e

import (
	"strings"
	"testing"
)

// A new issue whose title contains "bug" is announced on Discord and answered
// on GitHub; another one ends the run on the empty branch. Nothing reaches a
// real third party: every provider call goes to the fake server.
func TestMVPWorkflow(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	// Issue 1 was there before the workflow: it starts no run.
	s.fake.open("bug: the app crashes on start")
	s.fake.open("Add a dark mode")

	runs := s.finishedRuns(t, 2)
	if got := statuses(runs["bug: the app crashes on start"]); got != "trigger=succeeded condition=succeeded announce=succeeded answer=succeeded" {
		t.Errorf("steps of the bug run: %s", got)
	}
	if got := statuses(runs["Add a dark mode"]); got != "trigger=succeeded condition=succeeded announce=skipped answer=skipped" {
		t.Errorf("steps of the other run: %s", got)
	}

	// Both reactions reached the fake providers once, with the data of issue 2.
	posts := s.fake.received("POST /api/webhooks/")
	if len(posts) != 1 || !strings.Contains(posts[0], "New bug #2: bug: the app crashes on start") {
		t.Errorf("Discord messages: %q, want one about issue 2", posts)
	}
	comments := s.fake.received("POST /repos/octo/repo/issues/")
	if len(comments) != 1 || !strings.HasPrefix(comments[0], "POST /repos/octo/repo/issues/2/comments ") ||
		!strings.Contains(comments[0], "Thanks, we are on it.") {
		t.Errorf("GitHub comments: %q, want one on issue 2", comments)
	}
}
