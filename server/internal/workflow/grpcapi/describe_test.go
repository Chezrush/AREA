package grpcapi_test

import (
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/testing/protocmp"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

func TestDescribeVersionsGivesNamesAndNodesInOrder(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	first := e.create(t, user, "first", "")
	// Saved out of order, with a node on the other branch.
	g := graph(t, "x")
	g.Nodes = append([]*workflowv1.Node{{
		Id: "3", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "demo", ComponentId: "note", Params: params(t, map[string]any{"text": "y"}),
	}}, g.GetNodes()...)
	g.Edges = append(g.Edges, &workflowv1.Edge{From: "c", To: "3", Branch: workflowv1.Branch_BRANCH_FALSE})
	res, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: first.GetId(), Name: "renamed", Graph: g})
	if err != nil {
		t.Fatal(err)
	}
	second := res.GetWorkflow()
	stranger := e.create(t, uuid.NewV7(), "hidden", "")

	got, err := e.server.DescribeVersions(as(user), &workflowv1.DescribeVersionsRequest{
		VersionIds: []string{second.GetVersionId(), first.GetVersionId(), stranger.GetVersionId(), uuid.NewV7().String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	trunk := []*workflowv1.NodeDescription{
		{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "demo", ComponentId: "new_item"},
		{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION},
		{Id: "2", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "demo", ComponentId: "note", Branch: workflowv1.Branch_BRANCH_TRUE},
	}
	want := []*workflowv1.VersionDescription{
		{VersionId: first.GetVersionId(), WorkflowId: first.GetId(), WorkflowName: "renamed", Version: 1, Nodes: trunk},
		{VersionId: second.GetVersionId(), WorkflowId: first.GetId(), WorkflowName: "renamed", Version: 2, Nodes: append(slices.Clone(trunk),
			&workflowv1.NodeDescription{Id: "3", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "demo", ComponentId: "note", Branch: workflowv1.Branch_BRANCH_FALSE})},
	}
	byVersion := cmpopts.SortSlices(func(a, b *workflowv1.VersionDescription) bool { return a.GetVersion() < b.GetVersion() })
	if diff := cmp.Diff(want, got.GetVersions(), protocmp.Transform(), byVersion); diff != "" {
		t.Errorf("versions (-want +got):\n%s", diff)
	}
}

func TestDescribeVersionsRefusals(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	for name, ids := range map[string][]string{
		"not a UUID": {"x"},
		"too many":   slices.Repeat([]string{uuid.NewV7().String()}, 101),
	} {
		_, err := e.server.DescribeVersions(as(user), &workflowv1.DescribeVersionsRequest{VersionIds: ids})
		t.Run(name, func(t *testing.T) { wantStatus(t, err, codes.InvalidArgument, "request.invalid") })
	}
	_, err := e.server.DescribeVersions(t.Context(), &workflowv1.DescribeVersionsRequest{})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	e.pool.Close()
	_, err = e.server.DescribeVersions(as(user), &workflowv1.DescribeVersionsRequest{VersionIds: []string{uuid.NewV7().String()}})
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
}

func TestFindByName(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	release := e.create(t, user, "Été : publication 100%", "")
	issues := e.create(t, user, "Issue triage", "")
	e.create(t, uuid.NewV7(), "Issue of somebody else", "")

	for text, want := range map[string][]string{
		"ISSUE":       {issues.GetId()},
		"ete":         {release.GetId()},
		"PUBLICATIÓN": {release.GetId()},
		"100%":        {release.GetId()},
		"%":           {release.GetId()},
		"_":           nil,
		"i":           {release.GetId(), issues.GetId()},
	} {
		res, err := e.server.FindByName(as(user), &workflowv1.FindByNameRequest{Text: text})
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		got := slices.Sorted(slices.Values(res.GetWorkflowIds()))
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q finds %v, want %v", text, got, want)
		}
	}
	for name, text := range map[string]string{"empty": "", "too long": strings.Repeat("é", 101), "null character": "a\x00"} {
		_, err := e.server.FindByName(as(user), &workflowv1.FindByNameRequest{Text: text})
		t.Run(name, func(t *testing.T) { wantStatus(t, err, codes.InvalidArgument, "request.invalid") })
	}
	_, err := e.server.FindByName(t.Context(), &workflowv1.FindByNameRequest{Text: "a"})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
}
