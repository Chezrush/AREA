package remote

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
)

// GRPCConnector calls ConnectorService. Errors keep their gRPC status, for
// Transient.
type GRPCConnector struct {
	client  connectorv1.ConnectorServiceClient
	timeout time.Duration
}

// NewGRPCConnector bounds each call by timeout.
func NewGRPCConnector(client connectorv1.ConnectorServiceClient, timeout time.Duration) *GRPCConnector {
	return &GRPCConnector{client: client, timeout: timeout}
}

// Poll asks connector for new occurrences.
func (c *GRPCConnector) Poll(ctx context.Context, req PollRequest) (PollResult, error) {
	params, err := structpb.NewStruct(req.Params)
	if err != nil {
		return PollResult{}, fmt.Errorf("connector: poll params: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.Poll(ctx, &connectorv1.PollRequest{
		UserId:       req.UserID.String(),
		ConnectionId: optionalID(req.ConnectionID),
		ProviderId:   req.ProviderID,
		TriggerId:    req.TriggerID,
		Params:       params,
		Cursor:       req.Cursor,
	})
	if err != nil {
		return PollResult{}, fmt.Errorf("connector: poll: %w", err)
	}

	result := PollResult{NextCursor: resp.GetNextCursor(), HasMore: resp.GetHasMore()}
	for _, e := range resp.GetEvents() {
		if e.GetExternalId() == "" || e.GetOccurredAt() == nil {
			return PollResult{}, errors.New("connector: poll: event without external_id or occurred_at")
		}
		result.Events = append(result.Events, ingest.Event{
			ExternalID: e.GetExternalId(),
			OccurredAt: e.GetOccurredAt().AsTime(),
			Outputs:    e.GetOutputs().AsMap(),
		})
	}
	return result, nil
}

// Execute runs one reaction through connector.
func (c *GRPCConnector) Execute(ctx context.Context, req ExecuteRequest) (map[string]any, error) {
	params, err := structpb.NewStruct(req.Params)
	if err != nil {
		return nil, fmt.Errorf("connector: execute params: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	resp, err := c.client.Execute(ctx, &connectorv1.ExecuteRequest{
		UserId:         req.UserID.String(),
		ConnectionId:   optionalID(req.ConnectionID),
		ProviderId:     req.ProviderID,
		ReactionId:     req.ReactionID,
		Params:         params,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, fmt.Errorf("connector: execute: %w", err)
	}
	return resp.GetOutputs().AsMap(), nil
}

// GRPCWorkflows calls WorkflowService.
type GRPCWorkflows struct {
	client  workflowv1.WorkflowServiceClient
	timeout time.Duration
}

// NewGRPCWorkflows bounds each call by timeout.
func NewGRPCWorkflows(client workflowv1.WorkflowServiceClient, timeout time.Duration) *GRPCWorkflows {
	return &GRPCWorkflows{client: client, timeout: timeout}
}

// GetVersion reads one immutable version of a user's workflow.
func (w *GRPCWorkflows) GetVersion(ctx context.Context, userID, versionID uuid.UUID) (Version, error) {
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	resp, err := w.client.GetVersion(ctx, &workflowv1.GetVersionRequest{UserId: userID.String(), VersionId: versionID.String()})
	if err != nil {
		return Version{}, fmt.Errorf("workflow: get version: %w", err)
	}
	v, err := version(resp.GetVersion())
	if err != nil {
		return Version{}, fmt.Errorf("workflow: get version %s: %w", versionID, err)
	}
	return v, nil
}

var (
	nodeKinds = map[workflowv1.NodeKind]NodeKind{
		workflowv1.NodeKind_NODE_KIND_TRIGGER:   Trigger,
		workflowv1.NodeKind_NODE_KIND_REACTION:  Reaction,
		workflowv1.NodeKind_NODE_KIND_CONDITION: Condition,
		workflowv1.NodeKind_NODE_KIND_REVIEW:    Review,
	}
	operators = map[workflowv1.Operator]Operator{
		workflowv1.Operator_OPERATOR_EQUALS:     Equals,
		workflowv1.Operator_OPERATOR_CONTAINS:   Contains,
		workflowv1.Operator_OPERATOR_GT:         GreaterThan,
		workflowv1.Operator_OPERATOR_LT:         LessThan,
		workflowv1.Operator_OPERATOR_EXISTS:     Exists,
		workflowv1.Operator_OPERATOR_NOT_EQUALS: NotEquals,
		workflowv1.Operator_OPERATOR_IS_EMPTY:   IsEmpty,
	}
	timeouts = map[workflowv1.ReviewTimeout]Timeout{
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED:  Expired,
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED: Rejected,
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED: Approved,
	}
	branches = map[workflowv1.Branch]Branch{
		workflowv1.Branch_BRANCH_NEXT:  Next,
		workflowv1.Branch_BRANCH_TRUE:  True,
		workflowv1.Branch_BRANCH_FALSE: False,
	}
)

// version refuses a value it does not know rather than guess its meaning.
func version(pb *workflowv1.WorkflowVersion) (Version, error) {
	id, err := uuid.Parse(pb.GetId())
	if err != nil {
		return Version{}, fmt.Errorf("version id: %w", err)
	}
	workflowID, err := uuid.Parse(pb.GetWorkflowId())
	if err != nil {
		return Version{}, fmt.Errorf("workflow id: %w", err)
	}
	v := Version{ID: id, WorkflowID: workflowID, Number: int(pb.GetVersion())}

	for _, n := range pb.GetGraph().GetNodes() {
		kind, ok := nodeKinds[n.GetKind()]
		if !ok {
			return Version{}, fmt.Errorf("node %q: unknown kind %v", n.GetId(), n.GetKind())
		}
		node := Node{ID: n.GetId(), Kind: kind, ProviderID: n.GetProviderId(), ComponentID: n.GetComponentId(), Params: n.GetParams().AsMap()}
		if kind == Condition {
			op, ok := operators[n.GetCondition().GetOperator()]
			if !ok {
				return Version{}, fmt.Errorf("node %q: unknown operator %v", n.GetId(), n.GetCondition().GetOperator())
			}
			node.Test = &Test{Value: n.GetCondition().GetValue(), Operator: op, CompareTo: n.GetCondition().CompareTo}
		}
		if kind == Review {
			onTimeout, ok := timeouts[n.GetReview().GetOnTimeout()]
			if !ok {
				return Version{}, fmt.Errorf("node %q: unknown timeout %v", n.GetId(), n.GetReview().GetOnTimeout())
			}
			node.Review = &ReviewSettings{
				Value: n.GetReview().GetValue(), Delay: time.Duration(n.GetReview().GetDelayMinutes()) * time.Minute, OnTimeout: onTimeout,
			}
		}
		v.Nodes = append(v.Nodes, node)
	}
	for _, e := range pb.GetGraph().GetEdges() {
		branch, ok := branches[e.GetBranch()]
		if !ok {
			return Version{}, fmt.Errorf("edge %s -> %s: unknown branch %v", e.GetFrom(), e.GetTo(), e.GetBranch())
		}
		v.Edges = append(v.Edges, Edge{From: e.GetFrom(), To: e.GetTo(), Branch: branch})
	}
	return v, nil
}

func optionalID(id uuid.UUID) string {
	if id == (uuid.UUID{}) {
		return ""
	}
	return id.String()
}
