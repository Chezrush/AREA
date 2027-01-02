package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

const reviewID = "0198c0de-0000-7000-8000-0000000000e1"

// aReview is decided, at the first node after the trigger.
func aReview(version string) *enginev1.Review {
	at := aRun(version).GetFinishedAt()
	return &enginev1.Review{
		Id: reviewID, RunId: runID, WorkflowId: workflowID, WorkflowVersionId: version, NodeId: "c",
		Status: enginev1.ReviewStatus_REVIEW_STATUS_REJECTED, Value: "Draft", EditedValue: "Edited", ValueTruncated: true,
		OnTimeout: enginev1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED, CreatedAt: at, ExpiresAt: at, DecidedAt: at,
	}
}

func TestReviewsNameTheirWorkflowAndWhatComesNext(t *testing.T) {
	waiting := aReview("current")
	waiting.Status, waiting.DecidedAt, waiting.ValueTruncated = enginev1.ReviewStatus_REVIEW_STATUS_PENDING, nil, false
	waiting.EditedValue = ""
	expired := aReview("current")
	expired.Status, expired.TimedOut = enginev1.ReviewStatus_REVIEW_STATUS_EXPIRED, true
	runs := &fakeRuns{reviews: []*enginev1.Review{waiting, aReview(deletedVersion), expired}, next: "after"}
	workflows := &fakeWorkflows{versions: map[string]int32{"current": 2}}
	res := runsCall(t, workflows, runs, "/v1/reviews?limit=3&cursor=before&status=decided")
	var page httpapi.ReviewPage
	if err := json.Unmarshal(res.body, &page); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d, %v: %s", res.status, err, res.body)
	}
	if len(page.Items) != 3 || page.NextCursor == nil || *page.NextCursor != "after" {
		t.Fatalf("page = %s", res.body)
	}
	first := page.Items[0]
	if first.Id.String() != reviewID || first.RunId.String() != runID || first.WorkflowId.String() != workflowID ||
		first.WorkflowName == nil || *first.WorkflowVersion != 2 || first.NodeId != "c" || first.Next == nil || first.Next.NodeId != "d" ||
		first.Status != "pending" || first.Value != "Draft" || first.ValueTruncated || first.OnTimeout != "expired" || first.DecidedAt != nil || first.EditedValue != nil || first.DecidedBy != nil {
		t.Errorf("review = %s", res.body)
	}
	if last := page.Items[1]; last.WorkflowName != nil || last.WorkflowVersion != nil || last.Next != nil ||
		last.Status != "rejected" || !last.ValueTruncated || last.DecidedAt == nil || last.EditedValue == nil || *last.EditedValue != "Edited" || last.DecidedBy == nil || *last.DecidedBy != "user" {
		t.Errorf("review of a deleted workflow = %+v", last)
	}
	if last := page.Items[2]; last.Status != "expired" || last.DecidedBy == nil || *last.DecidedBy != "timeout" {
		t.Errorf("review without an answer = %+v", last)
	}
	want := proto.Message(&enginev1.ListReviewsRequest{Limit: 3, Cursor: "before", Decided: true})
	if diff := cmp.Diff(want, runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
	if runs.user == "" || workflows.describer != runs.user {
		t.Errorf("user of the calls: engine %q, workflow %q", runs.user, workflows.describer)
	}
}

func TestTheReviewsThatWaitAreListedByDefault(t *testing.T) {
	for _, query := range []string{"", "?status=pending"} {
		runs := &fakeRuns{}
		res := runsCall(t, &fakeWorkflows{}, runs, "/v1/reviews"+query)
		if res.status != http.StatusOK || string(res.body) != `{"items":[]}`+"\n" {
			t.Errorf("%q: status %d: %s", query, res.status, res.body)
		}
		if diff := cmp.Diff(proto.Message(&enginev1.ListReviewsRequest{}), runs.request, protocmp.Transform()); diff != "" {
			t.Errorf("%q: %s", query, diff)
		}
	}
}

func TestAReviewIsReadByItsIdentifier(t *testing.T) {
	runs := &fakeRuns{reviews: []*enginev1.Review{aReview("current")}}
	res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, runs, "/v1/reviews/"+reviewID)
	var got httpapi.Review
	if err := json.Unmarshal(res.body, &got); err != nil || res.status != http.StatusOK || got.Id.String() != reviewID || *got.WorkflowVersion != 2 {
		t.Errorf("status %d, %v: %s", res.status, err, res.body)
	}
	if diff := cmp.Diff(proto.Message(&enginev1.GetReviewRequest{ReviewId: reviewID}), runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
}

func TestAnUnknownReviewStatusIsNotShown(t *testing.T) {
	broken := aReview("current")
	broken.Status = 99
	res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, &fakeRuns{reviews: []*enginev1.Review{broken}}, "/v1/reviews")
	if res.status != http.StatusInternalServerError {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}

func TestAReviewIsAnsweredOnTheWebOnly(t *testing.T) {
	// The longest text, each character escaped.
	longest := strings.Repeat("\\u00e9", 10000)
	const web, mobile = "__Host-area_session=live", "Bearer live"
	const approve, reject = enginev1.ReviewDecision_REVIEW_DECISION_APPROVE, enginev1.ReviewDecision_REVIEW_DECISION_REJECT
	edited := strings.Repeat("é", 10000)
	for name, tt := range map[string]struct {
		cookie, authorization, action, body string
		want                                *enginev1.DecideReviewRequest // nil when refused
	}{
		"approve":                {web, "", "approve", "{}", &enginev1.DecideReviewRequest{ReviewId: reviewID, Decision: approve}},
		"approve an edited text": {web, "", "approve", `{"value":"` + longest + `"}`, &enginev1.DecideReviewRequest{ReviewId: reviewID, Decision: approve, EditedValue: &edited}},
		"reject":                 {web, "", "reject", "", &enginev1.DecideReviewRequest{ReviewId: reviewID, Decision: reject}},
		"approve on mobile":      {"", mobile, "approve", "{}", nil},
		"reject on mobile":       {"", mobile, "reject", "", nil},
		"both sessions":          {web, mobile, "approve", "{}", nil},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/reviews/"+reviewID+"/"+tt.action, strings.NewReader(tt.body))
			for header, value := range map[string]string{"Cookie": tt.cookie, "Authorization": tt.authorization} {
				if value != "" {
					req.Header.Set(header, value)
				}
			}
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			runs := &fakeRuns{reviews: []*enginev1.Review{aReview("current")}}
			server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{live: map[string]bool{"live": true}}, time.Second, fakeConnector{}, time.Second,
				&fakeWorkflows{versions: map[string]int32{"current": 2}}, time.Second, runs, time.Second, oauthSettings, noLimits())
			res := serveRequest(t, loadContract(t), server, req)
			if tt.want == nil {
				assertProblem(t, res, http.StatusForbidden, "auth.forbidden")
				if runs.request != nil {
					t.Errorf("engine received %v", runs.request)
				}
				return
			}
			var got httpapi.Review
			if err := json.Unmarshal(res.body, &got); err != nil || res.status != http.StatusOK || got.Id.String() != reviewID || got.WorkflowName == nil {
				t.Errorf("status %d, %v: %s", res.status, err, res.body)
			}
			if diff := cmp.Diff(proto.Message(tt.want), runs.request, protocmp.Transform()); diff != "" {
				t.Error(diff)
			}
		})
	}
}
