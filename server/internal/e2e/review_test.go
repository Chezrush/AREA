package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// reviewed composes a constant text, has it reviewed, then sends it.
func reviewed(t *testing.T) *workflowv1.Graph {
	t.Helper()
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{
				Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(t, map[string]any{"repository": "octo/repo"}),
			},
			{
				Id: "draft", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "text", ComponentId: "compose",
				Params: params(t, map[string]any{"text": "Draft reply"}),
			},
			{Id: "check", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: &workflowv1.ReviewSettings{
				Value: "{{ node_draft.value }}", DelayMinutes: 60, OnTimeout: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
			}},
			{
				Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(t, map[string]any{"message": "{{ node_check.value }}"}),
			},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "draft", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "draft", To: "check", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "check", To: "announce", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
}

// The run waits in the database, not in a worker: it is still there, and still
// stopped at the review, once the worker has been replaced.
func TestASuspendedRunSurvivesARestart(t *testing.T) {
	s := newStack(t, reviewed(t), nil)
	suspended := func(id string) func() bool {
		return func() bool { return s.run(t, id).GetStatus() == enginev1.RunStatus_RUN_STATUS_SUSPENDED }
	}

	first := s.startRun(t, map[string]any{"title": "first", "issue_number": "7", "repository": "octo/repo"})
	waitFor(t, "the run to be suspended", suspended(first))
	s.worker.stop()
	s.worker.start()
	// The new worker does its work: a later run reaches its review.
	second := s.startRun(t, map[string]any{"title": "second", "issue_number": "8", "repository": "octo/repo"})
	waitFor(t, "a later run to be suspended", suspended(second))

	rec := s.call(t, http.MethodGet, "/v1/runs/"+first, nil)
	var run httpapi.Run
	if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil || rec.Code != http.StatusOK || run.Steps == nil {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if run.Status != httpapi.RunStatusSuspended || run.FinishedAt != nil {
		t.Errorf("run = %s, finished at %v, want suspended", run.Status, run.FinishedAt)
	}
	if got := statuses(s.run(t, first)); got != "trigger=succeeded draft=succeeded check=running" {
		t.Errorf("steps: %s", got)
	}
	if last := (*run.Steps)[len(*run.Steps)-1]; last.Inputs == nil || (*last.Inputs)["value"] != "Draft reply" {
		t.Errorf("review step = %+v, want the value to review", last)
	}
	// The user finds it by its deadline, with the value and the step that would receive it.
	rec = s.call(t, http.MethodGet, "/v1/reviews?status=pending", nil)
	var waiting httpapi.ReviewPage
	if err := json.Unmarshal(rec.Body.Bytes(), &waiting); err != nil || rec.Code != http.StatusOK || len(waiting.Items) != 2 {
		t.Fatalf("status %d: %s, want the reviews of both runs", rec.Code, rec.Body)
	}
	review := waiting.Items[0]
	if review.RunId.String() != first || review.Value != "Draft reply" || review.WorkflowName == nil ||
		review.Next == nil || review.Next.ServiceId == nil || *review.Next.ServiceId != "discord" {
		t.Errorf("first review = %s", rec.Body)
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 0 {
		t.Errorf("messages sent without an answer: %q", posts)
	}
}

// reachReview starts a run and waits for its review.
func (s *stack) reachReview(t *testing.T, title, issue string) (run, review string) {
	t.Helper()
	run = s.startRun(t, map[string]any{"title": title, "issue_number": issue, "repository": "octo/repo"})
	waitFor(t, "the run to be suspended", func() bool { return s.run(t, run).GetStatus() == enginev1.RunStatus_RUN_STATUS_SUSPENDED })
	var waiting httpapi.ReviewPage
	if err := json.Unmarshal(s.call(t, http.MethodGet, "/v1/reviews", nil).Body.Bytes(), &waiting); err != nil {
		t.Fatal(err)
	}
	for _, r := range waiting.Items {
		if r.RunId.String() == run {
			return run, r.Id.String()
		}
	}
	t.Fatal("the run has no review")
	return "", ""
}

// answer sends a decision as the web client does, with the cookie of the session.
func (s *stack) answer(t *testing.T, review, action, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/reviews/"+review+"/"+action, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Cookie", "__Host-area_session="+userSession)
	rec := httptest.NewRecorder()
	s.api.ServeHTTP(rec, req)
	return rec
}

// The answer comes after a restart: the next step receives the edited text, and a refused run sends nothing.
func TestAReviewIsAnsweredAfterARestart(t *testing.T) {
	s := newStack(t, reviewed(t), nil)
	approved, first := s.reachReview(t, "first", "7")
	rejected, second := s.reachReview(t, "second", "8")
	s.worker.stop()
	// Taken without a worker, which finds the next step when it starts.
	if rec := s.answer(t, first, "approve", `{"value":"Edited {{ trigger.title }}"}`); rec.Code != http.StatusOK {
		t.Fatalf("approve: status %d: %s", rec.Code, rec.Body)
	}
	if rec := s.answer(t, second, "reject", ""); rec.Code != http.StatusOK {
		t.Fatalf("reject: status %d: %s", rec.Code, rec.Body)
	}
	s.worker.start()
	waitFor(t, "the approved run to finish", func() bool { return s.run(t, approved).GetFinishedAt() != nil })

	if got := statuses(s.run(t, approved)); got != "trigger=succeeded draft=succeeded check=succeeded announce=succeeded" {
		t.Errorf("approved run: %s", got)
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 1 || !strings.Contains(posts[0], "Edited {{ trigger.title }}") {
		t.Errorf("messages = %q, want the edited one only", posts)
	}
	var run httpapi.Run
	if err := json.Unmarshal(s.call(t, http.MethodGet, "/v1/runs/"+rejected, nil).Body.Bytes(), &run); err != nil {
		t.Fatal(err)
	}
	if run.Status != httpapi.RunStatusRejected || run.ErrorCode != nil || run.SkippedSteps == nil || len(*run.SkippedSteps) != 1 ||
		(*run.SkippedSteps)[0] != (httpapi.SkippedStep{NodeId: "announce", Reason: httpapi.SkippedStepReasonNotApproved}) {
		t.Errorf("rejected run = %+v", run)
	}
	if rec := s.answer(t, second, "approve", "{}"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "review.already_decided") {
		t.Errorf("approve a rejected review: status %d: %s", rec.Code, rec.Body)
	}
}

// The deadline passes while the scheduler is stopped: it is applied when it starts again.
func TestAReviewWithoutAnAnswerExpiresAfterARestart(t *testing.T) {
	s := newStack(t, reviewed(t), nil)
	run, review := s.reachReview(t, "first", "7")
	s.worker.scheduler.stop()
	// The shortest delay is one minute: the deadline is brought forward instead of waiting for it.
	pool, err := pgxpool.New(t.Context(), s.worker.runtime.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(t.Context(), `UPDATE reviews SET expires_at = now()`); err != nil {
		t.Fatal(err)
	}
	if rec := s.answer(t, review, "approve", "{}"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "review.expired") {
		t.Errorf("approve after the deadline: status %d: %s", rec.Code, rec.Body)
	}
	if got := s.run(t, run).GetStatus(); got != enginev1.RunStatus_RUN_STATUS_SUSPENDED {
		t.Errorf("run = %s without a scheduler, want suspended", got)
	}
	s.worker.scheduler.start()
	waitFor(t, "the run to finish", func() bool { return s.run(t, run).GetFinishedAt() != nil })

	var body httpapi.Run
	if err := json.Unmarshal(s.call(t, http.MethodGet, "/v1/runs/"+run, nil).Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != httpapi.RunStatusExpired || body.ErrorCode != nil || body.SkippedSteps == nil || len(*body.SkippedSteps) != 1 {
		t.Errorf("run = %+v, want expired without an error", body)
	}
	var decided httpapi.ReviewPage
	if err := json.Unmarshal(s.call(t, http.MethodGet, "/v1/reviews?status=decided", nil).Body.Bytes(), &decided); err != nil {
		t.Fatal(err)
	}
	if len(decided.Items) != 1 || decided.Items[0].Status != "expired" || decided.Items[0].DecidedBy == nil || *decided.Items[0].DecidedBy != "timeout" {
		t.Errorf("decided reviews = %+v", decided.Items)
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 0 {
		t.Errorf("messages sent without an answer: %q", posts)
	}
}
