package grpcapi_test

import (
	"fmt"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

func (e *env) dependents(t *testing.T, user uuid.UUID, providers ...string) []*workflowv1.ProviderDependents {
	t.Helper()
	res, err := e.server.ListDependents(as(user), &workflowv1.ListDependentsRequest{ProviderIds: providers})
	if err != nil {
		t.Fatalf("ListDependents(): %v", err)
	}
	return res.GetProviders()
}

func TestDependentsOfAProvider(t *testing.T) {
	e := newEnv(t)
	user := uuid.NewV7()
	first := e.create(t, user, "first", "")
	e.clock.Advance(time.Minute)
	second := e.create(t, user, "second", "")
	e.create(t, uuid.NewV7(), "of someone else", "")
	if _, err := e.server.SetEnabled(as(user), &workflowv1.SetEnabledRequest{WorkflowId: first.GetId(), Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.server.SetEnabled(as(user), &workflowv1.SetEnabledRequest{WorkflowId: second.GetId(), Enabled: false}); err != nil {
		t.Fatal(err)
	}

	// Each uses the provider in two nodes, and counts once.
	found := e.dependents(t, user, "unused", "demo")
	if len(found) != 1 || found[0].GetProviderId() != "demo" || found[0].GetTotal() != 2 || len(found[0].GetWorkflows()) != 2 {
		t.Fatalf("dependents: %v", found)
	}
	newest, oldest := found[0].GetWorkflows()[0], found[0].GetWorkflows()[1]
	if newest.GetWorkflowId() != second.GetId() || newest.GetName() != "second" || newest.GetEnabled() || oldest.GetWorkflowId() != first.GetId() || !oldest.GetEnabled() {
		t.Errorf("workflows: %v", found[0].GetWorkflows())
	}
	if none := e.dependents(t, user); len(none) != 0 {
		t.Errorf("no provider asked: %v", none)
	}
}

// Only the current version counts: engine runs no other.
func TestAnOldVersionDependsOnNothing(t *testing.T) {
	e := newEnv(t)
	user := uuid.NewV7()
	old := graph(t, "old")
	old.Nodes[2].ProviderId = "former"
	created, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: "edited", Graph: old})
	if err != nil {
		t.Fatal(err)
	}
	w := created.GetWorkflow()
	if found := e.dependents(t, user, "former", "demo"); len(found) != 2 {
		t.Fatalf("before the edit: %v", found)
	}
	if _, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: w.GetId(), Name: "edited", Graph: graph(t, "new")}); err != nil {
		t.Fatal(err)
	}
	if found := e.dependents(t, user, "former", "demo"); len(found) != 1 || found[0].GetProviderId() != "demo" || found[0].GetTotal() != 1 {
		t.Errorf("after the edit: %v", found)
	}
}

func TestDependentsAreBounded(t *testing.T) {
	e := newEnv(t)
	user := uuid.NewV7()
	for i := range app.MaxDependents + 1 {
		e.create(t, user, fmt.Sprintf("workflow %d", i), "")
	}
	if found := e.dependents(t, user, "demo"); found[0].GetTotal() != app.MaxDependents+1 || len(found[0].GetWorkflows()) != app.MaxDependents {
		t.Errorf("total %d, %d workflows", found[0].GetTotal(), len(found[0].GetWorkflows()))
	}
	_, err := e.server.ListDependents(as(user), &workflowv1.ListDependentsRequest{ProviderIds: make([]string, 101)})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("101 providers: %v", err)
	}
	_, err = e.server.ListDependents(t.Context(), &workflowv1.ListDependentsRequest{ProviderIds: []string{"demo"}})
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("no user: %v", err)
	}
}
