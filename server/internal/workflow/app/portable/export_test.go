package portable_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"strings"
	"testing"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

var update = flag.Bool("update", false, "write the golden files again")

// fakeWorkflows holds one workflow, whoever asks for it. The creations are tested
// over the real ones, in grpcapi.
type fakeWorkflows struct {
	portable.Workflows
	stored app.Workflow
}

func (f *fakeWorkflows) Get(context.Context, uuid.UUID, uuid.UUID) (app.Workflow, error) {
	return f.stored, nil
}

type fakeServices struct {
	portable.Services
	err error
}

func (f *fakeServices) Catalogue(context.Context) (portable.Catalogue, error) {
	if f.err != nil {
		return nil, f.err
	}
	return portable.Catalogue{
		"github": {
			Actions:   map[string]portable.Component{"new_issue": {"repository": {Personal: true}, "label": {}}},
			Reactions: map[string]portable.Component{"comment_issue": {"repository": {Personal: true}, "issue_number": {}, "body": {}}},
		},
		"discord": {Reactions: map[string]portable.Component{"send_message": {"message": {}, "mention_here": {}}}},
	}, nil
}

func params(t *testing.T, values map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(values)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// triage has every kind of node, and a repository both typed and referenced.
func triage(t *testing.T) app.Workflow {
	t.Helper()
	empty := ""
	return app.Workflow{
		ID: uuid.NewV7(), UserID: uuid.NewV7(), VersionID: uuid.NewV7(), Version: 3, Enabled: true,
		Name: "Tri des issues : étape 1", Description: "Tell the team <now> & answer",
		Graph: &workflowv1.Graph{
			Nodes: []*workflowv1.Node{
				{
					Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
					Params: params(t, map[string]any{"repository": "lea/secret-project"}),
				},
				{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
					Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_EQUALS, CompareTo: &empty,
				}},
				{
					Id: "tell", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
					Params: params(t, map[string]any{"message": "New issue: {{ trigger.title }}", "mention_here": true}),
				},
				{
					Id: "answer", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "github", ComponentId: "comment_issue",
					Params: params(t, map[string]any{"repository": "{{ trigger.repository }}", "issue_number": "{{ trigger.issue_number }}", "body": "Thanks"}),
				},
			},
			Edges: []*workflowv1.Edge{
				{From: "trigger", To: "c", Branch: workflowv1.Branch_BRANCH_NEXT},
				{From: "c", To: "tell", Branch: workflowv1.Branch_BRANCH_TRUE},
				{From: "tell", To: "answer", Branch: workflowv1.Branch_BRANCH_NEXT},
			},
		},
	}
}

func export(t *testing.T, w app.Workflow) portable.File {
	t.Helper()
	file, err := portable.New(&fakeWorkflows{stored: w}, &fakeServices{}).Export(context.Background(), w.UserID, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// The golden file is the format: when it changes, files already shared may stop
// being read (docs/en/server/area-file-format.md).
func TestAnExportedFileKeepsItsFormat(t *testing.T) {
	const golden = "testdata/triage.area.json"
	w := triage(t)
	file := export(t, w)
	if *update {
		if err := os.WriteFile(golden, file.Content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file.Content, want) {
		t.Errorf("the file differs from %s:\n%s", golden, file.Content)
	}
	if again := export(t, w); !bytes.Equal(again.Content, file.Content) {
		t.Error("the same version gives two different files")
	}
	if file.Name != "tri-des-issues-étape-1.area.json" {
		t.Errorf("name = %q", file.Name)
	}
}

func TestAnExportedFileNamesNoAccount(t *testing.T) {
	w := triage(t)
	content := string(export(t, w).Content)
	for _, private := range []string{"lea/secret-project", w.ID.String(), w.UserID.String(), w.VersionID.String()} {
		if strings.Contains(content, private) {
			t.Errorf("the file holds %q:\n%s", private, content)
		}
	}
	for _, kept := range []string{"{{ trigger.repository }}", "New issue: {{ trigger.title }}"} {
		if !strings.Contains(content, kept) {
			t.Errorf("the file lost %q:\n%s", kept, content)
		}
	}
}

// Nothing says whether the parameters of a component that left the catalogue are personal.
func TestAComponentThatLeftTheCatalogueKeepsNoValue(t *testing.T) {
	w := triage(t)
	w.Graph.Nodes[2].ComponentId = "old_message"
	if content := string(export(t, w).Content); strings.Contains(content, "New issue") {
		t.Errorf("the file holds a value that may be personal:\n%s", content)
	}
}

// A renamed parameter stays in the workflows saved before, with a value that
// nobody can call harmless any more.
func TestAParameterThatLeftTheCatalogueKeepsNoValue(t *testing.T) {
	w := triage(t)
	w.Graph.Nodes[2].Params = params(t, map[string]any{"message": "Hello", "old_webhook": "https://discord.example/tok"})
	content := string(export(t, w).Content)
	if strings.Contains(content, "discord.example") || !strings.Contains(content, `"param": "old_webhook"`) || !strings.Contains(content, "Hello") {
		t.Errorf("the undeclared parameter alone must be left out:\n%s", content)
	}
}

func TestATriggerKeepsItsOrdinaryParameters(t *testing.T) {
	w := triage(t)
	w.Graph.Nodes[0].Params = params(t, map[string]any{"repository": "lea/secret-project", "label": "urgent"})
	if content := string(export(t, w).Content); !strings.Contains(content, `"label": "urgent"`) || strings.Contains(content, "lea/secret-project") {
		t.Errorf("only the repository must be left out:\n%s", content)
	}
}

func TestNothingIsExportedWithoutTheCatalogue(t *testing.T) {
	w := triage(t)
	services := &fakeServices{err: apperr.New(apperr.ServerUnavailable, "down")}
	_, err := portable.New(&fakeWorkflows{stored: w}, services).Export(context.Background(), w.UserID, w.ID)
	if e, ok := errors.AsType[*apperr.Error](err); !ok || e.Code != apperr.ServerUnavailable {
		t.Errorf("error = %v, want server.unavailable", err)
	}
}

func TestFileNameIsSafe(t *testing.T) {
	for name, want := range map[string]string{
		"../../etc/hosts":             "etc-hosts.area.json",
		"\"a\"\r\nX: b":               "a-x-b.area.json",
		"***":                         "workflow.area.json",
		"हिन्दी":                      "हिन्दी.area.json",
		strings.Repeat("ab ", 30):     strings.Repeat("ab-", 19) + "ab.area.json",
		"Publication d’une release 2": "publication-d-une-release-2.area.json",
	} {
		w := triage(t)
		w.Name = name
		if got := export(t, w).Name; got != want {
			t.Errorf("%q: file name %q, want %q", name, got, want)
		}
	}
}
