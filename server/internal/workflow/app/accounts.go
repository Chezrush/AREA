package app

import (
	"context"
	"slices"
	"time"
	"uuid"

	"google.golang.org/grpc" //nolint:depguard // the call options of the generated connector client, which this package consumes

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Accounts is connector, which holds the connections of each user.
type Accounts interface {
	CheckConnections(ctx context.Context, in *connectorv1.CheckConnectionsRequest, opts ...grpc.CallOption) (*connectorv1.CheckConnectionsResponse, error)
}

// Timeouts bounds each call to another service.
type Timeouts struct {
	Connector, Engine time.Duration
}

// optionalTimeout bounds a call that an answer can do without: a service that
// hangs must not slow down what does not need it.
const optionalTimeout = time.Second

// NotConnectedError refuses to enable a workflow, with one violation per
// service that its owner has to connect.
type NotConnectedError struct {
	Violations []*workflowv1.Violation
}

// Error implements error.
func (e *NotConnectedError) Error() string { return string(apperr.WorkflowServiceNotConnected) }

// Blockers returns the services that the owner of w has to connect before it can
// run, in the order of the nodes. It fails when connector cannot tell.
func (s *Service) Blockers(ctx context.Context, w Workflow) ([]*workflowv1.Blocker, error) {
	return s.blockers(ctx, optionalTimeout, w.UserID, providersOf(w.Graph))
}

// providersOf lists the services of a graph in the order of the nodes, each once.
func providersOf(graph *workflowv1.Graph) []string {
	var providers []string
	for _, node := range graph.GetNodes() {
		if id := node.GetProviderId(); id != "" && !slices.Contains(providers, id) {
			providers = append(providers, id)
		}
	}
	return providers
}

func (s *Service) blockers(ctx context.Context, timeout time.Duration, userID uuid.UUID, providers []string) ([]*workflowv1.Blocker, error) {
	if len(providers) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := s.accounts.CheckConnections(ctx, &connectorv1.CheckConnectionsRequest{UserId: userID.String(), ProviderIds: providers})
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The connections cannot be read.")
	}
	var found []*workflowv1.Blocker
	for _, check := range res.GetChecks() {
		blocker := &workflowv1.Blocker{ProviderId: check.GetProviderId()}
		switch check.GetStatus() {
		case connectorv1.CheckStatus_CHECK_STATUS_MISSING:
			blocker.Reason = workflowv1.BlockerReason_BLOCKER_REASON_MISSING
		case connectorv1.CheckStatus_CHECK_STATUS_NEEDS_REAUTH:
			blocker.Reason = workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH
		default:
			continue
		}
		found = append(found, blocker)
	}
	return found, nil
}

// startsEnabled gives the state of a new workflow. A draft that asks for none is
// always saved, so that its author does not lose it: paused when a service is to
// be connected, or when connector cannot tell.
func (s *Service) startsEnabled(ctx context.Context, userID uuid.UUID, draft Draft) (bool, error) {
	if draft.Enabled == nil {
		blockers, err := s.blockers(ctx, s.timeouts.Connector, userID, providersOf(draft.Graph))
		return err == nil && len(blockers) == 0, nil
	}
	if !*draft.Enabled {
		return false, nil
	}
	return true, s.requireConnections(ctx, userID, draft.Graph, providersOf(draft.Graph), servicePointer)
}

// requireServices checks what a save on current would make an enabled workflow
// depend on: every service of the graph when it becomes enabled, only the added
// ones when it already is. A connection lost since does not prevent from editing.
func (s *Service) requireServices(ctx context.Context, current Workflow, change Change, graph *workflowv1.Graph, pointer func(node int) string) error {
	enabled := current.Enabled
	if change.Enabled != nil {
		enabled = *change.Enabled
	}
	if !enabled {
		return nil
	}
	providers := providersOf(graph)
	if current.Enabled {
		known := providersOf(current.Graph)
		providers = slices.DeleteFunc(providers, func(id string) bool { return slices.Contains(known, id) })
	}
	return s.requireConnections(ctx, current.UserID, graph, providers, pointer)
}

// requireConnections refuses a graph when one of these providers of it is
// blocked. pointer gives the field in cause from the position of the first node
// of the service.
func (s *Service) requireConnections(ctx context.Context, userID uuid.UUID, graph *workflowv1.Graph, providers []string, pointer func(node int) string) error {
	blockers, err := s.blockers(ctx, s.timeouts.Connector, userID, providers)
	if err != nil || len(blockers) == 0 {
		return err
	}
	refused := &NotConnectedError{}
	for _, blocker := range blockers {
		code, message := apperr.ConnectionNotFound, " is not connected."
		if blocker.GetReason() == workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH {
			code, message = apperr.ConnectionNeedsReauth, " must be connected again."
		}
		node := slices.IndexFunc(graph.GetNodes(), func(n *workflowv1.Node) bool { return n.GetProviderId() == blocker.GetProviderId() })
		v := violation(pointer(node), code, "The service "+blocker.GetProviderId()+message)
		v.NodeId = graph.GetNodes()[node].GetId()
		refused.Violations = append(refused.Violations, v)
	}
	return refused
}
