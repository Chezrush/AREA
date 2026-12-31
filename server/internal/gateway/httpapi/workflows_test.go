package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/google/go-cmp/cmp"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const workflowID = "0198c0de-0000-7000-8000-00000000000a"

// fakeWorkflows records the last request and the user that came with it.
type fakeWorkflows struct {
	request proto.Message
	user    string
	err     error
	// graph is that of the workflow answered; nil answers storedGraph.
	graph *workflowv1.Graph
	// description is that of the workflow answered.
	description string
	// dependentsAsked counts the calls to ListDependents.
	dependentsAsked int
	// hangs makes ListDependents and DescribeVersions wait for the end of the request.
	hangs bool
	// versions gives the number of each version that DescribeVersions knows, on
	// the nodes of storedGraph. described records what each call asked for.
	versions    map[string]int32
	described   [][]string
	describer   string
	describeErr error
	// nodes are those of each version; nil answers storedNodes.
	nodes []*workflowv1.NodeDescription
	// found answers FindByName, which records the text.
	found    []string
	searched string
	blockers *workflowv1.Blockers
	// listed answers List; nil answers listAnswer.
	listed *workflowv1.ListResponse
}

func (f *fakeWorkflows) DescribeVersions(ctx context.Context, in *workflowv1.DescribeVersionsRequest, _ ...grpc.CallOption) (*workflowv1.DescribeVersionsResponse, error) {
	f.described, f.describer = append(f.described, in.GetVersionIds()), userOf(ctx)
	if f.hangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if f.describeErr != nil {
		return nil, f.describeErr
	}
	nodes := f.nodes
	if nodes == nil {
		nodes = storedNodes()
	}
	response := &workflowv1.DescribeVersionsResponse{}
	for _, id := range in.GetVersionIds() {
		if number, ok := f.versions[id]; ok {
			response.Versions = append(response.Versions, &workflowv1.VersionDescription{
				VersionId: id, WorkflowId: workflowID, WorkflowName: "a", Version: number, Nodes: nodes,
			})
		}
	}
	return response, nil
}

func (f *fakeWorkflows) FindByName(ctx context.Context, in *workflowv1.FindByNameRequest, _ ...grpc.CallOption) (*workflowv1.FindByNameResponse, error) {
	f.searched = in.GetText()
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.FindByNameResponse{WorkflowIds: f.found}, nil
}

func (f *fakeWorkflows) PrepareRun(ctx context.Context, in *workflowv1.PrepareRunRequest, _ ...grpc.CallOption) (*workflowv1.PrepareRunResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.PrepareRunResponse{WorkflowVersionId: oldVersion, TriggerNodeId: "t"}, nil
}

func (f *fakeWorkflows) record(ctx context.Context, in proto.Message) error {
	f.request, f.user = in, userOf(ctx)
	return f.err
}

func (f *fakeWorkflows) workflow() *workflowv1.Workflow {
	graph := f.graph
	if graph == nil {
		graph = storedGraph()
	}
	at := timestamppb.New(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	return &workflowv1.Workflow{Id: workflowID, Name: "a", Description: f.description, Enabled: true, Version: 2, VersionId: "current", Graph: graph, CreatedAt: at, UpdatedAt: at, Blockers: f.blockers}
}

func (f *fakeWorkflows) Create(ctx context.Context, in *workflowv1.CreateRequest, _ ...grpc.CallOption) (*workflowv1.CreateResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.CreateResponse{Workflow: f.workflow()}, nil
}

func (f *fakeWorkflows) Duplicate(ctx context.Context, in *workflowv1.DuplicateRequest, _ ...grpc.CallOption) (*workflowv1.DuplicateResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.DuplicateResponse{Workflow: f.workflow()}, nil
}

func (f *fakeWorkflows) Update(ctx context.Context, in *workflowv1.UpdateRequest, _ ...grpc.CallOption) (*workflowv1.UpdateResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.UpdateResponse{Workflow: f.workflow()}, nil
}

func (f *fakeWorkflows) Get(ctx context.Context, in *workflowv1.GetRequest, _ ...grpc.CallOption) (*workflowv1.GetResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.GetResponse{Workflow: f.workflow()}, nil
}

func (f *fakeWorkflows) List(ctx context.Context, in *workflowv1.ListRequest, _ ...grpc.CallOption) (*workflowv1.ListResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	if f.listed != nil {
		return f.listed, nil
	}
	return listAnswer(f.workflow()), nil
}

func (f *fakeWorkflows) ListDependents(ctx context.Context, in *workflowv1.ListDependentsRequest, _ ...grpc.CallOption) (*workflowv1.ListDependentsResponse, error) {
	f.dependentsAsked++
	if f.hangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.ListDependentsResponse{Providers: []*workflowv1.ProviderDependents{
		{ProviderId: "github", Total: 60, Workflows: []*workflowv1.Dependent{{WorkflowId: workflowID, Name: "Triage", Enabled: true}}},
	}}, nil
}

func (f *fakeWorkflows) PauseDependents(ctx context.Context, in *workflowv1.PauseDependentsRequest, _ ...grpc.CallOption) (*workflowv1.PauseDependentsResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.PauseDependentsResponse{WorkflowIds: []string{workflowID}}, nil
}

func (f *fakeWorkflows) Patch(ctx context.Context, in *workflowv1.PatchRequest, _ ...grpc.CallOption) (*workflowv1.PatchResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.PatchResponse{Workflow: f.workflow()}, nil
}

func (f *fakeWorkflows) Delete(ctx context.Context, in *workflowv1.DeleteRequest, _ ...grpc.CallOption) (*workflowv1.DeleteResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.DeleteResponse{}, nil
}

// storedGraph has every kind of node, branch and value. graphJSON is the same
// graph in the HTTP API.
func storedGraph() *workflowv1.Graph {
	params, err := structpb.NewStruct(map[string]any{"title": "{{ trigger.title }}", "count": 2, "silent": false})
	if err != nil {
		panic(err)
	}
	empty := ""
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue", Params: &structpb.Struct{}},
			{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_EQUALS, CompareTo: &empty,
			}},
			{Id: "d", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_EXISTS,
			}},
			{Id: "2", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send", Params: params},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "c", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "c", To: "d", Branch: workflowv1.Branch_BRANCH_TRUE},
			{From: "c", To: "2", Branch: workflowv1.Branch_BRANCH_FALSE},
		},
	}
}

// storedNodes describes the nodes of storedGraph.
func storedNodes() []*workflowv1.NodeDescription {
	return []*workflowv1.NodeDescription{
		{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue"},
		{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION},
		{Id: "d", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Branch: workflowv1.Branch_BRANCH_TRUE},
		{Id: "2", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send", Branch: workflowv1.Branch_BRANCH_FALSE},
	}
}

const graphJSON = `{"nodes":[
	{"id":"trigger","kind":"trigger","serviceId":"github","componentId":"new_issue","params":{}},
	{"id":"c","kind":"condition","condition":{"value":"{{ trigger.title }}","operator":"equals","compareTo":""}},
	{"id":"d","kind":"condition","condition":{"value":"{{ trigger.title }}","operator":"exists"}},
	{"id":"2","kind":"reaction","serviceId":"discord","componentId":"send","params":{"title":"{{ trigger.title }}","count":2,"silent":false}}
],"edges":[
	{"from":"trigger","to":"c","branch":"next"},
	{"from":"c","to":"d","branch":"true"},
	{"from":"c","to":"2","branch":"false"}
]}`

// signedInRequest is a GET with a live session.
func signedInRequest(t *testing.T, path string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer live")
	return req
}

// workflowsCall sends a request with a live session.
func workflowsCall(t *testing.T, workflows *fakeWorkflows, method, path, body string, headers ...string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer live")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second, workflows, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits()).
		WithFiles(fakeFiles{workflows}).WithTemplates(fakeTemplates{workflows})
	return serveRequest(t, loadContract(t), server, req)
}

func wantRequest(t *testing.T, workflows *fakeWorkflows, want proto.Message) {
	t.Helper()
	if diff := cmp.Diff(want, workflows.request, protocmp.Transform()); diff != "" {
		t.Errorf("request to workflow (-want +got):\n%s", diff)
	}
	if workflows.user != userOfLiveSession {
		t.Errorf("user = %q, want that of the session", workflows.user)
	}
}

// wantGraph checks that the graph of an HTTP workflow is graphJSON.
func wantGraph(t *testing.T, body []byte) {
	t.Helper()
	var got struct {
		ID    string `json:"id"`
		Graph any    `json:"graph"`
	}
	var want any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(graphJSON), &want); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got.Graph); diff != "" || got.ID != workflowID {
		t.Errorf("workflow %q, graph (-want +got):\n%s", got.ID, diff)
	}
}

func TestCreateWorkflow(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", `{"name":"a","graph":`+graphJSON+`}`, "Idempotency-Key", "key-1")
	if res.status != http.StatusCreated || res.header.Get("Location") != "workflows/"+workflowID {
		t.Fatalf("status %d, Location %q: %s", res.status, res.header.Get("Location"), res.body)
	}
	wantRequest(t, workflows, &workflowv1.CreateRequest{Name: "a", Graph: storedGraph(), IdempotencyKey: "key-1"})
	wantGraph(t, res.body)
}

func TestCreateWorkflowPausedWithADescription(t *testing.T) {
	workflows, off := &fakeWorkflows{description: "why"}, false
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", `{"name":"a","description":"why","enabled":false,"graph":`+graphJSON+`}`)
	if res.status != http.StatusCreated {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	wantRequest(t, workflows, &workflowv1.CreateRequest{Name: "a", Description: "why", Graph: storedGraph(), Enabled: &off})
	if got := descriptionOf(t, res); got != "why" {
		t.Errorf("description = %v", got)
	}
}

// descriptionOf is the description of the workflow answered, nil when it is omitted.
func descriptionOf(t *testing.T, res response) any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	return body["description"]
}

func TestAWorkflowWithoutDescriptionOmitsIt(t *testing.T) {
	res := workflowsCall(t, &fakeWorkflows{}, http.MethodGet, "/v1/workflows/"+workflowID, "")
	if got := descriptionOf(t, res); res.status != http.StatusOK || got != nil {
		t.Errorf("status %d, description %v", res.status, got)
	}
}

func TestAnInvalidPatchNeverReachesWorkflow(t *testing.T) {
	for body, want := range map[string]string{
		`{}`: " validation.required",
		`{"name":"` + strings.Repeat("a", 101) + `"}`: "/name validation.too_long",
		`{"name":""}`: "/name validation.required",
		`{"description":"` + strings.Repeat("a", 281) + `"}`: "/description validation.too_long",
		`{"enabled":null}`: "/enabled validation.invalid",
		`{"graph":{}}`:     "/graph validation.invalid",
	} {
		workflows := &fakeWorkflows{}
		res := workflowsCall(t, workflows, http.MethodPatch, "/v1/workflows/"+workflowID, body)
		if got := strings.Join(fieldErrors(t, res), ", "); got != want || workflows.request != nil {
			t.Errorf("%.40s: errors %q, want %q; sent %v", body, got, want, workflows.request)
		}
	}
}

func TestReadAndChangeAWorkflow(t *testing.T) {
	const path = "/v1/workflows/" + workflowID
	off, name, description := false, "b", "why"
	for _, tc := range []struct {
		method, body string
		want         proto.Message
	}{
		{http.MethodGet, "", &workflowv1.GetRequest{WorkflowId: workflowID}},
		{http.MethodPut, `{"name":"b","graph":` + graphJSON + `}`, &workflowv1.UpdateRequest{WorkflowId: workflowID, Name: "b", Graph: storedGraph()}},
		{
			http.MethodPut, `{"name":"b","description":"why","enabled":false,"graph":` + graphJSON + `}`,
			&workflowv1.UpdateRequest{WorkflowId: workflowID, Name: "b", Description: &description, Enabled: &off, Graph: storedGraph()},
		},
		{http.MethodPatch, `{"enabled":false}`, &workflowv1.PatchRequest{WorkflowId: workflowID, Enabled: &off}},
		{http.MethodPatch, `{"name":"b"}`, &workflowv1.PatchRequest{WorkflowId: workflowID, Name: &name}},
		{http.MethodPatch, `{"name":"b","description":"why"}`, &workflowv1.PatchRequest{WorkflowId: workflowID, Name: &name, Description: &description}},
	} {
		t.Run(tc.method, func(t *testing.T) {
			workflows := &fakeWorkflows{}
			res := workflowsCall(t, workflows, tc.method, path, tc.body)
			if res.status != http.StatusOK {
				t.Fatalf("status %d: %s", res.status, res.body)
			}
			wantRequest(t, workflows, tc.want)
			wantGraph(t, res.body)
		})
	}

	workflows := &fakeWorkflows{}
	if res := workflowsCall(t, workflows, http.MethodDelete, path, ""); res.status != http.StatusNoContent {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	wantRequest(t, workflows, &workflowv1.DeleteRequest{WorkflowId: workflowID})
}

func TestDuplicateWorkflow(t *testing.T) {
	workflows := &fakeWorkflows{}
	path := "/v1/workflows/0198c0de-0000-7000-8000-00000000000b/duplicate"
	res := workflowsCall(t, workflows, http.MethodPost, path, "", "Idempotency-Key", "key-1")
	if res.status != http.StatusCreated {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	base, err := url.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if location, err := base.Parse(res.header.Get("Location")); err != nil || location.Path != "/v1/workflows/"+workflowID {
		t.Errorf("Location %q leads to %v, %v", res.header.Get("Location"), location, err)
	}
	wantRequest(t, workflows, &workflowv1.DuplicateRequest{WorkflowId: "0198c0de-0000-7000-8000-00000000000b", IdempotencyKey: "key-1"})
	wantGraph(t, res.body)

	res = workflowsCall(t, &fakeWorkflows{}, http.MethodPost, path, "", "Idempotency-Key", "\xff")
	assertProblem(t, res, http.StatusBadRequest, "request.invalid")
}

// Another user's workflow, or none, is not found on every route that names one.
func TestUnknownWorkflowIsNotFound(t *testing.T) {
	notFound := apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowNotFound, "No such workflow."))
	for method, body := range map[string]string{
		http.MethodGet: "", http.MethodDelete: "", http.MethodPatch: `{"enabled":true}`,
		http.MethodPut: `{"name":"a","graph":` + graphJSON + `}`,
	} {
		res := workflowsCall(t, &fakeWorkflows{err: notFound}, method, "/v1/workflows/"+workflowID, body)
		assertProblem(t, res, http.StatusNotFound, "workflow.not_found")
	}
}

func TestEveryOperatorIsTranslatedBothWays(t *testing.T) {
	for number, name := range workflowv1.Operator_name {
		if number == 0 {
			continue
		}
		graph := storedGraph()
		graph.Nodes[1].Condition.Operator = workflowv1.Operator(number)
		operator := strings.ToLower(strings.TrimPrefix(name, "OPERATOR_"))
		body := `{"name":"a","graph":` + strings.Replace(graphJSON, `"equals"`, `"`+operator+`"`, 1) + `}`
		workflows := &fakeWorkflows{graph: graph}
		res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", body)
		if res.status != http.StatusCreated || !strings.Contains(string(res.body), `"operator":"`+operator+`"`) {
			t.Fatalf("%s: status %d: %s", operator, res.status, res.body)
		}
		wantRequest(t, workflows, &workflowv1.CreateRequest{Name: "a", Graph: graph})
	}
}

// refusedGraph is the error of workflow for a second condition.
func refusedGraph(t *testing.T) error {
	t.Helper()
	violations := []*workflowv1.Violation{
		{Field: "/graph/nodes/2", Code: "workflow.second_condition", Message: "A workflow has at most one condition.", NodeId: "d"},
		{Field: "/name", Code: "validation.invalid", Message: "The name holds a null character."},
	}
	st := status.Convert(apperr.ToGRPC("area.workflow", apperr.Invalid(
		apperr.Field{Pointer: "/graph/nodes/2", Code: apperr.WorkflowSecondCondition},
		apperr.Field{Pointer: "/name", Code: apperr.ValidationInvalid},
	)))
	st, err := st.WithDetails(&workflowv1.GraphViolations{Violations: violations})
	if err != nil {
		t.Fatal(err)
	}
	return st.Err()
}

func TestRefusedGraphNamesItsNode(t *testing.T) {
	body := `{"name":"a","graph":` + graphJSON + `}`
	for method, path := range map[string]string{http.MethodPost: "/v1/workflows", http.MethodPut: "/v1/workflows/" + workflowID} {
		res := workflowsCall(t, &fakeWorkflows{err: refusedGraph(t)}, method, path, body)
		assertProblem(t, res, http.StatusUnprocessableEntity, "request.validation_failed")
		var problem struct {
			Errors []map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(res.body, &problem); err != nil {
			t.Fatal(err)
		}
		want := []map[string]string{
			{"field": "/graph/nodes/2", "code": "workflow.second_condition", "message": "A workflow has at most one condition.", "nodeId": "d"},
			{"field": "/name", "code": "validation.invalid", "message": "The name holds a null character."},
		}
		if diff := cmp.Diff(want, problem.Errors); diff != "" {
			t.Errorf("%s errors (-want +got):\n%s", method, diff)
		}
	}
}

func TestWorkflowUnavailable(t *testing.T) {
	workflows := &fakeWorkflows{err: status.Error(codes.Unavailable, "down")}
	res := workflowsCall(t, workflows, http.MethodPatch, "/v1/workflows/"+workflowID, `{"enabled":true}`)
	assertProblem(t, res, http.StatusServiceUnavailable, "server.unavailable")
}

// A null character reaches workflow, which names the field; invalid UTF-8 is
// replaced by the JSON decoder and never breaks the call.
func TestOddStringsReachWorkflow(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", "{\"name\":\"a\\u0000\xff\",\"graph\":"+graphJSON+"}")
	if res.status != http.StatusCreated {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if got := workflows.request.(*workflowv1.CreateRequest).GetName(); got != "a\x00�" {
		t.Errorf("name = %q", got)
	}
}

func TestIdempotencyKeyThatIsNotUTF8IsRefusedOnCreation(t *testing.T) {
	res := workflowsCall(t, &fakeWorkflows{}, http.MethodPost, "/v1/workflows", `{"name":"a","graph":`+graphJSON+`}`, "Idempotency-Key", "\xff")
	assertProblem(t, res, http.StatusBadRequest, "request.invalid")
}
