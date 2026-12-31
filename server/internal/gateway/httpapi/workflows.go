package httpapi

import (
	"context"
	"fmt"
	"unicode/utf8"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Workflows is what the gateway asks the workflow service.
type Workflows interface {
	Create(ctx context.Context, in *workflowv1.CreateRequest, opts ...grpc.CallOption) (*workflowv1.CreateResponse, error)
	Duplicate(ctx context.Context, in *workflowv1.DuplicateRequest, opts ...grpc.CallOption) (*workflowv1.DuplicateResponse, error)
	Update(ctx context.Context, in *workflowv1.UpdateRequest, opts ...grpc.CallOption) (*workflowv1.UpdateResponse, error)
	Get(ctx context.Context, in *workflowv1.GetRequest, opts ...grpc.CallOption) (*workflowv1.GetResponse, error)
	List(ctx context.Context, in *workflowv1.ListRequest, opts ...grpc.CallOption) (*workflowv1.ListResponse, error)
	Patch(ctx context.Context, in *workflowv1.PatchRequest, opts ...grpc.CallOption) (*workflowv1.PatchResponse, error)
	ListDependents(ctx context.Context, in *workflowv1.ListDependentsRequest, opts ...grpc.CallOption) (*workflowv1.ListDependentsResponse, error)
	PauseDependents(ctx context.Context, in *workflowv1.PauseDependentsRequest, opts ...grpc.CallOption) (*workflowv1.PauseDependentsResponse, error)
	Delete(ctx context.Context, in *workflowv1.DeleteRequest, opts ...grpc.CallOption) (*workflowv1.DeleteResponse, error)
	ListVersions(ctx context.Context, in *workflowv1.ListVersionsRequest, opts ...grpc.CallOption) (*workflowv1.ListVersionsResponse, error)
	GetVersionByNumber(ctx context.Context, in *workflowv1.GetVersionByNumberRequest, opts ...grpc.CallOption) (*workflowv1.GetVersionByNumberResponse, error)
	RestoreVersion(ctx context.Context, in *workflowv1.RestoreVersionRequest, opts ...grpc.CallOption) (*workflowv1.RestoreVersionResponse, error)
	DescribeVersions(ctx context.Context, in *workflowv1.DescribeVersionsRequest, opts ...grpc.CallOption) (*workflowv1.DescribeVersionsResponse, error)
	PrepareRun(ctx context.Context, in *workflowv1.PrepareRunRequest, opts ...grpc.CallOption) (*workflowv1.PrepareRunResponse, error)
	FindByName(ctx context.Context, in *workflowv1.FindByNameRequest, opts ...grpc.CallOption) (*workflowv1.FindByNameResponse, error)
}

// maxGraphBytes keeps a request below gRPC's default message limit of 4 MiB: a
// body of 1 MiB can grow past it once encoded.
const maxGraphBytes = 3 << 20

var (
	nodeKinds = map[NodeKind]workflowv1.NodeKind{
		NodeKindTrigger:   workflowv1.NodeKind_NODE_KIND_TRIGGER,
		NodeKindReaction:  workflowv1.NodeKind_NODE_KIND_REACTION,
		NodeKindCondition: workflowv1.NodeKind_NODE_KIND_CONDITION,
		NodeKindReview:    workflowv1.NodeKind_NODE_KIND_REVIEW,
	}
	reviewTimeouts = map[ReviewSettingsOnTimeout]workflowv1.ReviewTimeout{
		ReviewSettingsOnTimeoutExpired:  workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
		ReviewSettingsOnTimeoutRejected: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED,
		ReviewSettingsOnTimeoutApproved: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED,
	}
	operators = map[ConditionOperator]workflowv1.Operator{
		ConditionOperatorEquals:    workflowv1.Operator_OPERATOR_EQUALS,
		ConditionOperatorNotEquals: workflowv1.Operator_OPERATOR_NOT_EQUALS,
		ConditionOperatorContains:  workflowv1.Operator_OPERATOR_CONTAINS,
		ConditionOperatorGt:        workflowv1.Operator_OPERATOR_GT,
		ConditionOperatorLt:        workflowv1.Operator_OPERATOR_LT,
		ConditionOperatorExists:    workflowv1.Operator_OPERATOR_EXISTS,
		ConditionOperatorIsEmpty:   workflowv1.Operator_OPERATOR_IS_EMPTY,
	}
	branches = map[EdgeBranch]workflowv1.Branch{
		EdgeBranchNext:  workflowv1.Branch_BRANCH_NEXT,
		EdgeBranchTrue:  workflowv1.Branch_BRANCH_TRUE,
		EdgeBranchFalse: workflowv1.Branch_BRANCH_FALSE,
	}
	blockerReasons = map[WorkflowBlockerReason]workflowv1.BlockerReason{
		WorkflowBlockerReasonMissing:     workflowv1.BlockerReason_BLOCKER_REASON_MISSING,
		WorkflowBlockerReasonNeedsReauth: workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH,
	}
)

// CreateWorkflow implements POST /v1/workflows.
func (s *Server) CreateWorkflow(ctx context.Context, request CreateWorkflowRequestObject) (CreateWorkflowResponseObject, error) {
	graph, err := graphProto(request.Body.Graph)
	if err != nil {
		return nil, err
	}
	ask := &workflowv1.CreateRequest{Name: request.Body.Name, Graph: graph, Enabled: request.Body.Enabled}
	if description := request.Body.Description; description != nil {
		ask.Description = *description
	}
	if ask.IdempotencyKey, err = idempotencyKey(request.Params.IdempotencyKey); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.Create(ctx, ask)
	if err != nil {
		return nil, graphRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	// Relative to /v1/workflows, so it holds behind any prefix.
	headers := CreateWorkflow201ResponseHeaders{XRequestID: &id, Location: "workflows/" + res.GetWorkflow().GetId()}
	return CreateWorkflow201JSONResponse{Body: body, Headers: headers}, nil
}

// idempotencyKey reads the header, empty when absent: it may hold any byte, a
// protobuf string only UTF-8.
func idempotencyKey(header *string) (string, error) {
	if header == nil {
		return "", nil
	}
	if !utf8.ValidString(*header) {
		return "", apperr.New(apperr.RequestInvalid, "The Idempotency-Key header is not UTF-8.")
	}
	return *header, nil
}

// DuplicateWorkflow implements POST /v1/workflows/{workflowId}/duplicate.
func (s *Server) DuplicateWorkflow(ctx context.Context, request DuplicateWorkflowRequestObject) (DuplicateWorkflowResponseObject, error) {
	key, err := idempotencyKey(request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.Duplicate(ctx, &workflowv1.DuplicateRequest{WorkflowId: uuid.UUID(request.WorkflowId).String(), IdempotencyKey: key})
	if err != nil {
		return nil, graphRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	// Relative to this route, so it holds behind any prefix.
	headers := DuplicateWorkflow201ResponseHeaders{XRequestID: &id, Location: "../" + res.GetWorkflow().GetId()}
	return DuplicateWorkflow201JSONResponse{Body: body, Headers: headers}, nil
}

// GetWorkflow implements GET /v1/workflows/{workflowId}.
func (s *Server) GetWorkflow(ctx context.Context, request GetWorkflowRequestObject) (GetWorkflowResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.Get(ctx, &workflowv1.GetRequest{WorkflowId: uuid.UUID(request.WorkflowId).String()})
	if err != nil {
		return nil, err
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return GetWorkflow200JSONResponse{Body: body, Headers: GetWorkflow200ResponseHeaders{XRequestID: &id}}, nil
}

// UpdateWorkflow implements PUT /v1/workflows/{workflowId}.
func (s *Server) UpdateWorkflow(ctx context.Context, request UpdateWorkflowRequestObject) (UpdateWorkflowResponseObject, error) {
	graph, err := graphProto(request.Body.Graph)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.Update(ctx, &workflowv1.UpdateRequest{
		WorkflowId: uuid.UUID(request.WorkflowId).String(), Name: request.Body.Name, Graph: graph,
		Description: request.Body.Description, Enabled: request.Body.Enabled,
	})
	if err != nil {
		return nil, graphRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return UpdateWorkflow200JSONResponse{Body: body, Headers: UpdateWorkflow200ResponseHeaders{XRequestID: &id}}, nil
}

// SetWorkflowEnabled implements PATCH /v1/workflows/{workflowId}.
func (s *Server) SetWorkflowEnabled(ctx context.Context, request SetWorkflowEnabledRequestObject) (SetWorkflowEnabledResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.Patch(ctx, &workflowv1.PatchRequest{
		WorkflowId: uuid.UUID(request.WorkflowId).String(),
		Name:       request.Body.Name, Description: request.Body.Description, Enabled: request.Body.Enabled,
	})
	if err != nil {
		return nil, graphRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return SetWorkflowEnabled200JSONResponse{Body: body, Headers: SetWorkflowEnabled200ResponseHeaders{XRequestID: &id}}, nil
}

// DeleteWorkflow implements DELETE /v1/workflows/{workflowId}.
func (s *Server) DeleteWorkflow(ctx context.Context, request DeleteWorkflowRequestObject) (DeleteWorkflowResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	if _, err := s.workflows.Delete(ctx, &workflowv1.DeleteRequest{WorkflowId: uuid.UUID(request.WorkflowId).String()}); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return DeleteWorkflow204Response{Headers: DeleteWorkflow204ResponseHeaders{XRequestID: &id}}, nil
}

// graphRefusal names the node of each field of a refused graph. Any other error
// is returned as it is.
func graphRefusal(err error) error {
	for _, detail := range status.Convert(err).Details() {
		refused, ok := detail.(*workflowv1.GraphViolations)
		if !ok {
			continue
		}
		fields := make([]apperr.Field, 0, len(refused.GetViolations()))
		for _, v := range refused.GetViolations() {
			fields = append(fields, apperr.Field{Pointer: v.GetField(), Code: apperr.Code(v.GetCode()), Message: v.GetMessage(), NodeID: v.GetNodeId()})
		}
		e := apperr.From(err)
		return &apperr.Error{Code: e.Code, Message: e.Message, Fields: fields}
	}
	return err
}

// graphProto translates a graph that the contract has accepted.
func graphProto(body Graph) (*workflowv1.Graph, error) {
	graph := &workflowv1.Graph{}
	for _, n := range body.Nodes {
		node := &workflowv1.Node{Id: n.Id, Kind: nodeKinds[n.Kind]}
		if n.ServiceId != nil {
			node.ProviderId = *n.ServiceId
		}
		if n.ComponentId != nil {
			node.ComponentId = *n.ComponentId
		}
		if n.Params != nil {
			params, err := structpb.NewStruct(*n.Params)
			if err != nil {
				return nil, apperr.Wrap(apperr.RequestInvalid, err, "The parameters of a node cannot be read.")
			}
			node.Params = params
		}
		if c := n.Condition; c != nil {
			// compareTo keeps its presence: an empty string is a value.
			node.Condition = &workflowv1.Condition{Value: c.Value, Operator: operators[c.Operator], CompareTo: c.CompareTo}
		}
		if r := n.Review; r != nil {
			onTimeout := ReviewSettingsOnTimeoutExpired
			if r.OnTimeout != nil {
				onTimeout = *r.OnTimeout
			}
			//nolint:gosec // the contract bounds the delay
			node.Review = &workflowv1.ReviewSettings{Value: r.Value, DelayMinutes: int32(r.DelayMinutes), OnTimeout: reviewTimeouts[onTimeout]}
		}
		graph.Nodes = append(graph.Nodes, node)
	}
	for _, e := range body.Edges {
		graph.Edges = append(graph.Edges, &workflowv1.Edge{From: e.From, To: e.To, Branch: branches[e.Branch]})
	}
	if proto.Size(graph) > maxGraphBytes {
		return nil, apperr.New(apperr.RequestInvalid, "The graph is too large.")
	}
	return graph, nil
}

func workflowBodyOf(w *workflowv1.Workflow) (Workflow, error) {
	id, err := uuid.Parse(w.GetId())
	if err != nil {
		return Workflow{}, fmt.Errorf("workflow sent the workflow id %q: %w", w.GetId(), err)
	}
	graph, err := graphBody(w.GetGraph())
	if err != nil {
		return Workflow{}, fmt.Errorf("workflow %s: %w", w.GetId(), err)
	}
	body := Workflow{
		Id: [16]byte(id), Name: w.GetName(), Enabled: w.GetEnabled(), Version: int(w.GetVersion()), Graph: graph,
		CreatedAt: w.GetCreatedAt().AsTime(), UpdatedAt: w.GetUpdatedAt().AsTime(),
	}
	if description := w.GetDescription(); description != "" {
		body.Description = &description
	}
	if known := w.GetBlockers(); known != nil {
		blockers := []WorkflowBlocker{}
		for _, b := range known.GetItems() {
			reason, ok := keyOf(blockerReasons, b.GetReason())
			if !ok {
				return Workflow{}, fmt.Errorf("workflow %s blocked by the unknown reason %v", w.GetId(), b.GetReason())
			}
			blockers = append(blockers, WorkflowBlocker{ServiceId: b.GetProviderId(), Reason: reason})
		}
		body.Blockers = &blockers
	}
	return body, nil
}

func graphBody(graph *workflowv1.Graph) (Graph, error) {
	body := Graph{Nodes: []Node{}, Edges: []Edge{}}
	for _, n := range graph.GetNodes() {
		kind, ok := keyOf(nodeKinds, n.GetKind())
		if !ok {
			return Graph{}, fmt.Errorf("node %q of unknown kind %v", n.GetId(), n.GetKind())
		}
		node := Node{Id: n.GetId(), Kind: kind}
		if provider := n.GetProviderId(); provider != "" {
			node.ServiceId = &provider
		}
		if component := n.GetComponentId(); component != "" {
			node.ComponentId = &component
		}
		if n.GetParams() != nil {
			params := n.GetParams().AsMap()
			node.Params = &params
		}
		if c := n.GetCondition(); c != nil {
			operator, ok := keyOf(operators, c.GetOperator())
			if !ok {
				return Graph{}, fmt.Errorf("node %q with the unknown operator %v", n.GetId(), c.GetOperator())
			}
			node.Condition = &Condition{Value: c.GetValue(), Operator: operator, CompareTo: c.CompareTo}
		}
		if r := n.GetReview(); r != nil {
			onTimeout, ok := keyOf(reviewTimeouts, r.GetOnTimeout())
			if !ok {
				return Graph{}, fmt.Errorf("node %q with the unknown timeout %v", n.GetId(), r.GetOnTimeout())
			}
			node.Review = &ReviewSettings{Value: r.GetValue(), DelayMinutes: int(r.GetDelayMinutes()), OnTimeout: &onTimeout}
		}
		body.Nodes = append(body.Nodes, node)
	}
	for _, e := range graph.GetEdges() {
		branch, ok := keyOf(branches, e.GetBranch())
		if !ok {
			return Graph{}, fmt.Errorf("edge %s -> %s on the unknown branch %v", e.GetFrom(), e.GetTo(), e.GetBranch())
		}
		body.Edges = append(body.Edges, Edge{From: e.GetFrom(), To: e.GetTo(), Branch: branch})
	}
	return body, nil
}

// keyOf reads a translation table backwards.
func keyOf[K, V comparable](table map[K]V, value V) (K, bool) {
	for k, v := range table {
		if v == value {
			return k, true
		}
	}
	var none K
	return none, false
}
