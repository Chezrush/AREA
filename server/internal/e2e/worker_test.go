package e2e

import (
	"slices"
	"strings"
	"testing"
	"time"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
)

// The worker stops while a step waits for its next attempt and while new issues
// are opened. Nothing moves until it starts again; then every run completes and
// every reaction happens once.
func TestAStoppedWorkerLosesNoWork(t *testing.T) {
	s := newStack(t, bugTriage(t), map[string]string{
		"ENGINE_STEP_MAX_ATTEMPTS":    "10",
		"ENGINE_STEP_RETRY_DELAY":     "1s",
		"ENGINE_STEP_RETRY_FACTOR":    "1",
		"ENGINE_STEP_RETRY_MAX_DELAY": "1s",
	})

	s.fake.setDiscordDown(true)
	s.fake.open("bug: login fails")
	waitFor(t, "a run waiting for its next attempt", func() bool {
		runs := s.runs(t)
		return len(runs) == 1 && runs[0].GetStatus() == enginev1.RunStatus_RUN_STATUS_RETRYING
	})

	s.worker.stop()
	s.fake.setDiscordDown(false)
	s.fake.open("bug: logout fails")
	s.fake.open("bug: the page is blank")
	// Long enough for the next attempt to be due and for two polls to be queued.
	time.Sleep(3 * time.Second)
	if runs := s.runs(t); len(runs) != 1 || runs[0].GetStatus() != enginev1.RunStatus_RUN_STATUS_RETRYING {
		t.Fatalf("runs while the worker is stopped: %v, want the one retrying", runs)
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 0 {
		t.Fatalf("Discord messages while the worker is stopped: %q", posts)
	}

	s.worker.start()
	runs := s.finishedRuns(t, 3)
	for title, run := range runs {
		if got := statuses(run); got != "trigger=succeeded condition=succeeded announce=succeeded answer=succeeded" {
			t.Errorf("steps of %q: %s", title, got)
		}
	}
	if attempt := announce(runs["bug: login fails"]).GetAttempt(); attempt < 2 {
		t.Errorf("attempts of the message refused before the stop: %d, want at least 2", attempt)
	}

	// One message and one comment per issue: nothing lost, nothing doubled.
	var posted, commented []string
	for _, p := range s.fake.received("POST /api/webhooks/") {
		posted = append(posted, strings.Fields(p)[4])
	}
	for _, c := range s.fake.received("POST /repos/octo/repo/issues/") {
		commented = append(commented, strings.Split(c, "/")[5])
	}
	slices.Sort(posted)
	slices.Sort(commented)
	if want := []string{"#2:", "#3:", "#4:"}; !slices.Equal(posted, want) {
		t.Errorf("Discord messages for issues %q, want %q", posted, want)
	}
	if want := []string{"2", "3", "4"}; !slices.Equal(commented, want) {
		t.Errorf("GitHub comments on issues %q, want %q", commented, want)
	}
}

func announce(r *enginev1.Run) *enginev1.Step {
	for _, s := range r.GetSteps() {
		if s.GetNodeId() == "announce" {
			return s
		}
	}
	return nil
}
