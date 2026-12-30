package github_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// label answers the two routes of the labels. As GitHub does, it creates an
// unknown label that is added to an issue, and ignores the case of a name.
func (f *fake) label(w http.ResponseWriter, r *http.Request, body []byte) {
	if name, ok := strings.CutPrefix(r.URL.Path, "/repos/octo/repo/labels/"); ok && r.Method == http.MethodGet {
		for _, known := range f.labels {
			if strings.EqualFold(known, name) {
				_ = json.NewEncoder(w).Encode(map[string]any{"name": known})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var given struct {
		Labels []string `json:"labels"`
	}
	if r.Method != http.MethodPost || r.URL.Path != "/repos/octo/repo/issues/12/labels" || json.Unmarshal(body, &given) != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	listed := []map[string]any{{"name": "already there"}}
	if !f.labelsDropped {
		f.labels = append(f.labels, given.Labels...)
		for _, name := range given.Labels {
			listed = append(listed, map[string]any{"name": name})
		}
	}
	_ = json.NewEncoder(w).Encode(listed)
}

func addLabel(client *http.Client, number, label string) (map[string]any, error) {
	return github.AddLabel(context.Background(), catalog.Call{
		Client: client, AccessToken: "access", Params: map[string]any{"repository": "octo/repo", "issue_number": number, "label": label},
	}, "run:node")
}

func TestAddLabel(t *testing.T) {
	f := &fake{labels: []string{"Kind/Bug report?"}}
	outputs, err := addLabel(f.client(t), "12", "kind/bug report?")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"label": "Kind/Bug report?"}, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	want := []request{
		{method: http.MethodGet, path: "/repos/octo/repo/labels/kind%2Fbug%20report%3F", authorization: "Bearer access"},
		{method: http.MethodPost, path: "/repos/octo/repo/issues/12/labels", authorization: "Bearer access", body: `{"labels":["Kind/Bug report?"]}`},
	}
	if diff := cmp.Diff(want, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestAddLabelNeverCreatesOne(t *testing.T) {
	f := &fake{labels: []string{"bug"}}
	_, err := addLabel(f.client(t), "12", "bugs")
	if failure := apperr.From(err); failure.Code != apperr.ProviderRejected || !strings.Contains(failure.Message, "no such label") {
		t.Errorf("error = %v", err)
	}
	if len(f.received()) != 1 || len(f.labels) != 1 {
		t.Errorf("requests = %+v, labels = %v", f.received(), f.labels)
	}
}

func TestAddLabelRefusals(t *testing.T) {
	f := &fake{labels: []string{"bug"}, labelsDropped: true}
	client := f.client(t)
	if _, err := addLabel(client, "13", "bug"); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("missing issue: error = %v", err)
	}
	if _, err := addLabel(client, "12", "bug"); apperr.From(err).Code != apperr.ProviderRejected {
		t.Errorf("dropped label: error = %v", err)
	}
	sent := len(f.received())
	for _, given := range [][2]string{{"12", ""}, {"12", " "}, {"12", "."}, {"12", ".."}, {"0", "bug"}, {"12/labels", "bug"}, {"", "bug"}} {
		if _, err := addLabel(client, given[0], given[1]); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", given, err)
		}
	}
	if len(f.received()) != sent {
		t.Error("a request was sent for invalid parameters")
	}
	if _, err := addLabel((&fake{status: http.StatusOK, answer: `{}`}).client(t), "12", "bug"); apperr.From(err).Code != apperr.ProviderUnavailable {
		t.Errorf("unreadable label: error = %v", err)
	}
}
