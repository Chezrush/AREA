package httpapi

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
	"uuid"

	"golang.org/x/text/unicode/norm"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

var (
	listStates = map[ListWorkflowsParamsState]workflowv1.ListState{
		ListWorkflowsParamsStateOn:        workflowv1.ListState_LIST_STATE_ON,
		ListWorkflowsParamsStatePaused:    workflowv1.ListState_LIST_STATE_PAUSED,
		ListWorkflowsParamsStateAttention: workflowv1.ListState_LIST_STATE_ATTENTION,
	}
	attentions = map[WorkflowSummaryAttention]workflowv1.Attention{
		WorkflowSummaryAttentionNone:           workflowv1.Attention_ATTENTION_NONE,
		WorkflowSummaryAttentionFailed:         workflowv1.Attention_ATTENTION_FAILED,
		WorkflowSummaryAttentionNeedsReauth:    workflowv1.Attention_ATTENTION_NEEDS_REAUTH,
		WorkflowSummaryAttentionServiceMissing: workflowv1.Attention_ATTENTION_SERVICE_MISSING,
	}
)

// ListWorkflows implements GET /v1/workflows.
func (s *Server) ListWorkflows(ctx context.Context, request ListWorkflowsRequestObject) (ListWorkflowsResponseObject, error) {
	ask, err := s.listRequest(ctx, request.Params)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.List(ctx, ask)
	if err != nil {
		return nil, err
	}
	page := WorkflowPage{Items: []Workflow{}}
	for _, w := range res.GetWorkflows() {
		item, err := workflowBodyOf(w)
		if err != nil {
			return nil, err
		}
		if item.Summary, err = workflowSummaryBody(w.GetSummary()); err != nil {
			return nil, fmt.Errorf("workflow %s: %w", w.GetId(), err)
		}
		page.Items = append(page.Items, item)
	}
	if next := res.GetNextCursor(); next != "" {
		page.NextCursor = &next
	}
	if counts := res.GetCounts(); counts != nil {
		page.Counts = &WorkflowCounts{All: int(counts.GetAll()), On: int(counts.GetOn()), Paused: int(counts.GetPaused())}
		if counts.Attention != nil {
			page.Counts.Attention = new(int(counts.GetAttention()))
		}
	}
	id := requestid.FromContext(ctx)
	return ListWorkflows200JSONResponse{Body: page, Headers: ListWorkflows200ResponseHeaders{XRequestID: &id}}, nil
}

func (s *Server) listRequest(ctx context.Context, params ListWorkflowsParams) (*workflowv1.ListRequest, error) {
	ask := &workflowv1.ListRequest{}
	if params.Limit != nil {
		ask.Limit = int32(*params.Limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if params.Cursor != nil {
		ask.Cursor = *params.Cursor
	}
	if params.State != nil {
		ask.State = listStates[*params.State]
	}
	if params.ServiceId != nil {
		ask.ProviderId = *params.ServiceId
	}
	if params.Q != nil {
		ask.Query = *params.Q
	}
	if !utf8.ValidString(ask.GetCursor()) || !utf8.ValidString(ask.GetQuery()) {
		return nil, apperr.New(apperr.RequestInvalid, "A query parameter is not UTF-8.")
	}
	if ask.GetQuery() == "" {
		return ask, nil
	}
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	catalog, err := s.connector.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, err
	}
	ask.QueryProviderIds = providersNamed(catalog, ask.GetQuery())
	return ask, nil
}

// providersNamed lists the providers whose name contains text in a language,
// whatever the case and the accents.
func providersNamed(catalog *connectorv1.GetCatalogResponse, text string) []string {
	text = plain(text)
	var ids []string
	for _, p := range catalog.GetProviders() {
		if strings.Contains(plain(p.GetName().GetEn()), text) || strings.Contains(plain(p.GetName().GetFr()), text) {
			ids = append(ids, p.GetId())
		}
	}
	return ids
}

// plain is text without its case and its accents. workflow compares the names and
// the descriptions by the same rule, in SQL (store/queries/list.sql).
func plain(text string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r >= '\u0300' && r <= '\u036f' {
			return -1
		}
		return r
	}, norm.NFD.String(text)))
}

func workflowSummaryBody(summary *workflowv1.WorkflowSummary) (*WorkflowSummary, error) {
	body := &WorkflowSummary{ServiceIds: append([]CatalogId{}, summary.GetProviderIds()...)}
	if given := summary.GetAttention(); given != workflowv1.Attention_ATTENTION_UNSPECIFIED {
		attention, ok := keyOf(attentions, given)
		if !ok {
			return nil, fmt.Errorf("unknown attention %v", given)
		}
		body.Attention = &attention
	}
	if run := summary.GetLastRun(); run != nil {
		last, err := lastRunBody(run)
		if err != nil {
			return nil, err
		}
		body.LastRun = last
	}
	if step := summary.GetRunningStep(); step != nil {
		body.RunningStep = &WorkflowRunningStep{Index: int(step.GetIndex()), Total: int(step.GetTotal()), NodeId: step.GetNodeId()}
	}
	return body, nil
}

func lastRunBody(run *enginev1.LatestRun) (*WorkflowLastRun, error) {
	id, err := uuid.Parse(run.GetRunId())
	if err != nil {
		return nil, fmt.Errorf("run id %q: %w", run.GetRunId(), err)
	}
	status, ok := runStatuses[run.GetStatus()]
	if !ok {
		return nil, fmt.Errorf("run %s of unknown status %v", run.GetRunId(), run.GetStatus())
	}
	return &WorkflowLastRun{Id: [16]byte(id), Status: WorkflowLastRunStatus(status), CreatedAt: run.GetCreatedAt().AsTime()}, nil
}
