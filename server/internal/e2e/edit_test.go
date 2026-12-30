package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// A workflow is edited through the public API while one of its runs waits for
// its next attempt: that run ends on the version it started with, and the next
// one uses the new version.
func TestAnEditedWorkflowAppliesToTheNextRuns(t *testing.T) {
	s := newStack(t, bugTriage(t), map[string]string{
		"ENGINE_STEP_MAX_ATTEMPTS":    "20",
		"ENGINE_STEP_RETRY_DELAY":     "1s",
		"ENGINE_STEP_RETRY_FACTOR":    "1",
		"ENGINE_STEP_RETRY_MAX_DELAY": "1s",
	})
	s.fake.setDiscordDown(true)
	s.fake.open("bug: login fails")
	waitFor(t, "a run waiting for its next attempt", func() bool {
		runs := s.runs(t)
		return len(runs) == 1 && runs[0].GetStatus() == enginev1.RunStatus_RUN_STATUS_RETRYING
	})

	before := s.change(t, http.MethodPatch, map[string]any{"name": "Triage", "description": "Tell the team"})
	if before.Name != "Triage" || before.Version != 1 || !before.Enabled {
		t.Fatalf("after the rename: %+v", before)
	}
	message := (*before.Graph.Nodes[slices.IndexFunc(before.Graph.Nodes, func(n httpapi.Node) bool { return n.Id == "announce" })].Params)
	message["message"] = "Edited #{{ trigger.issue_number }}"
	edit := map[string]any{"name": "Edited", "graph": before.Graph}
	after := s.change(t, http.MethodPut, edit)
	if after.Name != "Edited" || after.Version != 2 || !after.Enabled || after.Description == nil || *after.Description != "Tell the team" {
		t.Fatalf("after the edit: %+v", after)
	}

	s.fake.setDiscordDown(false)
	s.finishedRuns(t, 1)
	s.fake.open("bug: logout fails")
	s.finishedRuns(t, 2)
	posts := s.fake.received("POST /api/webhooks/")
	if len(posts) != 2 || !strings.Contains(posts[0], "New bug #2: bug: login fails") || !strings.Contains(posts[1], "Edited #3") {
		t.Errorf("Discord messages: %q, want the first version for issue 2 and the second for issue 3", posts)
	}

	s.change(t, http.MethodPatch, map[string]any{"enabled": false})
	if paused := s.change(t, http.MethodPut, edit); paused.Enabled || paused.Version != 3 {
		t.Errorf("after the edit of a paused workflow: enabled %t, version %d", paused.Enabled, paused.Version)
	}
}
