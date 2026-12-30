package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// The list gives what a row shows from the real engine and connector.
func TestTheListSummarisesTheLastRun(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	s.fake.open("bug: login fails")
	s.finishedRuns(t, 1)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/workflows?state=on&serviceId=discord", nil)
	req.Header.Set("Authorization", "Bearer session")
	rec := httptest.NewRecorder()
	s.api.ServeHTTP(rec, req)
	var page httpapi.WorkflowPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || rec.Code != http.StatusOK || len(page.Items) != 1 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	summary := page.Items[0].Summary
	if summary == nil || summary.LastRun == nil || summary.LastRun.Status != httpapi.WorkflowLastRunStatusSucceeded ||
		summary.Attention == nil || *summary.Attention != httpapi.WorkflowSummaryAttentionNone ||
		!slices.Equal(summary.ServiceIds, []string{"github", "discord"}) {
		t.Errorf("page = %s", rec.Body)
	}
	if c := page.Counts; c == nil || c.All != 1 || c.On != 1 || c.Paused != 0 || c.Attention == nil || *c.Attention != 0 {
		t.Errorf("counts = %+v", page.Counts)
	}
}
