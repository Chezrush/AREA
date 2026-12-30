package validation_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Chezrush/AREA/server/api"
	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

type fakeCatalog struct {
	response *connectorv1.GetCatalogResponse
	err      error
}

func (f fakeCatalog) GetCatalog(ctx context.Context, _ *connectorv1.GetCatalogRequest, _ ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error) {
	if _, bounded := ctx.Deadline(); !bounded {
		return nil, errors.New("the call has no deadline")
	}
	return f.response, f.err
}

func object(t *testing.T, values map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(values)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// text is the schema of a string parameter with one more keyword, if any.
func text(keyword string, value any) map[string]any {
	p := map[string]any{"type": "string"}
	if keyword != "" {
		p[keyword] = value
	}
	return p
}

// catalog has one service with one action and one reaction, whose parameters
// use every keyword of the schema subset.
func catalog(t *testing.T) *connectorv1.GetCatalogResponse {
	t.Helper()
	return &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{{
		Id: "mail",
		Actions: []*connectorv1.Action{{
			Id: "received",
			ParamsSchema: object(t, map[string]any{
				"type": "object", "required": []any{"folder"},
				"properties": map[string]any{"folder": text("minLength", 1), "max": map[string]any{"type": "integer"}},
			}),
			Outputs: map[string]connectorv1.OutputType{
				"subject": connectorv1.OutputType_OUTPUT_TYPE_STRING,
				"sender":  connectorv1.OutputType_OUTPUT_TYPE_STRING,
			},
		}},
		Reactions: []*connectorv1.Reaction{{
			Id: "send",
			ParamsSchema: object(t, map[string]any{
				"type": "object", "required": []any{"to"},
				"properties": map[string]any{
					"to":      text("format", "email"),
					"subject": text("maxLength", 5),
					"body":    text("", nil),
					"level":   text("enum", []any{"low", "high"}),
					"code":    text("pattern", "^[A-Z]+$"),
					"link":    text("format", "uri"),
					"ref":     text("format", "uuid"),
					"day":     text("format", "date"),
					"at":      text("format", "date-time"),
					"host":    text("format", "hostname"),
					"count":   map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
					"ratio":   map[string]any{"type": "number"},
					"urgent":  map[string]any{"type": "boolean"},
					"a/b~c":   text("", nil),
				},
			}),
			Outputs: map[string]connectorv1.OutputType{"message_id": connectorv1.OutputType_OUTPUT_TYPE_STRING},
		}},
	}}}
}

// trigger is a valid trigger, with the given parameters added.
func trigger(t *testing.T, extra ...map[string]any) *workflowv1.Node {
	t.Helper()
	params := map[string]any{"folder": "inbox"}
	for _, m := range extra {
		maps.Copy(params, m)
	}
	return &workflowv1.Node{
		Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER,
		ProviderId: "mail", ComponentId: "received",
		Params: object(t, params),
	}
}

// send is a valid reaction, with the given parameters added.
func send(t *testing.T, id string, extra ...map[string]any) *workflowv1.Node {
	t.Helper()
	params := map[string]any{"to": "ada@example.org"}
	for _, m := range extra {
		maps.Copy(params, m)
	}
	return &workflowv1.Node{
		Id: id, Kind: workflowv1.NodeKind_NODE_KIND_REACTION,
		ProviderId: "mail", ComponentId: "send", Params: object(t, params),
	}
}

func when(id, value string, operator workflowv1.Operator, compareTo ...string) *workflowv1.Node {
	c := &workflowv1.Condition{Value: value, Operator: operator}
	if len(compareTo) > 0 {
		c.CompareTo = &compareTo[0]
	}
	return &workflowv1.Node{Id: id, Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: c}
}

func exists(id string) *workflowv1.Node {
	return when(id, "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_EXISTS)
}

func edge(from, to string, branch workflowv1.Branch) *workflowv1.Edge {
	return &workflowv1.Edge{From: from, To: to, Branch: branch}
}

func next(from, to string) *workflowv1.Edge {
	return edge(from, to, workflowv1.Branch_BRANCH_NEXT)
}

func yes(from, to string) *workflowv1.Edge {
	return edge(from, to, workflowv1.Branch_BRANCH_TRUE)
}

func no(from, to string) *workflowv1.Edge {
	return edge(from, to, workflowv1.Branch_BRANCH_FALSE)
}

func graph(nodes []*workflowv1.Node, edges ...*workflowv1.Edge) *workflowv1.Graph {
	return &workflowv1.Graph{Nodes: nodes, Edges: edges}
}

// chain links the nodes one after the other.
func chain(nodes ...*workflowv1.Node) *workflowv1.Graph {
	g := &workflowv1.Graph{Nodes: nodes}
	for i := 1; i < len(nodes); i++ {
		g.Edges = append(g.Edges, next(nodes[i-1].GetId(), nodes[i].GetId()))
	}
	return g
}

type nodes = []*workflowv1.Node

// apiCodes reads the field codes that createWorkflow lists in the API contract.
func apiCodes(t *testing.T) map[string]bool {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{}
	description := doc.Paths.Value("/v1/workflows").Post.Description
	for _, m := range regexp.MustCompile("`((?:workflow|template)\\.[a-z_]+)`").FindAllStringSubmatch(description, -1) {
		codes[m[1]] = true
	}
	return codes
}

// validate runs the checks and returns each violation as "code field node". It
// also holds every violation to the API contract.
func validate(t *testing.T, g *workflowv1.Graph) []string {
	t.Helper()
	violations, err := validation.New(fakeCatalog{response: catalog(t)}, time.Second).Validate(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	listed := apiCodes(t)
	var got []string
	for _, v := range violations {
		code := v.GetCode()
		if !listed[code] && !strings.HasPrefix(code, "validation.") {
			t.Errorf("createWorkflow does not list the code %q", code)
		}
		if status := apperr.Code(code).HTTP(); status != 422 {
			t.Errorf("%s answers %d, not 422", code, status)
		}
		if id := v.GetNodeId(); id != "" && !regexp.MustCompile(`^[a-z0-9_]{1,32}$`).MatchString(id) {
			t.Errorf("%q is not a NodeId of the API", id)
		}
		if v.GetMessage() == "" || !strings.HasPrefix(v.GetField(), "/graph") {
			t.Errorf("incomplete violation: %v", v)
		}
		got = append(got, strings.TrimSpace(fmt.Sprintf("%s %s %s", code, v.GetField(), v.GetNodeId())))
	}
	return got
}

type testCase struct {
	name  string
	graph *workflowv1.Graph
	want  []string
}

func run(t *testing.T, cases []testCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, validate(t, tc.graph)); diff != "" {
				t.Errorf("violations (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidGraphs(t *testing.T) {
	allTypes := map[string]any{
		"subject": "héllo", "level": "high", "code": "ABC", "link": "https://example.org/x",
		"ref": "018f4a3e-7b1c-7000-8000-000000000001", "day": "2026-12-13",
		"at": "2026-12-13T10:00:00Z", "host": "anything goes", "count": 5, "ratio": 0.5,
		"urgent": false, "body": "",
	}
	references := map[string]any{
		"to":      "{{ trigger.sender }}",
		"subject": "{{trigger.subject}} and {{ node_1.message_id }}",
		"body":    "{{ node_trigger.subject }}",
		"level":   "{{ node_1.message_id }}",
	}
	run(t, []testCase{
		{name: "one action and one reaction", graph: chain(trigger(t), send(t, "1"))},
		{name: "five reactions", graph: chain(trigger(t), send(t, "1"), send(t, "2"), send(t, "3"), send(t, "4"), send(t, "5"))},
		{name: "every parameter type", graph: chain(trigger(t), send(t, "1", allTypes))},
		{name: "references to earlier nodes", graph: chain(trigger(t), send(t, "1"), send(t, "2", references))},
		{name: "two branches", graph: graph(
			nodes{trigger(t), send(t, "1"), when("c", "{{ node_1.message_id }}", workflowv1.Operator_OPERATOR_EQUALS, ""), send(t, "2", map[string]any{"body": "{{ node_1.message_id }}"}), send(t, "3")},
			next("trigger", "1"), next("1", "c"), yes("c", "2"), no("c", "3"))},
		{name: "empty false branch", graph: graph(nodes{trigger(t), exists("c"), send(t, "1")}, next("trigger", "c"), yes("c", "1"))},
		{name: "both branches empty", graph: chain(trigger(t), send(t, "1"), exists("c"))},
		{name: "order of nodes and edges is free", graph: graph(
			nodes{send(t, "2", map[string]any{"body": "{{ node_1.message_id }}"}), send(t, "1"), trigger(t)},
			next("1", "2"), next("trigger", "1"))},
		{name: "every comparison", graph: graph(
			nodes{trigger(t), when("c", "{{trigger.subject}}", workflowv1.Operator_OPERATOR_CONTAINS, "a"), send(t, "1")},
			next("trigger", "c"), no("c", "1"))},
		{name: "gt", graph: graph(nodes{trigger(t), when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_GT, "1"), send(t, "1")}, next("trigger", "c"), no("c", "1"))},
		{name: "lt", graph: graph(nodes{trigger(t), when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_LT, "1"), send(t, "1")}, next("trigger", "c"), no("c", "1"))},
	})
}

func TestStructure(t *testing.T) {
	trg := func() *workflowv1.Node { return trigger(t) }
	r := func(id string) *workflowv1.Node { return send(t, id) }
	named := func(n *workflowv1.Node, id string) *workflowv1.Node { n.Id = id; return n }
	conditionWithComponent := exists("c")
	conditionWithComponent.ProviderId, conditionWithComponent.ComponentId = "mail", "send"
	conditionWithComponent.Params = object(t, map[string]any{"to": "a"})
	reactionWithCondition := r("1")
	reactionWithCondition.Condition = &workflowv1.Condition{}
	unknownKind := r("2")
	unknownKind.Kind = workflowv1.NodeKind_NODE_KIND_UNSPECIFIED

	run(t, []testCase{
		{name: "empty graph", graph: &workflowv1.Graph{}, want: []string{
			"workflow.no_trigger /graph/nodes", "validation.required /graph/nodes",
		}},
		{name: "no reaction", graph: chain(trg()), want: []string{"validation.required /graph/nodes"}},
		{name: "no trigger", graph: chain(r("1"), r("2")), want: []string{"workflow.no_trigger /graph/nodes"}},
		{name: "second trigger", graph: chain(trg(), r("1"), named(trg(), "t2")), want: []string{
			"workflow.second_trigger /graph/nodes/2 t2",
		}},
		{name: "trigger with another id", graph: chain(named(trg(), "start"), r("1")), want: []string{
			"workflow.invalid_node_id /graph/nodes/0/id start",
		}},
		{name: "reaction named trigger", graph: chain(trg(), r("1"), r("trigger")), want: []string{
			"workflow.invalid_node_id /graph/nodes/2/id trigger", "workflow.invalid_edge /graph/edges/1/to trigger",
			"workflow.cycle /graph/edges/1 trigger",
		}},
		{name: "trigger id without a trigger", graph: chain(r("trigger")), want: []string{
			"workflow.invalid_node_id /graph/nodes/0/id trigger", "workflow.no_trigger /graph/nodes",
		}},
		{name: "duplicate id", graph: graph(nodes{trg(), r("1"), r("1")}, next("trigger", "1")), want: []string{
			"workflow.invalid_node_id /graph/nodes/2/id 1",
		}},
		{name: "malformed id", graph: chain(trg(), r("Not valid")), want: []string{"validation.format /graph/nodes/1/id"}},
		{name: "unknown kind", graph: chain(trg(), r("1"), unknownKind), want: []string{
			"validation.invalid /graph/nodes/2/kind 2",
		}},
		{name: "condition with a component", graph: chain(trg(), r("1"), conditionWithComponent), want: []string{
			"validation.invalid /graph/nodes/2/serviceId c", "validation.invalid /graph/nodes/2/componentId c",
			"validation.invalid /graph/nodes/2/params c",
		}},
		{name: "reaction with a condition", graph: chain(trg(), reactionWithCondition), want: []string{
			"validation.invalid /graph/nodes/1/condition 1",
		}},

		{name: "second condition", graph: graph(
			nodes{trg(), exists("a"), exists("b"), r("1")},
			next("trigger", "a"), yes("a", "b"), yes("b", "1")), want: []string{
			"workflow.second_condition /graph/nodes/2 b",
		}},
		{name: "nested condition listed first", graph: graph(
			nodes{exists("inner"), trg(), exists("outer"), r("1")},
			next("trigger", "outer"), no("outer", "inner"), yes("inner", "1")), want: []string{
			"workflow.second_condition /graph/nodes/0 inner",
		}},
		{name: "branches that merge", graph: graph(
			nodes{trg(), exists("c"), r("1"), r("2"), r("3")},
			next("trigger", "c"), yes("c", "1"), no("c", "2"), next("1", "3"), next("2", "3")), want: []string{
			"workflow.merge /graph/edges/4 3",
		}},
		{name: "both branches to one node", graph: graph(
			nodes{trg(), exists("c"), r("1")}, next("trigger", "c"), yes("c", "1"), no("c", "1")), want: []string{
			"workflow.merge /graph/edges/2 1",
		}},
		{name: "cycle", graph: graph(
			nodes{trg(), r("1"), r("2")}, next("trigger", "1"), next("1", "2"), next("2", "1")), want: []string{
			"workflow.merge /graph/edges/2 1", "workflow.cycle /graph/edges/2 1",
		}},
		{name: "self loop", graph: graph(
			nodes{trg(), r("1")}, next("trigger", "1"), next("1", "1")), want: []string{
			"workflow.merge /graph/edges/1 1", "workflow.cycle /graph/edges/1 1",
		}},
		{name: "cycle apart from the trigger", graph: graph(
			nodes{trg(), r("1"), r("2"), r("3")}, next("trigger", "1"), next("2", "3"), next("3", "2")), want: []string{
			"workflow.unreachable_node /graph/nodes/2 2", "workflow.unreachable_node /graph/nodes/3 3",
			"workflow.cycle /graph/edges/2 2",
		}},
		{name: "unreachable nodes keep their references", graph: graph(
			nodes{trg(), r("1"), r("2"), send(t, "3", map[string]any{"body": "{{ node_2.message_id }}"})},
			next("trigger", "1"), next("2", "3")), want: []string{
			"workflow.unreachable_node /graph/nodes/2 2", "workflow.unreachable_node /graph/nodes/3 3",
		}},
		{name: "two edges on next", graph: graph(
			nodes{trg(), r("1"), r("2")}, next("trigger", "1"), next("trigger", "2")), want: []string{
			"workflow.invalid_edge /graph/edges/1 trigger",
		}},
		{name: "two edges on true", graph: graph(
			nodes{trg(), exists("c"), r("1"), r("2")}, next("trigger", "c"), yes("c", "1"), yes("c", "2")), want: []string{
			"workflow.invalid_edge /graph/edges/2 c",
		}},
		{name: "same edge twice", graph: graph(
			nodes{trg(), r("1")}, next("trigger", "1"), next("trigger", "1")), want: []string{
			"workflow.invalid_edge /graph/edges/1 trigger",
		}},
		{name: "next out of a condition", graph: graph(
			nodes{trg(), exists("c"), r("1")}, next("trigger", "c"), next("c", "1")), want: []string{
			"workflow.invalid_edge /graph/edges/1/branch c",
		}},
		{name: "true out of a reaction", graph: graph(
			nodes{trg(), r("1"), r("2")}, next("trigger", "1"), yes("1", "2")), want: []string{
			"workflow.invalid_edge /graph/edges/1/branch 1",
		}},
		{name: "no branch", graph: graph(
			nodes{trg(), r("1")}, edge("trigger", "1", workflowv1.Branch_BRANCH_UNSPECIFIED)), want: []string{
			"workflow.invalid_edge /graph/edges/0/branch trigger",
		}},
		{name: "unknown ends", graph: graph(
			nodes{trg(), r("1")}, next("trigger", "1"), next("x", "y")), want: []string{
			"workflow.invalid_edge /graph/edges/1/from", "workflow.invalid_edge /graph/edges/1/to",
		}},
		{name: "unknown end of an edge of a known node", graph: graph(
			nodes{trg(), r("1")}, next("trigger", "1"), next("1", "x"), next("y", "1")), want: []string{
			"workflow.invalid_edge /graph/edges/1/to 1", "workflow.invalid_edge /graph/edges/2/from 1",
		}},
		{name: "edge into the trigger", graph: graph(
			nodes{trg(), r("1")}, next("trigger", "1"), next("1", "trigger")), want: []string{
			"workflow.invalid_edge /graph/edges/1/to trigger", "workflow.cycle /graph/edges/1 trigger",
		}},
	})
}

func TestComponentsAndParameters(t *testing.T) {
	component := func(kind workflowv1.NodeKind, provider, id string) *workflowv1.Node {
		return &workflowv1.Node{Id: "1", Kind: kind, ProviderId: provider, ComponentId: id}
	}
	reaction := workflowv1.NodeKind_NODE_KIND_REACTION
	with := func(params map[string]any) *workflowv1.Graph { return chain(trigger(t), send(t, "1", params)) }
	one := func(name, param string, value any) testCase {
		return testCase{name: name, graph: with(map[string]any{param: value}), want: []string{
			"workflow.invalid_param /graph/nodes/1/params/" + param + " 1",
		}}
	}
	bare := send(t, "1")
	bare.Params = nil
	badTrigger := trigger(t)
	badTrigger.Params = object(t, map[string]any{"folder": "{{ trigger.subject }}", "max": "{{ trigger.subject }}"})
	// NewStruct refuses nothing here: these numbers come from a gRPC caller.
	notFinite := send(t, "1")
	notFinite.Params.Fields["ratio"] = structpb.NewNumberValue(math.Inf(1))

	run(t, []testCase{
		{name: "unknown service", graph: chain(trigger(t), component(reaction, "nope", "send")), want: []string{
			"workflow.unknown_component /graph/nodes/1/serviceId 1",
		}},
		{name: "unknown reaction", graph: chain(trigger(t), component(reaction, "mail", "nope")), want: []string{
			"workflow.unknown_component /graph/nodes/1/componentId 1",
		}},
		{name: "action used as a reaction", graph: chain(trigger(t), component(reaction, "mail", "received")), want: []string{
			"workflow.unknown_component /graph/nodes/1/componentId 1",
		}},
		{name: "no service and no component", graph: chain(trigger(t), component(reaction, "", "")), want: []string{
			"validation.required /graph/nodes/1/serviceId 1", "validation.required /graph/nodes/1/componentId 1",
		}},
		{name: "required parameter missing", graph: chain(trigger(t), bare), want: []string{
			"workflow.invalid_param /graph/nodes/1/params/to 1",
		}},
		{name: "unknown parameters, in order, escaped", graph: with(map[string]any{"z": 1, "y/~": 1, "a/b~c": 1}), want: []string{
			"workflow.invalid_param /graph/nodes/1/params/a~1b~0c 1", "workflow.invalid_param /graph/nodes/1/params/y~1~0 1",
			"workflow.invalid_param /graph/nodes/1/params/z 1",
		}},
		one("number for a string", "body", 1),
		one("boolean for a string", "body", true),
		one("null", "body", nil),
		one("list", "body", []any{"a"}),
		one("string for an integer", "count", "2"),
		one("reference for an integer", "count", "{{ trigger.subject }}"),
		one("fraction for an integer", "count", 1.5),
		{name: "integer too large to be exact", graph: chain(trigger(t, map[string]any{"max": 1e300}), send(t, "1")), want: []string{
			"workflow.invalid_param /graph/nodes/0/params/max trigger",
		}},
		one("below the minimum", "count", 0),
		one("above the maximum", "count", 6),
		one("not in the enum", "level", "medium"),
		one("longer than the maximum, in characters", "subject", "héllo!"),
		one("pattern", "code", "abc"),
		one("email", "to", "nobody"),
		one("uri", "link", "/relative"),
		one("uuid", "ref", "1234"),
		one("date", "day", "13/12/2026"),
		one("date-time", "at", "2026-12-13"),
		{name: "infinite number", graph: chain(trigger(t), notFinite), want: []string{
			"workflow.invalid_param /graph/nodes/1/params/ratio 1",
		}},
		{name: "null character", graph: with(map[string]any{"body": "a\x00b"}), want: []string{
			"validation.invalid /graph/nodes/1/params/body 1",
		}},
		{name: "malformed reference", graph: with(map[string]any{"body": "{{ trigger.subject"}), want: []string{
			"template.syntax /graph/nodes/1/params/body 1",
		}},
		{name: "nothing is evaluated", graph: with(map[string]any{"body": "{{ printf 1 }}"}), want: []string{
			"template.syntax /graph/nodes/1/params/body 1",
		}},
		{name: "reference in the trigger", graph: chain(badTrigger, send(t, "1")), want: []string{
			"workflow.invalid_reference /graph/nodes/0/params/folder trigger",
			"workflow.invalid_param /graph/nodes/0/params/max trigger",
		}},
	})
}

func TestReferencesAndConditions(t *testing.T) {
	body := func(reference string) map[string]any { return map[string]any{"body": reference} }
	refused := func(name, reference string) testCase {
		return testCase{
			name:  name,
			graph: chain(trigger(t), send(t, "1", body(reference)), send(t, "2")),
			want:  []string{"workflow.invalid_reference /graph/nodes/1/params/body 1"},
		}
	}
	condition := func(c *workflowv1.Node) *workflowv1.Graph {
		return graph(nodes{trigger(t), c, send(t, "1")}, next("trigger", "c"), yes("c", "1"))
	}
	value := func(name, v, code string) testCase {
		return testCase{name: name, graph: condition(when("c", v, workflowv1.Operator_OPERATOR_EXISTS)), want: []string{
			code + " /graph/nodes/1/condition/value c",
		}}
	}
	unknown := send(t, "1")
	unknown.ComponentId = "nope"
	noCondition := exists("c")
	noCondition.Condition = nil

	run(t, []testCase{
		refused("undeclared key of the trigger", "{{ trigger.body }}"),
		refused("undeclared key of a node", "{{ trigger.subject }} {{ node_1.file_id }}"),
		refused("its own key", "{{ node_1.message_id }}"),
		refused("a later node", "{{ node_2.message_id }}"),
		refused("an unknown node", "{{ node_9.message_id }}"),
		{name: "a node of the other branch", graph: graph(
			nodes{trigger(t), exists("c"), send(t, "1"), send(t, "2", body("{{ node_1.message_id }}"))},
			next("trigger", "c"), yes("c", "1"), no("c", "2")), want: []string{
			"workflow.invalid_reference /graph/nodes/3/params/body 2",
		}},
		{name: "a condition publishes nothing", graph: graph(
			nodes{trigger(t), exists("c"), send(t, "1", body("{{ node_c.result }}"))},
			next("trigger", "c"), yes("c", "1")), want: []string{
			"workflow.invalid_reference /graph/nodes/2/params/body 1",
		}},
		{name: "a node not linked yet may refer to the trigger", graph: graph(
			nodes{trigger(t), send(t, "1"), send(t, "2", body("{{ trigger.subject }}")), exists("c"), send(t, "3", body("{{ trigger.body }}"))},
			next("trigger", "1")), want: []string{
			"workflow.unreachable_node /graph/nodes/2 2", "workflow.unreachable_node /graph/nodes/3 c",
			"workflow.unreachable_node /graph/nodes/4 3", "workflow.invalid_reference /graph/nodes/4/params/body 3",
		}},
		{name: "no trigger to refer to", graph: chain(send(t, "1", body("{{ trigger.subject }}"))), want: []string{
			"workflow.no_trigger /graph/nodes", "workflow.invalid_reference /graph/nodes/0/params/body 1",
		}},
		{name: "keys of an unknown component are not guessed", graph: chain(trigger(t), unknown, send(t, "2", body("{{ node_1.anything }}"))), want: []string{
			"workflow.unknown_component /graph/nodes/1/componentId 1",
		}},

		{name: "condition without its condition", graph: condition(noCondition), want: []string{
			"validation.required /graph/nodes/1/condition c",
		}},
		value("no value", "", "validation.required"),
		value("literal value", "urgent", "workflow.invalid_reference"),
		value("two references", "{{ trigger.subject }}{{ trigger.sender }}", "workflow.invalid_reference"),
		value("text before", "a {{ trigger.subject }}", "workflow.invalid_reference"),
		value("text after", "{{ trigger.subject }} }}", "workflow.invalid_reference"),
		value("malformed value", "{{ trigger.subject", "template.syntax"),
		value("undeclared key in a condition", "{{ trigger.body }}", "workflow.invalid_reference"),
		{name: "no operator known", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_UNSPECIFIED)), want: []string{
			"validation.invalid /graph/nodes/1/condition/operator c",
		}},
		{name: "nothing to compare to", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_EQUALS)), want: []string{
			"validation.required /graph/nodes/1/condition/compareTo c",
		}},
		{name: "not equals", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_NOT_EQUALS, "false"))},
		{name: "not equals to nothing", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_NOT_EQUALS)), want: []string{
			"validation.required /graph/nodes/1/condition/compareTo c",
		}},
		{name: "is empty", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_IS_EMPTY))},
		{name: "is empty with a literal", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_IS_EMPTY, "")), want: []string{
			"validation.invalid /graph/nodes/1/condition/compareTo c",
		}},
		{name: "exists with a literal", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_EXISTS, "")), want: []string{
			"validation.invalid /graph/nodes/1/condition/compareTo c",
		}},
		{name: "null character in the literal", graph: condition(when("c", "{{ trigger.subject }}", workflowv1.Operator_OPERATOR_EQUALS, "\x00")), want: []string{
			"validation.invalid /graph/nodes/1/condition/compareTo c",
		}},
	})
}

func TestGraphSizeIsBounded(t *testing.T) {
	line := func(n int) *workflowv1.Graph {
		all := nodes{trigger(t)}
		for i := 1; i < n; i++ {
			all = append(all, send(t, fmt.Sprint(i)))
		}
		return chain(all...)
	}
	body := func(value string) *workflowv1.Graph {
		return chain(trigger(t), send(t, "1", map[string]any{"body": value}))
	}
	const reference = "{{ trigger.subject }}"
	run(t, []testCase{
		{name: "100 nodes", graph: line(validation.MaxNodes)},
		{name: "101 nodes", graph: line(validation.MaxNodes + 1), want: []string{"validation.too_long /graph/nodes"}},
		{name: "nearly 256 KiB", graph: body(strings.Repeat("x", validation.MaxGraphBytes-1024))},
		{name: "over 256 KiB", graph: body(strings.Repeat("x", validation.MaxGraphBytes)), want: []string{"validation.too_long /graph"}},
		{name: "50 references", graph: body(strings.Repeat(reference, 50))},
		{name: "51 references", graph: body(strings.Repeat(reference, 51)), want: []string{
			"validation.too_long /graph/nodes/1/params/body 1",
		}},
	})
}

func TestViolationsAreBounded(t *testing.T) {
	params := map[string]any{}
	for i := range 3 * validation.MaxViolations {
		params[fmt.Sprintf("p%03d", i)] = 1
	}
	if got := validate(t, chain(trigger(t), send(t, "1", params))); len(got) != validation.MaxViolations {
		t.Errorf("%d violations, want %d", len(got), validation.MaxViolations)
	}
}

func TestCatalogueUnavailable(t *testing.T) {
	cause := errors.New("connection refused")
	_, err := validation.New(fakeCatalog{err: cause}, time.Second).Validate(context.Background(), chain(trigger(t), send(t, "1")))
	if got := apperr.From(err).Code; got != apperr.ServerUnavailable || !errors.Is(err, cause) {
		t.Errorf("error %v, want server.unavailable caused by the catalogue", err)
	}
}

// A pattern that cannot be read refuses every value instead of letting it pass.
func TestUnreadablePattern(t *testing.T) {
	broken := catalog(t)
	broken.Providers[0].Reactions[0].ParamsSchema = object(t, map[string]any{
		"type": "object", "properties": map[string]any{"to": text("pattern", "(")},
	})
	violations, err := validation.New(fakeCatalog{response: broken}, time.Second).Validate(context.Background(), chain(trigger(t), send(t, "1")))
	if err != nil || len(violations) != 1 || violations[0].GetField() != "/graph/nodes/1/params/to" {
		t.Errorf("violations = %v, error = %v", violations, err)
	}
}

// A schema that cannot be read is a fault of the server, not of the user.
func TestUnreadableSchema(t *testing.T) {
	broken := catalog(t)
	broken.Providers[0].Reactions[0].ParamsSchema = object(t, map[string]any{"properties": "none"})
	_, err := validation.New(fakeCatalog{response: broken}, time.Second).Validate(context.Background(), chain(trigger(t), send(t, "1")))
	if got := apperr.From(err).Code; got != apperr.ServerInternal {
		t.Errorf("error %v, want server.internal", err)
	}
}
