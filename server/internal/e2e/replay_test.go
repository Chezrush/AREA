package e2e

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
)

func (s *stack) finished(t *testing.T, id string) *enginev1.Run {
	t.Helper()
	waitFor(t, "run "+id+" to finish", func() bool { return s.run(t, id).GetFinishedAt() != nil })
	return s.run(t, id)
}

func (s *stack) replay(t *testing.T, id string) string {
	t.Helper()
	res, err := s.engine.ReplayRun(s.ctx, &enginev1.ReplayRunRequest{RunId: id})
	if err != nil {
		t.Fatalf("replay %s: %v", id, err)
	}
	return res.GetRunId()
}

// GitHub refuses every comment, so the run ends in the dead letter store. A
// replay before the cause is removed goes back there; the next one completes.
// The Discord message, sent before the failure, is never sent again.
func TestADeadLetterIsReplayedOnceTheCauseIsRemoved(t *testing.T) {
	s := newStack(t, bugTriage(t), map[string]string{
		"ENGINE_STEP_MAX_ATTEMPTS":    "2",
		"ENGINE_STEP_RETRY_DELAY":     "100ms",
		"ENGINE_STEP_RETRY_FACTOR":    "1",
		"ENGINE_STEP_RETRY_MAX_DELAY": "100ms",
	})
	s.fake.setCommentsDown(true)
	first := s.startRun(t, map[string]any{"title": "bug: replay me", "issue_number": "7", "repository": "octo/repo"})
	original := s.finished(t, first)
	if got := statuses(original); got != "trigger=succeeded condition=succeeded announce=succeeded answer=failed" {
		t.Fatalf("steps of the original: %s", got)
	}

	letters, err := s.engine.ListDeadLetters(s.ctx, &enginev1.ListDeadLettersRequest{})
	if err != nil || len(letters.GetDeadLetters()) != 1 {
		t.Fatalf("dead letters: %v, %v", letters, err)
	}
	letter, err := s.engine.GetDeadLetter(s.ctx, &enginev1.GetDeadLetterRequest{DeadLetterId: letters.GetDeadLetters()[0].GetId()})
	if err != nil {
		t.Fatal(err)
	}
	if d := letter.GetDeadLetter(); d.GetRunId() != first || d.GetNodeId() != "answer" || d.GetAttempts() != 2 ||
		d.GetErrorCode() != "provider.unavailable" || d.GetFailure().GetProviderStatus() != 503 {
		t.Errorf("dead letter: %v", d)
	}
	if kept := protojson.Format(letter); strings.Contains(kept, "github-token") || strings.Contains(kept, "webhook-token") {
		t.Errorf("the dead letter holds a token: %s", kept)
	}

	second := s.replay(t, first)
	if run := s.finished(t, second); run.GetStatus() != enginev1.RunStatus_RUN_STATUS_FAILED || run.GetReplayOf() != first {
		t.Fatalf("replay with the cause still there: %v", run)
	}
	s.fake.setCommentsDown(false)
	third := s.finished(t, s.replay(t, second))
	if got := statuses(third); got != "trigger=succeeded condition=succeeded announce=succeeded answer=succeeded" || third.GetReplayOf() != second {
		t.Errorf("steps of the replay of %s: %s", third.GetReplayOf(), got)
	}

	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 1 {
		t.Errorf("Discord messages: %q, want one", posts)
	}
	if comments := s.fake.received("POST /repos/octo/repo/issues/7/comments"); len(comments) != 1 {
		t.Errorf("GitHub comments: %q, want one", comments)
	}
	if after := s.run(t, first); after.GetStatus() != enginev1.RunStatus_RUN_STATUS_FAILED || statuses(after) != statuses(original) {
		t.Errorf("the original changed: %v", after)
	}
}
