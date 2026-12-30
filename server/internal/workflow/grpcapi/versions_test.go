package grpcapi_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/testing/protocmp"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// saved creates a workflow with n versions, whose names and texts are their numbers.
func (e *env) saved(t *testing.T, user uuid.UUID, n int) []*workflowv1.Workflow {
	t.Helper()
	names := []string{"1", "2", "3", "4", "5"}[:n]
	versions := []*workflowv1.Workflow{e.create(t, user, names[0], "")}
	for _, name := range names[1:] {
		e.clock.Advance(time.Hour)
		res, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: versions[0].GetId(), Name: name, Graph: graph(t, name)})
		if err != nil {
			t.Fatal(err)
		}
		versions = append(versions, res.GetWorkflow())
	}
	return versions
}

func TestVersionsAreListedNewestFirst(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	saved := e.saved(t, user, 5)
	e.create(t, user, "another workflow", "")
	id := saved[0].GetId()
	for limit, wantPages := range map[int32]int{0: 1, 2: 3, 5: 1} {
		var got []*workflowv1.VersionSummary
		pages, cursor := 0, ""
		for {
			res, err := e.server.ListVersions(as(user), &workflowv1.ListVersionsRequest{WorkflowId: id, Limit: limit, Cursor: cursor})
			if err != nil {
				t.Fatal(err)
			}
			got, pages = append(got, res.GetVersions()...), pages+1
			if cursor = res.GetNextCursor(); cursor == "" {
				break
			}
		}
		if len(got) != len(saved) || pages != wantPages {
			t.Fatalf("limit %d: %d versions in %d pages", limit, len(got), pages)
		}
		for i, v := range got {
			w := saved[len(saved)-1-i]
			want := &workflowv1.VersionSummary{Id: w.GetVersionId(), Version: w.GetVersion(), CreatedAt: w.GetUpdatedAt(), NodeCount: 3}
			if diff := cmp.Diff(want, v, protocmp.Transform()); diff != "" {
				t.Errorf("limit %d, item %d (-want +got):\n%s", limit, i, diff)
			}
		}
	}

	for _, req := range []*workflowv1.ListVersionsRequest{{Limit: 101}, {Limit: -1}, {Cursor: "?"}, {Cursor: "AAAA"}, {Cursor: "AAAAAA"}} {
		req.WorkflowId = id
		_, err := e.server.ListVersions(as(user), req)
		wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	}
	// The cursor of version 1: nothing follows.
	res, err := e.server.ListVersions(as(user), &workflowv1.ListVersionsRequest{WorkflowId: id, Cursor: "AAAAAQ"})
	if err != nil || len(res.GetVersions()) != 0 || res.GetNextCursor() != "" {
		t.Errorf("after the first version = %v, %v", res, err)
	}
}

func TestAVersionIsReadByItsNumber(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	for _, w := range e.saved(t, user, 2) {
		res, err := e.server.GetVersionByNumber(as(user), &workflowv1.GetVersionByNumberRequest{WorkflowId: w.GetId(), Version: w.GetVersion()})
		if err != nil {
			t.Fatal(err)
		}
		// The same as engine reads for a run.
		want, err := e.version(user, w.GetVersionId())
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, res.GetVersion(), protocmp.Transform()); diff != "" {
			t.Errorf("version %d (-want +got):\n%s", w.GetVersion(), diff)
		}
	}
}

func TestVersionsThatDoNotExist(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	id := e.create(t, user, "1", "").GetId()
	for name, tc := range map[string]struct {
		ctx     context.Context //nolint:containedctx // the caller of one case
		id      string
		version int32
		code    codes.Code
		reason  string
	}{
		"unknown number":   {as(user), id, 2, codes.NotFound, "workflow.version_not_found"},
		"another user":     {as(uuid.NewV7()), id, 1, codes.NotFound, "workflow.not_found"},
		"no such number":   {as(uuid.NewV7()), id, 2, codes.NotFound, "workflow.not_found"},
		"no workflow":      {as(user), uuid.NewV7().String(), 1, codes.NotFound, "workflow.not_found"},
		"not a uuid":       {as(user), "one", 1, codes.InvalidArgument, "request.invalid"},
		"nobody signed in": {context.Background(), id, 1, codes.Unauthenticated, "auth.unauthenticated"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := e.server.GetVersionByNumber(tc.ctx, &workflowv1.GetVersionByNumberRequest{WorkflowId: tc.id, Version: tc.version})
			wantStatus(t, err, tc.code, tc.reason)
			_, err = e.server.RestoreVersion(tc.ctx, &workflowv1.RestoreVersionRequest{WorkflowId: tc.id, Version: tc.version})
			wantStatus(t, err, tc.code, tc.reason)
			if tc.reason != "workflow.version_not_found" {
				_, err = e.server.ListVersions(tc.ctx, &workflowv1.ListVersionsRequest{WorkflowId: tc.id})
				wantStatus(t, err, tc.code, tc.reason)
			}
		})
	}
	if n := e.count(t, "workflow_versions"); n != 1 {
		t.Errorf("%d versions, want 1", n)
	}
}

func TestRestoringAVersionSavesItAgain(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	saved := e.saved(t, user, 5)
	id := saved[0].GetId()
	if _, err := e.setEnabled(user, id, false); err != nil {
		t.Fatal(err)
	}
	restore := &workflowv1.RestoreVersionRequest{WorkflowId: id, Version: 2}
	res, err := e.server.RestoreVersion(as(user), restore)
	if err != nil {
		t.Fatal(err)
	}
	got := res.GetWorkflow()
	if got.GetVersion() != 6 || got.GetVersionId() == saved[1].GetVersionId() || got.GetName() != "5" || got.GetEnabled() {
		t.Errorf("restored = %v", got)
	}
	if diff := cmp.Diff(saved[1].GetGraph(), got.GetGraph(), protocmp.Transform()); diff != "" {
		t.Errorf("graph (-version 2 +version 6):\n%s", diff)
	}
	wantHook(t, e.engine.last(t), user, got, 7, false)

	// The catalogue of today decides, not the one of the time.
	e.catalog.withoutReactions = true
	_, err = e.server.RestoreVersion(as(user), restore)
	if diff := cmp.Diff([][3]string{{"/graph/nodes/2/componentId", "workflow.unknown_component", "2"}}, violations(t, err)); diff != "" {
		t.Errorf("violations (-want +got):\n%s", diff)
	}
	if v := e.get(t, user, id).GetVersion(); v != 6 {
		t.Errorf("version %d after a refused restore, want 6", v)
	}
}
