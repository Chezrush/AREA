package grpcapi_test

import (
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// reviewed is graph with a review before its reaction.
func reviewed(t *testing.T) *workflowv1.Graph {
	t.Helper()
	g := graph(t, "{{ node_r.value }}")
	g.Nodes = append(g.Nodes, &workflowv1.Node{Id: "r", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: &workflowv1.ReviewSettings{
		Value: "{{ trigger.title }}", DelayMinutes: 90, OnTimeout: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED,
	}})
	g.Edges[1].To = "r"
	g.Edges = append(g.Edges, &workflowv1.Edge{From: "r", To: "2", Branch: workflowv1.Branch_BRANCH_NEXT})
	return g
}

func TestAReviewIsSavedDescribedAndShared(t *testing.T) {
	e, author, importer := newEnv(t), uuid.NewV7(), uuid.NewV7()
	created, err := e.server.Create(as(author), &workflowv1.CreateRequest{Name: "Ask me first", Graph: reviewed(t)})
	if err != nil {
		t.Fatal(err)
	}
	w := created.GetWorkflow()
	version, err := e.version(author, w.GetVersionId())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(reviewed(t), version.GetGraph(), protocmp.Transform()); diff != "" {
		t.Errorf("graph that engine reads (-want +got):\n%s", diff)
	}

	described, err := e.server.DescribeVersions(as(author), &workflowv1.DescribeVersionsRequest{VersionIds: []string{w.GetVersionId()}})
	if err != nil {
		t.Fatal(err)
	}
	want := &workflowv1.NodeDescription{Id: "r", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Branch: workflowv1.Branch_BRANCH_TRUE}
	if diff := cmp.Diff(want, described.GetVersions()[0].GetNodes()[2], protocmp.Transform()); diff != "" {
		t.Errorf("description (-want +got):\n%s", diff)
	}

	file, err := e.files().Export(as(author), &workflowv1.ExportRequest{WorkflowId: w.GetId()})
	if err != nil {
		t.Fatal(err)
	}
	imported, err := e.files().Import(as(importer), &workflowv1.ImportRequest{Content: file.GetContent(), Params: folder(t, "in")})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(reviewed(t), imported.GetWorkflow().GetGraph(), protocmp.Transform()); diff != "" {
		t.Errorf("imported graph (-want +got):\n%s", diff)
	}

	for name, tc := range map[string]struct {
		change func(map[string]any)
		want   [3]string
	}{
		"no delay":    {func(settings map[string]any) { settings["delayMinutes"] = 0 }, [3]string{"/file/graph/nodes/3/review/delayMinutes", "validation.invalid", "r"}},
		"unknown end": {func(settings map[string]any) { settings["onTimeout"] = "later" }, [3]string{"/file/graph/nodes/3/review/onTimeout", "validation.invalid", "r"}},
	} {
		content := forged(t, file.GetContent(), func(d map[string]any) { tc.change(node(d, 3)["review"].(map[string]any)) })
		_, err := e.files().Import(as(importer), &workflowv1.ImportRequest{Content: content, Params: folder(t, "in")})
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		if diff := cmp.Diff([][3]string{tc.want}, violations(t, err)); diff != "" {
			t.Errorf("%s: violations (-want +got):\n%s", name, diff)
		}
	}

	setting := forged(t, file.GetContent(), func(d map[string]any) {
		d["settings"] = append(d["settings"].([]any), map[string]any{"nodeId": "r", "param": "value"})
	})
	if _, err := e.files().Import(as(importer), &workflowv1.ImportRequest{Content: setting, Params: folder(t, "in")}); err == nil {
		t.Error("a review took a parameter to fill in")
	}
}
