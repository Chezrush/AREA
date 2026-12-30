package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// listAnswer is a first page with w alone and every field of the list.
func listAnswer(w *workflowv1.Workflow) *workflowv1.ListResponse {
	w.Summary = &workflowv1.WorkflowSummary{
		ProviderIds: []string{"github", "discord"}, Attention: workflowv1.Attention_ATTENTION_NEEDS_REAUTH,
		LastRun: &enginev1.LatestRun{
			WorkflowId: w.GetId(), RunId: workflowID, Status: enginev1.RunStatus_RUN_STATUS_RUNNING,
			CreatedAt: timestamppb.New(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)),
		},
		RunningStep: &workflowv1.RunningStep{Index: 2, Total: 3, NodeId: "2"},
	}
	return &workflowv1.ListResponse{
		Workflows: []*workflowv1.Workflow{w}, NextCursor: "next",
		Counts: &workflowv1.ListCounts{All: 3, On: 2, Paused: 1, Attention: new(int32(1))},
	}
}

// listCall lists the workflows over a catalogue with the services Weather and GitHub.
func listCall(t *testing.T, workflows *fakeWorkflows, query string, catalogErr error) response {
	t.Helper()
	connector := fakeConnector{err: catalogErr, catalog: &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{
		{Id: "weather", Name: &connectorv1.LocalizedText{En: "Weather", Fr: "Météo"}},
		{Id: "github", Name: &connectorv1.LocalizedText{En: "GitHub", Fr: "GitHub"}},
	}}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/workflows"+query, nil)
	req.Header.Set("Authorization", "Bearer live")
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, connector, time.Second, workflows, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

func TestListWorkflows(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := listCall(t, workflows, "?limit=2&cursor=c", nil)
	var page struct {
		Items []struct {
			Summary json.RawMessage `json:"summary"`
		} `json:"items"`
		NextCursor string          `json:"nextCursor"`
		Counts     json.RawMessage `json:"counts"`
	}
	if err := json.Unmarshal(res.body, &page); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if len(page.Items) != 1 || page.NextCursor != "next" {
		t.Fatalf("page = %s", res.body)
	}
	const summary = `{"serviceIds":["github","discord"],"attention":"needs_reauth","runningStep":{"index":2,"total":3,"nodeId":"2"},
		"lastRun":{"id":"` + workflowID + `","status":"running","createdAt":"2026-12-14T09:00:00Z"}}`
	if !sameJSON(t, page.Items[0].Summary, summary) || !sameJSON(t, page.Counts, `{"all":3,"on":2,"paused":1,"attention":1}`) {
		t.Errorf("page = %s", res.body)
	}
	wantRequest(t, workflows, &workflowv1.ListRequest{Limit: 2, Cursor: "c"})
}

func TestListWorkflowsFilters(t *testing.T) {
	const attention, on, paused = workflowv1.ListState_LIST_STATE_ATTENTION, workflowv1.ListState_LIST_STATE_ON, workflowv1.ListState_LIST_STATE_PAUSED
	for _, tc := range []struct {
		query url.Values
		want  *workflowv1.ListRequest
	}{
		{url.Values{"q": {""}}, &workflowv1.ListRequest{}},
		{url.Values{"q": {"MÉT"}, "state": {"attention"}}, &workflowv1.ListRequest{Query: "MÉT", QueryProviderIds: []string{"weather"}, State: attention}},
		{url.Values{"q": {"METEO"}}, &workflowv1.ListRequest{Query: "METEO", QueryProviderIds: []string{"weather"}}},
		{url.Values{"q": {"the"}}, &workflowv1.ListRequest{Query: "the", QueryProviderIds: []string{"weather"}}},
		{url.Values{"q": {"t"}}, &workflowv1.ListRequest{Query: "t", QueryProviderIds: []string{"weather", "github"}}},
		{url.Values{"q": {"release"}, "serviceId": {"github"}}, &workflowv1.ListRequest{Query: "release", ProviderId: "github"}},
		{url.Values{"state": {"on"}}, &workflowv1.ListRequest{State: on}},
		{url.Values{"state": {"paused"}, "serviceId": {"a_b"}}, &workflowv1.ListRequest{State: paused, ProviderId: "a_b"}},
	} {
		workflows := &fakeWorkflows{}
		if res := listCall(t, workflows, "?"+tc.query.Encode(), nil); res.status != http.StatusOK {
			t.Errorf("%v: status %d: %s", tc.query, res.status, res.body)
		}
		wantRequest(t, workflows, tc.want)
	}
	for _, query := range []string{"?state=broken", "?serviceId=Git%20Hub", "?q=%ff", "?q=" + strings.Repeat("a", 101)} {
		workflows := &fakeWorkflows{}
		assertProblem(t, listCall(t, workflows, query, nil), http.StatusBadRequest, "request.invalid")
		if workflows.request != nil {
			t.Errorf("%s reached workflow", query)
		}
	}
}

// Only a search by text needs the catalogue.
func TestListWorkflowsWithoutTheCatalogue(t *testing.T) {
	down := status.Error(codes.Unavailable, "down")
	assertProblem(t, listCall(t, &fakeWorkflows{}, "?q=a", down), http.StatusServiceUnavailable, "server.unavailable")
	if res := listCall(t, &fakeWorkflows{}, "?state=on", down); res.status != http.StatusOK {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}

func TestASummaryLeavesOutWhatIsUnknown(t *testing.T) {
	workflows := &fakeWorkflows{listed: &workflowv1.ListResponse{
		Workflows: []*workflowv1.Workflow{(&fakeWorkflows{}).workflow()}, Counts: &workflowv1.ListCounts{},
	}}
	res := listCall(t, workflows, "", nil)
	var page httpapi.WorkflowPage
	if err := json.Unmarshal(res.body, &page); err != nil || res.status != http.StatusOK || len(page.Items) != 1 {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if diff := cmp.Diff(&httpapi.WorkflowSummary{ServiceIds: []httpapi.CatalogId{}}, page.Items[0].Summary); diff != "" {
		t.Errorf("summary (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(&httpapi.WorkflowCounts{}, page.Counts); diff != "" || page.NextCursor != nil {
		t.Errorf("counts (-want +got):\n%s", diff)
	}
}
