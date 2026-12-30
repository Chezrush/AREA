package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// webDraft is the body that the web client sends: a name and a graph, no state.
// The user of the stack never connected Spotify.
const webDraft = `{"name":"Playlist","graph":{"nodes":[
	{"id":"trigger","kind":"trigger","serviceId":"github","componentId":"new_issue","params":{"repository":"octo/repo"}},
	{"id":"1","kind":"reaction","serviceId":"spotify","componentId":"add_to_playlist","params":{"playlist":"37i9dQZF1DXcBWIGoYBM5M","track_uri":"spotify:track:4uLU6hMCjMI75M1A2tKUQC"}}
],"edges":[{"from":"trigger","to":"1","branch":"next"}]}}`

func TestADraftOfTheWebClientIsNeverLost(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	key := http.Header{"Idempotency-Key": {"0123456789abcdef0123456789abcdef"}}
	var first httpapi.Workflow
	for range 2 {
		rec := send(t, s.api, http.MethodPost, "/v1/workflows", []byte(webDraft), key)
		var w httpapi.Workflow
		if err := json.Unmarshal(rec.Body.Bytes(), &w); err != nil || rec.Code != http.StatusCreated {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		want := []httpapi.WorkflowBlocker{{ServiceId: "spotify", Reason: httpapi.WorkflowBlockerReasonMissing}}
		if w.Enabled || w.Blockers == nil || !cmp.Equal(*w.Blockers, want) {
			t.Errorf("created: %s", rec.Body)
		}
		if first.Id != w.Id && first.Name != "" {
			t.Errorf("the repeated request created %s after %s", w.Id, first.Id)
		}
		first = w
	}
	rec := send(t, s.api, http.MethodPatch, "/v1/workflows/"+first.Id.String(), []byte(`{"enabled":true}`), nil)
	if rec.Code != http.StatusConflict {
		t.Errorf("enabling it: status %d: %s", rec.Code, rec.Body)
	}
}
