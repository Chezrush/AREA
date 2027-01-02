package remote_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestTransient(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		retry bool
		after time.Duration
	}{
		{"unavailable", remotetest.Error(apperr.ProviderUnavailable), true, 0},
		{"server unavailable", status.Error(codes.Unavailable, "down"), true, 0},
		{"deadline", status.Error(codes.DeadlineExceeded, ""), true, 0},
		{"lease held", remotetest.Error(apperr.IdempotencyInProgress), true, 0},
		{"rate limited", remotetest.RateLimited(30 * time.Second), true, 30 * time.Second},
		{"exhausted without detail", status.Error(codes.ResourceExhausted, "message too large"), false, 0},
		{"needs reauth", remotetest.Error(apperr.ConnectionNeedsReauth), false, 0},
		{"rejected", remotetest.Error(apperr.ProviderRejected), false, 0},
		{"not found", remotetest.Error(apperr.ConnectionNotFound), false, 0},
		{"invalid", remotetest.Error(apperr.WorkflowInvalidParam), false, 0},
		{"internal", status.Error(codes.Internal, ""), false, 0},
		{"wrapped", fmt.Errorf("connector: poll: %w", remotetest.Error(apperr.ProviderUnavailable)), true, 0},
		{"local deadline", fmt.Errorf("x: %w", context.DeadlineExceeded), true, 0},
		{"plain error", errors.New("boom"), false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retry, after := remote.Transient(tt.err)
			if retry != tt.retry || after != tt.after {
				t.Fatalf("Transient() = %v, %v, want %v, %v", retry, after, tt.retry, tt.after)
			}
		})
	}
}

type connectorClient struct {
	connectorv1.ConnectorServiceClient
	pollReq    *connectorv1.PollRequest
	pollResp   *connectorv1.PollResponse
	execReq    *connectorv1.ExecuteRequest
	err        error
	hadTimeout bool
}

func (c *connectorClient) Poll(ctx context.Context, in *connectorv1.PollRequest, _ ...grpc.CallOption) (*connectorv1.PollResponse, error) {
	_, c.hadTimeout = ctx.Deadline()
	c.pollReq = in
	return c.pollResp, c.err
}

func (c *connectorClient) Execute(ctx context.Context, in *connectorv1.ExecuteRequest, _ ...grpc.CallOption) (*connectorv1.ExecuteResponse, error) {
	_, c.hadTimeout = ctx.Deadline()
	c.execReq = in
	out, _ := structpb.NewStruct(map[string]any{"id": "42"})
	return &connectorv1.ExecuteResponse{Outputs: out}, c.err
}

func TestGRPCConnectorPoll(t *testing.T) {
	at := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	outputs, _ := structpb.NewStruct(map[string]any{"title": "Bug"})
	client := &connectorClient{pollResp: &connectorv1.PollResponse{
		Events:     []*connectorv1.Event{{ExternalId: "7", OccurredAt: timestamppb.New(at), Outputs: outputs}},
		NextCursor: []byte("c2"),
		HasMore:    true,
	}}
	c := remote.NewGRPCConnector(client, time.Second)
	user := uuid.NewV7()

	got, err := c.Poll(context.Background(), remote.PollRequest{
		UserID: user, ProviderID: "github", TriggerID: "new_issue", Params: map[string]any{"repo": "a/b"}, Cursor: []byte("c1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	req := client.pollReq
	if req.GetUserId() != user.String() || req.GetConnectionId() != "" || req.GetProviderId() != "github" ||
		req.GetTriggerId() != "new_issue" || req.GetParams().AsMap()["repo"] != "a/b" || string(req.GetCursor()) != "c1" {
		t.Fatalf("request = %v", req)
	}
	if !client.hadTimeout {
		t.Fatal("Poll called without a deadline")
	}
	if len(got.Events) != 1 || got.Events[0].ExternalID != "7" || !got.Events[0].OccurredAt.Equal(at) ||
		got.Events[0].Outputs["title"] != "Bug" || string(got.NextCursor) != "c2" || !got.HasMore {
		t.Fatalf("result = %+v", got)
	}

	client.pollResp = &connectorv1.PollResponse{Events: []*connectorv1.Event{{OccurredAt: timestamppb.New(at)}}}
	if _, err := c.Poll(context.Background(), remote.PollRequest{}); err == nil {
		t.Fatal("Poll() accepted an event without external_id")
	}

	client.err = remotetest.Error(apperr.ProviderUnavailable)
	_, err = c.Poll(context.Background(), remote.PollRequest{})
	if retry, _ := remote.Transient(err); !retry {
		t.Fatalf("Poll() error %v lost its status", err)
	}
}

func TestGRPCConnectorExecute(t *testing.T) {
	client := &connectorClient{}
	c := remote.NewGRPCConnector(client, time.Second)
	conn := uuid.NewV7()

	out, err := c.Execute(context.Background(), remote.ExecuteRequest{
		UserID: uuid.NewV7(), ConnectionID: conn, ProviderID: "discord", ReactionID: "send_message",
		Params: map[string]any{"text": "hi"}, IdempotencyKey: "run:node",
	})
	if err != nil || out["id"] != "42" {
		t.Fatalf("Execute() = %v, %v", out, err)
	}
	req := client.execReq
	if req.GetConnectionId() != conn.String() || req.GetReactionId() != "send_message" ||
		req.GetIdempotencyKey() != "run:node" || req.GetParams().AsMap()["text"] != "hi" || !client.hadTimeout {
		t.Fatalf("request = %v", req)
	}
}

type workflowClient struct {
	workflowv1.WorkflowServiceClient
	req  *workflowv1.GetVersionRequest
	resp *workflowv1.GetVersionResponse
}

func (w *workflowClient) GetVersion(_ context.Context, in *workflowv1.GetVersionRequest, _ ...grpc.CallOption) (*workflowv1.GetVersionResponse, error) {
	w.req = in
	return w.resp, nil
}

func TestGRPCWorkflowsGetVersion(t *testing.T) {
	id, workflowID, user := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	params, _ := structpb.NewStruct(map[string]any{"text": "{{ trigger.title }}"})
	compareTo := "bug"
	pb := &workflowv1.WorkflowVersion{Id: id.String(), WorkflowId: workflowID.String(), Version: 3, Graph: &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue"},
			{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.label }}", Operator: workflowv1.Operator_OPERATOR_EQUALS, CompareTo: &compareTo,
			}},
			{Id: "2", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message", Params: params},
			{Id: "r", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: &workflowv1.ReviewSettings{
				Value: "{{ trigger.label }}", DelayMinutes: 90, OnTimeout: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
			}},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "c", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "c", To: "2", Branch: workflowv1.Branch_BRANCH_TRUE},
		},
	}}
	client := &workflowClient{resp: &workflowv1.GetVersionResponse{Version: pb}}
	w := remote.NewGRPCWorkflows(client, time.Second)

	got, err := w.GetVersion(context.Background(), user, id)
	if err != nil {
		t.Fatal(err)
	}
	if client.req.GetUserId() != user.String() || client.req.GetVersionId() != id.String() {
		t.Fatalf("request = %v", client.req)
	}
	want := remote.Version{
		ID: id, WorkflowID: workflowID, Number: 3,
		Nodes: []remote.Node{
			{ID: "trigger", Kind: remote.Trigger, ProviderID: "github", ComponentID: "new_issue", Params: map[string]any{}},
			{ID: "c", Kind: remote.Condition, Params: map[string]any{}, Test: &remote.Test{Value: "{{ trigger.label }}", Operator: remote.Equals, CompareTo: &compareTo}},
			{ID: "2", Kind: remote.Reaction, ProviderID: "discord", ComponentID: "send_message", Params: map[string]any{"text": "{{ trigger.title }}"}},
			{ID: "r", Kind: remote.Review, Params: map[string]any{}, Review: &remote.ReviewSettings{Value: "{{ trigger.label }}", Delay: 90 * time.Minute, OnTimeout: remote.Expired}},
		},
		Edges: []remote.Edge{{From: "trigger", To: "c", Branch: remote.Next}, {From: "c", To: "2", Branch: remote.True}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetVersion() =\n%+v\nwant\n%+v", got, want)
	}

	pb.Graph.Edges[1].Branch = workflowv1.Branch_BRANCH_UNSPECIFIED
	if _, err := w.GetVersion(context.Background(), user, id); err == nil {
		t.Fatal("GetVersion() accepted an unknown branch")
	}
	pb.Graph.Edges[1].Branch = workflowv1.Branch_BRANCH_TRUE
	operators := map[workflowv1.Operator]remote.Operator{
		workflowv1.Operator_OPERATOR_EQUALS:     remote.Equals,
		workflowv1.Operator_OPERATOR_CONTAINS:   remote.Contains,
		workflowv1.Operator_OPERATOR_GT:         remote.GreaterThan,
		workflowv1.Operator_OPERATOR_LT:         remote.LessThan,
		workflowv1.Operator_OPERATOR_EXISTS:     remote.Exists,
		workflowv1.Operator_OPERATOR_NOT_EQUALS: remote.NotEquals,
		workflowv1.Operator_OPERATOR_IS_EMPTY:   remote.IsEmpty,
	}
	if known := len(workflowv1.Operator_name) - 1; len(operators) != known {
		t.Errorf("%d operators are tested, the contract has %d", len(operators), known)
	}
	for operator, want := range operators {
		pb.Graph.Nodes[1].Condition.Operator = operator
		got, err := w.GetVersion(context.Background(), user, id)
		if err != nil {
			t.Errorf("GetVersion() refused %v: %v", operator, err)
			continue
		}
		if got.Nodes[1].Test.Operator != want {
			t.Errorf("%v is read as %v, want %v", operator, got.Nodes[1].Test.Operator, want)
		}
	}
	pb.Graph.Nodes[1].Condition.Operator = workflowv1.Operator_OPERATOR_UNSPECIFIED
	if _, err := w.GetVersion(context.Background(), user, id); err == nil {
		t.Fatal("GetVersion() accepted an unknown operator")
	}
	pb.Graph.Nodes[1].Condition.Operator = workflowv1.Operator_OPERATOR_EQUALS

	timeouts := map[workflowv1.ReviewTimeout]remote.Timeout{
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED:  remote.Expired,
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED: remote.Rejected,
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED: remote.Approved,
	}
	if known := len(workflowv1.ReviewTimeout_name) - 1; len(timeouts) != known {
		t.Errorf("%d timeouts are tested, the contract has %d", len(timeouts), known)
	}
	for timeout, want := range timeouts {
		pb.Graph.Nodes[3].Review.OnTimeout = timeout
		got, err := w.GetVersion(context.Background(), user, id)
		if err != nil || got.Nodes[3].Review.OnTimeout != want {
			t.Errorf("%v is read as %+v, %v, want %v", timeout, got.Nodes, err, want)
		}
	}
	pb.Graph.Nodes[3].Review = nil
	if _, err := w.GetVersion(context.Background(), user, id); err == nil {
		t.Fatal("GetVersion() accepted a review without its settings")
	}
}
