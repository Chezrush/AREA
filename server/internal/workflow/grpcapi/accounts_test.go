package grpcapi_test

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

const (
	connected   = connectorv1.CheckStatus_CHECK_STATUS_CONNECTED
	needsReauth = connectorv1.CheckStatus_CHECK_STATUS_NEEDS_REAUTH
	missing     = connectorv1.CheckStatus_CHECK_STATUS_MISSING
)

// fakeAccounts has every service connected but those of statuses, and can be
// unreachable.
type fakeAccounts struct {
	statuses map[string]connectorv1.CheckStatus
	down     bool

	mu       sync.Mutex
	requests []*connectorv1.CheckConnectionsRequest
}

func (f *fakeAccounts) CheckConnections(_ context.Context, in *connectorv1.CheckConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.CheckConnectionsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, in)
	if f.down {
		return nil, status.Error(codes.Unavailable, "down")
	}
	res := &connectorv1.CheckConnectionsResponse{}
	for _, id := range in.GetProviderIds() {
		check := &connectorv1.ConnectionCheck{ProviderId: id, Status: connected}
		if other, ok := f.statuses[id]; ok {
			check.Status = other
		}
		res.Checks = append(res.Checks, check)
	}
	return res, nil
}

// lampGraph ends with two reactions of the service lamp.
func lampGraph(t *testing.T) *workflowv1.Graph {
	t.Helper()
	g := graph(t, "x")
	previous := "2"
	for _, id := range []string{"3", "4"} {
		g.Nodes = append(g.Nodes, &workflowv1.Node{
			Id: id, Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "lamp", ComponentId: "blink",
			Params: params(t, map[string]any{"color": "red"}),
		})
		g.Edges = append(g.Edges, &workflowv1.Edge{From: previous, To: id, Branch: workflowv1.Branch_BRANCH_NEXT})
		previous = id
	}
	return g
}

func wantBlockers(t *testing.T, w *workflowv1.Workflow, want *workflowv1.Blockers) {
	t.Helper()
	if diff := cmp.Diff(want, w.GetBlockers(), protocmp.Transform()); diff != "" {
		t.Errorf("blockers (-want +got):\n%s", diff)
	}
}

func TestEnablingNeedsEveryServiceConnected(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	e.accounts.statuses = map[string]connectorv1.CheckStatus{"demo": needsReauth, "lamp": missing}
	create := &workflowv1.CreateRequest{Name: "a", Graph: lampGraph(t), IdempotencyKey: "key"}
	refusedOnNodes := [][3]string{
		{"/graph/nodes/0/serviceId", "connection.needs_reauth", "trigger"},
		{"/graph/nodes/3/serviceId", "connection.not_found", "3"},
	}

	_, err := e.server.Create(as(user), create)
	wantStatus(t, err, codes.FailedPrecondition, "workflow.service_not_connected")
	if diff := cmp.Diff(refusedOnNodes, entries(err)); diff != "" {
		t.Errorf("violations of the creation (-want +got):\n%s", diff)
	}
	if n := e.count(t, "workflows"); n != 0 || len(e.engine.hooks) != 0 {
		t.Fatalf("a refused creation left %d workflows and %d hooks", n, len(e.engine.hooks))
	}
	want := &connectorv1.CheckConnectionsRequest{UserId: user.String(), ProviderIds: []string{"demo", "lamp"}}
	if diff := cmp.Diff([]*connectorv1.CheckConnectionsRequest{want}, e.accounts.requests, protocmp.Transform()); diff != "" {
		t.Errorf("checks (-want +got):\n%s", diff)
	}

	// The same workflow can be saved paused, and tells what to connect.
	create.Enabled = new(false)
	res, err := e.server.Create(as(user), create)
	if err != nil {
		t.Fatal(err)
	}
	id := res.GetWorkflow().GetId()
	both := &workflowv1.Blockers{Items: []*workflowv1.Blocker{
		{ProviderId: "demo", Reason: workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH},
		{ProviderId: "lamp", Reason: workflowv1.BlockerReason_BLOCKER_REASON_MISSING},
	}}
	wantBlockers(t, res.GetWorkflow(), both)
	wantBlockers(t, e.get(t, user, id), both)

	enable := &workflowv1.PatchRequest{WorkflowId: id, Enabled: new(true), Name: new("b")}
	_, err = e.patch(user, enable)
	wantStatus(t, err, codes.FailedPrecondition, "workflow.service_not_connected")
	onEnabled := [][3]string{{"/enabled", "connection.needs_reauth", "trigger"}, {"/enabled", "connection.not_found", "3"}}
	if diff := cmp.Diff(onEnabled, entries(err)); diff != "" {
		t.Errorf("violations of PATCH (-want +got):\n%s", diff)
	}
	update := &workflowv1.UpdateRequest{WorkflowId: id, Name: "b", Graph: lampGraph(t), Enabled: new(true)}
	_, err = e.server.Update(as(user), update)
	wantStatus(t, err, codes.FailedPrecondition, "workflow.service_not_connected")
	if diff := cmp.Diff(refusedOnNodes, entries(err)); diff != "" {
		t.Errorf("violations of PUT (-want +got):\n%s", diff)
	}
	if w := e.get(t, user, id); w.GetEnabled() || w.GetName() != "a" || w.GetVersion() != 1 {
		t.Errorf("after the refusals: %v", w)
	}
	// Another user learns nothing from the checks.
	_, err = e.setEnabled(uuid.NewV7(), id, true)
	wantStatus(t, err, codes.NotFound, "workflow.not_found")

	// Once connected, the same request succeeds.
	e.accounts.statuses = nil
	w, err := e.patch(user, enable)
	if err != nil {
		t.Fatal(err)
	}
	if !w.GetEnabled() || w.GetName() != "b" {
		t.Errorf("enabled = %v", w)
	}
	wantBlockers(t, w, &workflowv1.Blockers{})
}

func TestALostConnectionDoesNotPreventFromEditing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	id := e.create(t, user, "a", "key").GetId()
	e.accounts.statuses = map[string]connectorv1.CheckStatus{"demo": needsReauth}
	res, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: id, Name: "b", Graph: graph(t, "b")})
	if err != nil || !res.GetWorkflow().GetEnabled() || len(res.GetWorkflow().GetBlockers().GetItems()) != 1 {
		t.Errorf("edited = %v, %v", res, err)
	}
	if _, err := e.patch(user, &workflowv1.PatchRequest{WorkflowId: id, Name: new("c")}); err != nil {
		t.Errorf("rename: %v", err)
	}
	// Repeating a creation gives its first answer, not a refusal.
	if again := e.create(t, user, "a", "key"); again.GetId() != id {
		t.Errorf("repeated creation = %v", again)
	}
	if w, err := e.setEnabled(user, id, false); err != nil || w.GetEnabled() {
		t.Errorf("paused = %v, %v", w, err)
	}
}

func TestConnectorUnreachable(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	id := e.create(t, user, "a", "").GetId()
	if _, err := e.setEnabled(user, id, false); err != nil {
		t.Fatal(err)
	}
	e.accounts.down = true

	_, err := e.setEnabled(user, id, true)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: "b", Graph: graph(t, "b")})
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	if n := e.count(t, "workflows"); n != 1 {
		t.Errorf("%d workflows, want 1", n)
	}
	w := e.get(t, user, id)
	if w.GetEnabled() {
		t.Error("the workflow was enabled")
	}
	wantBlockers(t, w, nil)
	// Pausing does not need connector.
	if _, err := e.setEnabled(user, id, false); err != nil {
		t.Errorf("pause: %v", err)
	}
}
