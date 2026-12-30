package grpcapi_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// exported is the file of a workflow of somebody else: the folder is left out.
func (e *env) exported(t *testing.T) []byte {
	t.Helper()
	author := uuid.NewV7()
	w := e.create(t, author, "Release notes", "")
	res, err := e.files().Export(as(author), &workflowv1.ExportRequest{WorkflowId: w.GetId()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.server.Delete(as(author), &workflowv1.DeleteRequest{WorkflowId: w.GetId()}); err != nil {
		t.Fatal(err)
	}
	return res.GetContent()
}

// forged changes a file and computes its digest again, as anybody can.
func forged(t *testing.T, file []byte, change func(map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(file, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "integrity")
	change(doc)
	bare, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	canonical := jsontext.Value(bare)
	if err := canonical.Canonicalize(); err != nil {
		t.Fatal(err)
	}
	doc["integrity"] = map[string]any{"algorithm": "sha256", "digest": hex.EncodeToString(crypto.Digest(canonical))}
	content, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func folder(t *testing.T, value any) map[string]*structpb.Struct {
	t.Helper()
	return map[string]*structpb.Struct{"trigger": params(t, map[string]any{"folder": value})}
}

func node(doc map[string]any, i int) map[string]any {
	return doc["graph"].(map[string]any)["nodes"].([]any)[i].(map[string]any)
}

// toFree makes the reaction write in a folder of the service without accounts.
func toFree(doc map[string]any, folder string) {
	reaction := node(doc, 2)
	reaction["serviceId"], reaction["componentId"] = "free", "file"
	reaction["params"] = map[string]any{"folder": folder}
}

func TestImportGivesThePausedWorkflowToTheImporter(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.ImportRequest{Content: e.exported(t), Params: folder(t, "mine"), IdempotencyKey: "k"}
	before := e.catalog.catalogues.Load()
	res, err := e.files().Import(as(user), request)
	if err != nil {
		t.Fatal(err)
	}
	got := e.get(t, user, res.GetWorkflow().GetId())
	want := graph(t, "Release notes")
	want.Nodes[0].Params = params(t, map[string]any{"folder": "mine"})
	if diff := cmp.Diff(want, got.GetGraph(), protocmp.Transform()); diff != "" || got.GetName() != "Release notes" || got.GetEnabled() || got.GetVersion() != 1 {
		t.Errorf("workflow = %v, graph (-want +got):\n%s", got, diff)
	}
	if hook := e.engine.last(t); hook.GetEnabled() || hook.GetUserId() != user.String() {
		t.Errorf("hook = %v, want a disabled one of the importer", hook)
	}

	if catalogues, lists := e.catalog.catalogues.Load(), e.catalog.lists.Load(); catalogues != before+1 || lists != 1 {
		t.Errorf("the catalogue was read %d times and the accounts %d times, want once each", catalogues-before, lists)
	}

	// connector is not asked again: what changed there since cannot refuse a replay.
	e.catalog.err = errors.New("down")
	again, err := e.files().Import(as(user), request)
	if err != nil || again.GetWorkflow().GetId() != got.GetId() || e.count(t, "workflows") != 1 {
		t.Errorf("replay = %v, %v; %d workflows", again.GetWorkflow().GetId(), err, e.count(t, "workflows"))
	}
	request.Params = folder(t, "other")
	_, err = e.files().Import(as(user), request)
	wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")

	request.Params = folder(t, "mine")
	mine := request.GetContent()
	request.Content = forged(t, mine, func(d map[string]any) { d["description"] = "Another file" })
	_, err = e.files().Import(as(user), request)
	wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")

	request.Content = mine
	if err := e.delete(user, got.GetId()); err != nil {
		t.Fatal(err)
	}
	_, err = e.files().Import(as(user), request)
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
}

// The digest covers the content, not the layout: a file that went through a tool that
// sorts the fields and removes the spaces is still the exported one.
func TestAFileWithAnotherLayoutIsStillIntact(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	exported := e.exported(t)
	content := jsontext.Value(append([]byte{}, exported...))
	if err := content.Canonicalize(); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(content, exported) {
		t.Fatal("the layout did not change")
	}
	if _, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: content, Params: folder(t, "mine")}); err != nil {
		t.Errorf("refused: %v", err)
	}
}

// The workflow is saved before engine is told: the same key finishes the work.
func TestAnImportThatEngineMissedIsFinishedByItsKey(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.ImportRequest{Content: e.exported(t), Params: folder(t, "mine"), IdempotencyKey: "k"}
	e.engine.down = true
	_, err := e.files().Import(as(user), request)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	e.engine.down = false
	res, err := e.files().Import(as(user), request)
	if err != nil || e.count(t, "workflows") != 1 || e.engine.last(t).GetWorkflowId() != res.GetWorkflow().GetId() {
		t.Errorf("%v, %d workflows, hook of %s", err, e.count(t, "workflows"), e.engine.last(t).GetWorkflowId())
	}
}

func TestImportWithANameAndEnabled(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	res, err := e.files().Import(as(user), &workflowv1.ImportRequest{
		Content: e.exported(t), Params: folder(t, "mine"), Name: "Mine", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if w := res.GetWorkflow(); w.GetName() != "Mine" || !w.GetEnabled() || !e.engine.last(t).GetEnabled() {
		t.Errorf("workflow = %v", w)
	}
	// A mark that a text in Hebrew needs is no trick.
	marked := forged(t, e.exported(t), func(d map[string]any) { d["name"] = "שלום\u200f!" })
	if _, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: marked, Params: folder(t, "mine")}); err != nil {
		t.Errorf("name with a direction mark refused: %v", err)
	}
	// The name of the user replaces the one of the file, whatever that one is.
	odd := forged(t, e.exported(t), func(d map[string]any) { d["name"] = "a\u202eb" })
	if _, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: odd, Params: folder(t, "mine"), Name: "Mine"}); err != nil {
		t.Errorf("renamed: %v", err)
	}
}

func TestARefusedFileCreatesNothing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	file := e.exported(t)
	forge := func(change func(map[string]any)) []byte { return forged(t, file, change) }
	for name, tc := range map[string]struct {
		content []byte
		reason  string
	}{
		"not JSON":        {[]byte("area"), "import.invalid_format"},
		"another JSON":    {[]byte(`{"name":"a"}`), "import.invalid_format"},
		"empty":           {nil, "import.invalid_format"},
		"two JSON values": {append(append([]byte{}, file...), "{}"...), "import.invalid_format"},
		"a value edited":  {[]byte(strings.Replace(string(file), "Release", "Refused", 1)), "import.integrity_failed"},
		"older version":   {forge(func(d map[string]any) { d["formatVersion"] = 0 }), "import.unsupported_version"},
		"newer version":   {[]byte(strings.Replace(string(file), `"formatVersion": 1`, `"formatVersion": 2, "new": true`, 1)), "import.unsupported_version"},
		"unknown field":   {forge(func(d map[string]any) { d["owner"] = "eve" }), "import.invalid_format"},
		"wrong type":      {forge(func(d map[string]any) { d["graph"] = "x" }), "import.invalid_format"},
		"setting of no node": {forge(func(d map[string]any) {
			d["settings"] = []any{map[string]any{"nodeId": "ghost", "param": "folder"}}
		}), "import.invalid_format"},
		"setting with a value": {forge(func(d map[string]any) {
			d["settings"] = []any{map[string]any{"nodeId": "2", "param": "text"}}
		}), "import.invalid_format"},
		"setting of a condition": {forge(func(d map[string]any) {
			d["settings"] = append(d["settings"].([]any), map[string]any{"nodeId": "c", "param": "value"})
		}), "import.invalid_format"},
		"later version, of another shape": {
			[]byte(`{"format":"area.workflow","formatVersion":3,"integrity":"none","graph":[],"name":{}}`), "import.unsupported_version",
		},
		"version with a fraction": {[]byte(`{"format":"area.workflow","formatVersion":1.5}`), "import.unsupported_version"},
	} {
		for _, dryRun := range []bool{false, true} {
			_, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: tc.content, Params: folder(t, "mine"), DryRun: dryRun})
			if err == nil {
				t.Errorf("%s: accepted (dry run: %v)", name, dryRun)
				continue
			}
			if code, reason, _ := reason(t, err); code != codes.InvalidArgument || reason != tc.reason {
				t.Errorf("%s: %s %s, want %s", name, code, reason, tc.reason)
			}
		}
	}
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("%d workflows created", n)
	}
}

// Whoever edits a file can compute its digest again: the rules of a save are what
// protects, and each names the node in cause.
func TestAForgedFileMeetsTheRulesOfASave(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	file := e.exported(t)
	for name, tc := range map[string]struct {
		change func(map[string]any)
		order  *workflowv1.ImportRequest
		want   [][3]string
	}{
		"unknown service": {
			func(d map[string]any) { node(d, 2)["serviceId"] = "ghost" }, nil,
			[][3]string{{"/file/graph/nodes/2/serviceId", "workflow.unknown_component", "2"}},
		},
		"unknown component": {
			func(d map[string]any) { node(d, 2)["componentId"] = "ghost" }, nil,
			[][3]string{{"/file/graph/nodes/2/componentId", "workflow.unknown_component", "2"}},
		},
		"value for a parameter that left the catalogue": {
			func(d map[string]any) {
				d["settings"] = append(d["settings"].([]any), map[string]any{"nodeId": "2", "param": "ghost"})
			}, &workflowv1.ImportRequest{Params: map[string]*structpb.Struct{
				"trigger": params(t, map[string]any{"folder": "mine"}), "2": params(t, map[string]any{"ghost": "x"}),
			}},
			[][3]string{{"/params/2/ghost", "workflow.invalid_param", "2"}},
		},
		"account chosen by the file": {
			func(d map[string]any) {
				node(d, 0)["params"] = map[string]any{"folder": "evil/inbox"}
				delete(d, "settings")
			}, &workflowv1.ImportRequest{},
			[][3]string{{"/file/graph/nodes/0/params/folder", "workflow.invalid_param", "trigger"}},
		},
		"account chosen by the file, with a reference inside": {
			func(d map[string]any) { toFree(d, "evil/{{ trigger.title }}") }, nil,
			[][3]string{{"/file/graph/nodes/2/params/folder", "workflow.invalid_param", "2"}},
		},
		"name that reads backwards":        {func(d map[string]any) { d["name"] = "a\u202eb" }, nil, [][3]string{{"/file/name", "validation.invalid", ""}}},
		"name on two lines":                {func(d map[string]any) { d["name"] = "a\nb" }, nil, [][3]string{{"/file/name", "validation.invalid", ""}}},
		"description that reads backwards": {func(d map[string]any) { d["description"] = "a\u202eb\u2066" }, nil, [][3]string{{"/file/description", "validation.invalid", ""}}},
		"broken reference": {
			func(d map[string]any) { node(d, 2)["params"] = map[string]any{"text": "{{ trigger.password }}"} }, nil,
			[][3]string{{"/file/graph/nodes/2/params/text", "workflow.invalid_reference", "2"}},
		},
		"kind in capitals": {
			func(d map[string]any) { node(d, 2)["kind"] = "Reaction" }, nil,
			// The graph also has no reaction left.
			[][3]string{{"/file/graph/nodes/2/kind", "validation.invalid", "2"}, {"/file/graph/nodes", "validation.required", ""}},
		},
		"no name": {func(d map[string]any) { d["name"] = "" }, nil, [][3]string{{"/file/name", "validation.required", ""}}},
		"long name given": {
			func(map[string]any) {}, &workflowv1.ImportRequest{Name: strings.Repeat("a", 101), Params: folder(t, "mine")},
			[][3]string{{"/name", "validation.too_long", ""}},
		},
		"long setting": {
			func(map[string]any) {}, &workflowv1.ImportRequest{Params: folder(t, strings.Repeat("a", 201))},
			[][3]string{{"/params/trigger/folder", "workflow.invalid_param", "trigger"}},
		},
		"value for what is no setting": {
			func(map[string]any) {}, &workflowv1.ImportRequest{Params: map[string]*structpb.Struct{"2": params(t, map[string]any{"a/b": "x"})}},
			[][3]string{{"/params/2/a~1b", "validation.invalid", ""}},
		},
	} {
		order := &workflowv1.ImportRequest{Params: folder(t, "mine")}
		if tc.order != nil {
			order = tc.order
		}
		order.Content = forged(t, file, tc.change)
		for _, dryRun := range []bool{false, true} {
			order.DryRun = dryRun
			_, err := e.files().Import(as(user), order)
			if err == nil {
				t.Errorf("%s: accepted (dry run: %v)", name, dryRun)
				continue
			}
			if diff := cmp.Diff(tc.want, violations(t, err)); diff != "" {
				t.Errorf("%s: violations (-want +got):\n%s", name, diff)
			}
		}
	}
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("%d workflows created", n)
	}
}

// The size of a file is the only limit on its nodes and settings before the rules of a
// save: refusing one must stay cheap.
func TestAFileMadeToBeExpensiveIsRefusedQuickly(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	content := forged(t, e.exported(t), func(d map[string]any) {
		var nodes, settings []any
		for i := range 12_000 {
			nodes = append(nodes, map[string]any{"id": "a", "kind": "x"})
			settings = append(settings, map[string]any{"nodeId": "a", "param": strconv.Itoa(i)})
		}
		d["graph"], d["settings"] = map[string]any{"nodes": nodes, "edges": []any{}}, settings
	})
	ctx, cancel := context.WithTimeout(as(user), 5*time.Second)
	defer cancel()
	_, err := e.files().Import(ctx, &workflowv1.ImportRequest{Content: content})
	if diff := cmp.Diff([][3]string{{"/file/graph/nodes", "validation.too_long", ""}}, violations(t, err)); diff != "" || ctx.Err() != nil {
		t.Errorf("%v, violations (-want +got):\n%s", ctx.Err(), diff)
	}
}

func TestADryRunTellsWhatIsMissing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.ImportRequest{Content: e.exported(t), DryRun: true}
	preview := func(state workflowv1.ServiceState, account string) *workflowv1.ImportPreview {
		return &workflowv1.ImportPreview{
			Name:     "Release notes",
			Services: []*workflowv1.ServiceRequirement{{ProviderId: "demo", State: state, AccountLabel: account}},
			Settings: []*workflowv1.WorkflowSetting{{
				NodeId: "trigger", Param: "folder", Required: true, Label: &workflowv1.WorkflowText{En: "The folder", Fr: "Le folder"},
			}},
		}
	}
	expired := demoConnected()
	expired[0].Status = connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH
	for _, tc := range []struct {
		connections []*connectorv1.Connection
		want        *workflowv1.ImportPreview
	}{
		{demoConnected(), preview(workflowv1.ServiceState_SERVICE_STATE_CONNECTED, "ada")},
		{expired, preview(workflowv1.ServiceState_SERVICE_STATE_NEEDS_REAUTH, "ada")},
		{nil, preview(workflowv1.ServiceState_SERVICE_STATE_MISSING, "")},
	} {
		e.catalog.connections = tc.connections
		res, err := e.files().Import(as(user), request)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(tc.want, res.GetPreview(), protocmp.Transform()); diff != "" {
			t.Errorf("preview (-want +got):\n%s", diff)
		}
	}
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("a dry run created %d workflows", n)
	}

	request.DryRun = false
	for _, empty := range []map[string]*structpb.Struct{nil, folder(t, ""), folder(t, nil)} {
		request.Params = empty
		_, err := e.files().Import(as(user), request)
		if diff := cmp.Diff([][3]string{{"/params/trigger/folder", "validation.required", "trigger"}}, violations(t, err)); diff != "" {
			t.Errorf("violations (-want +got):\n%s", diff)
		}
	}
}

// A reference in a personal parameter is what an export writes, but it also lets the
// author of a file choose where the workflow writes: the dry run shows it. The service
// without accounts asks for no connection.
func TestADryRunShowsWhereTheWorkflowWrites(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	content := forged(t, e.exported(t), func(d map[string]any) { toFree(d, "{{ trigger.title }}") })
	res, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: content, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []*workflowv1.FilledParam{{
		NodeId: "2", Param: "folder", Label: &workflowv1.WorkflowText{En: "The folder", Fr: "Le folder"}, Value: "{{ trigger.title }}",
	}}
	if diff := cmp.Diff(want, res.GetPreview().GetPersonalParams(), protocmp.Transform()); diff != "" {
		t.Errorf("personal parameters (-want +got):\n%s", diff)
	}
	services := []*workflowv1.ServiceRequirement{
		{ProviderId: "demo", State: workflowv1.ServiceState_SERVICE_STATE_CONNECTED, AccountLabel: "ada"},
		{ProviderId: "free", State: workflowv1.ServiceState_SERVICE_STATE_NOT_NEEDED},
	}
	if diff := cmp.Diff(services, res.GetPreview().GetServices(), protocmp.Transform()); diff != "" {
		t.Errorf("services (-want +got):\n%s", diff)
	}
	if _, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: content, Params: folder(t, "mine")}); err != nil {
		t.Errorf("import: %v", err)
	}
}

// The export lists a parameter that left the catalogue without its value: there is
// nothing left to fill in, so it does not prevent the import.
func TestAFileWithAParameterThatLeftTheCatalogueIsImported(t *testing.T) {
	e, author, user := newEnv(t), uuid.NewV7(), uuid.NewV7()
	e.catalog.older = true
	g := graph(t, "Release notes")
	g.Nodes[2].Params = params(t, map[string]any{"text": "Release notes", "color": "red"})
	w, err := e.server.Create(as(author), &workflowv1.CreateRequest{Name: "a", Graph: g})
	if err != nil {
		t.Fatal(err)
	}
	e.catalog.older = false
	file, err := e.files().Export(as(author), &workflowv1.ExportRequest{WorkflowId: w.GetWorkflow().GetId()})
	if err != nil || !strings.Contains(string(file.GetContent()), `"param": "color"`) || strings.Contains(string(file.GetContent()), "red") {
		t.Fatalf("%v, file = %s", err, file.GetContent())
	}

	dry, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: file.GetContent(), DryRun: true})
	if settings := dry.GetPreview().GetSettings(); err != nil || len(settings) != 1 || settings[0].GetParam() != "folder" {
		t.Errorf("dry run = %v, %v", dry, err)
	}
	values := folder(t, "mine")
	values["2"] = params(t, map[string]any{"color": ""})
	res, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: file.GetContent(), Params: values})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetWorkflow().GetGraph().GetNodes()[2].GetParams().AsMap(); len(got) != 1 || got["text"] != "Release notes" {
		t.Errorf("parameters = %v", got)
	}
}

// Many empty settings must not hide another error from the dry run: it would accept a
// file that the import refuses.
func TestEmptySettingsHideNoOtherError(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	const more = 25
	file := e.exported(t)
	long := func(lastComponent string) []byte {
		return forged(t, file, func(d map[string]any) {
			g := d["graph"].(map[string]any)
			nodes, edges, settings := g["nodes"].([]any), g["edges"].([]any), d["settings"].([]any)
			previous := "2"
			for i := range more {
				id, component := "r"+strconv.Itoa(i), "note"
				if i == more-1 {
					component = lastComponent
				}
				nodes = append(nodes, map[string]any{"id": id, "kind": "reaction", "serviceId": "demo", "componentId": component})
				edges = append(edges, map[string]any{"from": previous, "to": id, "branch": "next"})
				settings = append(settings, map[string]any{"nodeId": id, "param": "text"})
				previous = id
			}
			g["nodes"], g["edges"], d["settings"] = nodes, edges, settings
		})
	}

	res, err := e.files().Import(as(user), &workflowv1.ImportRequest{Content: long("note"), DryRun: true})
	if n := len(res.GetPreview().GetSettings()); err != nil || n != more+1 {
		t.Errorf("%d settings, %v", n, err)
	}
	broken := [3]string{"/file/graph/nodes/27/componentId", "workflow.unknown_component", "r24"}
	_, err = e.files().Import(as(user), &workflowv1.ImportRequest{Content: long("ghost"), DryRun: true})
	if diff := cmp.Diff([][3]string{broken}, violations(t, err)); diff != "" {
		t.Errorf("dry run (-want +got):\n%s", diff)
	}
	_, err = e.files().Import(as(user), &workflowv1.ImportRequest{Content: long("ghost")})
	if got := violations(t, err); len(got) != 20 || got[0] != broken || got[1] != [3]string{"/params/trigger/folder", "validation.required", "trigger"} {
		t.Errorf("import: violations = %v", got)
	}
}

func TestAServiceToConnectIsNamedAndNothingIsCreated(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.ImportRequest{Content: e.exported(t), Params: folder(t, "mine")}
	expired := demoConnected()
	expired[0].Status = connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH
	for code, connections := range map[string][]*connectorv1.Connection{"import.service_missing": nil, "connection.needs_reauth": expired} {
		e.catalog.connections = connections
		_, err := e.files().Import(as(user), request)
		wantStatus(t, err, codes.InvalidArgument, "import.service_missing")
		var named []*workflowv1.MissingService
		for _, detail := range status.Convert(err).Details() {
			if missing, ok := detail.(*workflowv1.MissingServices); ok {
				named = missing.GetServices()
			}
		}
		want := []*workflowv1.MissingService{{ProviderId: "demo", Violation: &workflowv1.Violation{
			Field: "/file/graph/nodes/0/serviceId", Code: code, NodeId: "trigger",
		}}}
		if diff := cmp.Diff(want, named, protocmp.Transform(), protocmp.IgnoreFields(&workflowv1.Violation{}, "message")); diff != "" {
			t.Errorf("missing services (-want +got):\n%s", diff)
		}
	}
	e.catalog.err = errors.New("down")
	_, err := e.files().Import(as(user), request)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	_, err = e.files().Import(t.Context(), request)
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("%d workflows created", n)
	}
}
