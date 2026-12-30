package e2e

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

// component is an action or a reaction with valid parameters. output is a key
// that an action publishes; a reaction takes its reference in input.
type component struct {
	service, id   string
	params        map[string]any
	output, input string
}

var (
	actions = []component{
		{"github", "new_pull_request", map[string]any{"repository": "octo/repo"}, "pull_request_number", ""},
		{"github", "new_commit", map[string]any{"repository": "octo/repo", "branch": "main"}, "sha", ""},
		{"github", "new_release", map[string]any{"repository": "octo/repo"}, "prerelease", ""},
		{"google", "event_starting", map[string]any{"lead_minutes": 10}, "start", ""},
		{"google", "new_file", map[string]any{"folder": "root"}, "name", ""},
	}
	reactions = []component{
		{"github", "comment_issue", map[string]any{"repository": "octo/repo", "issue_number": "1", "body": "Hello"}, "", "body"},
		{"github", "create_issue", map[string]any{"repository": "octo/repo", "title": "Hello"}, "", "title"},
		{"github", "add_label", map[string]any{"repository": "octo/repo", "issue_number": "1", "label": "bug"}, "", "issue_number"},
		{"google", "send_email", map[string]any{"to": "ada@example.com", "subject": "Hello", "body": "Hello"}, "", "to"},
		{"google", "append_row", map[string]any{"spreadsheet": "1234567890", "sheet": "Runs", "value_1": "Hello"}, "", "value_2"},
	}
)

// The clients and the workflow service only know a component from its manifest:
// each one is listed in both languages, accepted in a workflow, and guarded
// against a reference to a key that no node publishes.
func TestEveryComponentIsListedAndSavesInAWorkflow(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	built, err := s.connector.GetCatalog(s.ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, p := range built.GetProviders() {
		for _, a := range p.GetActions() {
			listed[p.GetId()+"/"+a.GetId()] = a.GetDescription().GetEn() != "" && a.GetDescription().GetFr() != ""
		}
		for _, r := range p.GetReactions() {
			listed[p.GetId()+"/"+r.GetId()] = r.GetDescription().GetEn() != "" && r.GetDescription().GetFr() != ""
		}
	}
	for _, action := range actions {
		s.saves(t, listed, action, reactions[0])
	}
	for _, reaction := range reactions {
		s.saves(t, listed, actions[0], reaction)
	}
}

func (s *stack) saves(t *testing.T, listed map[string]bool, action, reaction component) {
	t.Helper()
	for _, c := range []component{action, reaction} {
		if !listed[c.service+"/"+c.id] {
			t.Errorf("%s/%s is not in the catalogue in both languages", c.service, c.id)
		}
	}
	for key, want := range map[string]int{action.output: http.StatusCreated, "undeclared": http.StatusUnprocessableEntity} {
		params := maps.Clone(reaction.params)
		params[reaction.input] = "{{ trigger." + key + " }}"
		body, err := json.Marshal(map[string]any{"name": action.id + " to " + reaction.id, "enabled": false, "graph": map[string]any{
			"nodes": []map[string]any{
				{"id": "trigger", "kind": "trigger", "serviceId": action.service, "componentId": action.id, "params": action.params},
				{"id": "then", "kind": "reaction", "serviceId": reaction.service, "componentId": reaction.id, "params": params},
			},
			"edges": []map[string]any{{"from": "trigger", "to": "then", "branch": "next"}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		res := s.call(t, http.MethodPost, "/v1/workflows", body)
		if res.Code != want || want == http.StatusUnprocessableEntity && !strings.Contains(res.Body.String(), "workflow.invalid_reference") {
			t.Errorf("%s then %s with %q: status %d, want %d: %s", action.id, reaction.id, key, res.Code, want, res.Body)
		}
	}
}
