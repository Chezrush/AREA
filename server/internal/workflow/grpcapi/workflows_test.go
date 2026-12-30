package grpcapi_test

// The workflow methods, over the real use cases, validation and PostgreSQL
// store. connector and engine are fakes.

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	"github.com/Chezrush/AREA/server/internal/workflow/store"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

type fakeCatalog struct {
	err error
	// withoutReactions removes the reactions of the service.
	withoutReactions bool
	// during runs once, while the catalogue is being read.
	during func()
	// connections are those of whoever asks; the account of demo by default.
	connections []*connectorv1.Connection
	// older gives the reaction note a parameter that left the catalogue since.
	older bool
	// catalogues and lists count the calls.
	catalogues, lists atomic.Int32
}

func (f *fakeCatalog) ListConnections(context.Context, *connectorv1.ListConnectionsRequest, ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error) {
	f.lists.Add(1)
	return &connectorv1.ListConnectionsResponse{Connections: f.connections}, f.err
}

func (f *fakeCatalog) GetCatalog(context.Context, *connectorv1.GetCatalogRequest, ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error) {
	if during := f.during; during != nil {
		f.during = nil
		during()
	}
	f.catalogues.Add(1)
	if f.err != nil {
		return nil, f.err
	}
	schema := func(name string) *structpb.Struct {
		property := map[string]any{"type": "string", "label": map[string]any{"en": "The " + name, "fr": "Le " + name}}
		if name == "folder" { // it belongs to an account
			property["personal"], property["maxLength"] = true, 200
		}
		properties := map[string]any{name: property}
		if name == "text" && f.older {
			properties["color"] = map[string]any{"type": "string"}
		}
		s, err := structpb.NewStruct(map[string]any{"type": "object", "properties": properties, "required": []any{name}})
		if err != nil {
			panic(err)
		}
		return s
	}
	catalog := &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{{
		Id: "demo",
		Actions: []*connectorv1.Action{{
			Id: "new_item", ParamsSchema: schema("folder"),
			Outputs: map[string]connectorv1.OutputType{"title": connectorv1.OutputType_OUTPUT_TYPE_STRING},
		}},
		Reactions: []*connectorv1.Reaction{{Id: "note", ParamsSchema: schema("text")}},
	}, {
		Id: "former", Reactions: []*connectorv1.Reaction{{Id: "note", ParamsSchema: schema("text")}},
	}, {
		Id:        "lamp",
		Reactions: []*connectorv1.Reaction{{Id: "blink", ParamsSchema: schema("color")}},
	}, {
		// Anyone uses it, without an account.
		Id: "free", AuthType: connectorv1.AuthType_AUTH_TYPE_NONE,
		Reactions: []*connectorv1.Reaction{{Id: "file", ParamsSchema: schema("folder")}},
	}}}
	if f.withoutReactions {
		catalog.Providers[0].Reactions = nil
	}
	return catalog, nil
}

// fakeEngine records the hooks it receives, and can be unreachable.
type fakeEngine struct {
	mu    sync.Mutex
	hooks []*enginev1.SetHookRequest
	down  bool
	// runs answers LatestRuns, which records its requests.
	runs        map[string]*enginev1.LatestRun
	runsDown    bool
	runRequests []*enginev1.LatestRunsRequest
	// during runs while a hook is being received.
	during func(*enginev1.SetHookRequest)
}

func (f *fakeEngine) SetHook(ctx context.Context, in *enginev1.SetHookRequest, _ ...grpc.CallOption) (*enginev1.SetHookResponse, error) {
	if _, bounded := ctx.Deadline(); !bounded || ctx.Err() != nil {
		return nil, errors.New("SetHook needs a live context with a deadline")
	}
	if f.during != nil {
		f.during(in)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return nil, status.Error(codes.Unavailable, "down")
	}
	f.hooks = append(f.hooks, in)
	return &enginev1.SetHookResponse{Applied: true}, nil
}

func (f *fakeEngine) last(t *testing.T) *enginev1.SetHookRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.hooks) == 0 {
		t.Fatal("no hook was sent")
	}
	return f.hooks[len(f.hooks)-1]
}

type env struct {
	server   *grpcapi.Server
	service  *app.Service
	engine   *fakeEngine
	accounts *fakeAccounts
	catalog  *fakeCatalog
	pool     *pgxpool.Pool
	store    *store.Store
	clock    *clock.Fake
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := pgtest.NewURL(t)
	logger := slog.New(slog.DiscardHandler)
	if err := migrate.Up(context.Background(), url, migrations.FS, logger); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{
		engine: &fakeEngine{}, accounts: &fakeAccounts{}, catalog: &fakeCatalog{connections: demoConnected()}, pool: pool, store: store.New(pool),
		clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 123456789, time.UTC)),
	}
	validator := validation.New(e.catalog, time.Second)
	e.service = app.New(e.store, validator, e.engine, e.accounts, e.clock, app.Timeouts{Connector: time.Second, Engine: time.Second})
	e.server = grpcapi.New(e.service, validator, logger)
	return e
}

func demoConnected() []*connectorv1.Connection {
	return []*connectorv1.Connection{{ProviderId: "demo", Status: connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED, AccountLabel: "ada"}}
}

func (e *env) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func as(user uuid.UUID) context.Context {
	return authtoken.WithUser(context.Background(), user.String())
}

func params(t *testing.T, values map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(values)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// graph is a trigger, a condition and, on its true branch, one reaction with
// that text.
func graph(t *testing.T, text string) *workflowv1.Graph {
	t.Helper()
	empty := ""
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "demo", ComponentId: "new_item", Params: params(t, map[string]any{"folder": "in"})},
			{Id: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_EQUALS, CompareTo: &empty,
			}},
			{Id: "2", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "demo", ComponentId: "note", Params: params(t, map[string]any{"text": text})},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "c", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "c", To: "2", Branch: workflowv1.Branch_BRANCH_TRUE},
		},
	}
}

// nested has a second condition, on a branch of the first.
func nested(t *testing.T) *workflowv1.Graph {
	t.Helper()
	g := graph(t, "x")
	g.Nodes = append(g.Nodes, &workflowv1.Node{Id: "d", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
		Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_EXISTS,
	}})
	g.Edges = append(g.Edges, &workflowv1.Edge{From: "c", To: "d", Branch: workflowv1.Branch_BRANCH_FALSE})
	return g
}

func (e *env) create(t *testing.T, user uuid.UUID, name, key string) *workflowv1.Workflow {
	t.Helper()
	res, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: name, Graph: graph(t, name), IdempotencyKey: key})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return res.GetWorkflow()
}

func (e *env) get(t *testing.T, user uuid.UUID, id string) *workflowv1.Workflow {
	t.Helper()
	res, err := e.server.Get(as(user), &workflowv1.GetRequest{WorkflowId: id})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return res.GetWorkflow()
}

func (e *env) version(user uuid.UUID, id string) (*workflowv1.WorkflowVersion, error) {
	// No token: engine reads versions in the background.
	res, err := e.server.GetVersion(context.Background(), &workflowv1.GetVersionRequest{UserId: user.String(), VersionId: id})
	return res.GetVersion(), err
}

func (e *env) setEnabled(user uuid.UUID, id string, enabled bool) (*workflowv1.Workflow, error) {
	res, err := e.server.SetEnabled(as(user), &workflowv1.SetEnabledRequest{WorkflowId: id, Enabled: enabled})
	return res.GetWorkflow(), err
}

func (e *env) patch(user uuid.UUID, change *workflowv1.PatchRequest) (*workflowv1.Workflow, error) {
	res, err := e.server.Patch(as(user), change)
	return res.GetWorkflow(), err
}

func (e *env) delete(user uuid.UUID, id string) error {
	_, err := e.server.Delete(as(user), &workflowv1.DeleteRequest{WorkflowId: id})
	return err
}

func wantStatus(t *testing.T, err error, code codes.Code, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want %s %s", code, want)
	}
	if got, gotReason, _ := reason(t, err); got != code || gotReason != want {
		t.Errorf("error = %s %s, want %s %s", got, gotReason, code, want)
	}
}

func wantHook(t *testing.T, got *enginev1.SetHookRequest, user uuid.UUID, w *workflowv1.Workflow, revision int64, enabled bool) {
	t.Helper()
	want := &enginev1.SetHookRequest{
		WorkflowId: w.GetId(), Revision: revision, UserId: user.String(), WorkflowVersionId: w.GetVersionId(),
		Enabled: enabled, TriggerNodeId: "trigger", ProviderId: "demo", TriggerId: "new_item",
		Params: params(t, map[string]any{"folder": "in"}),
	}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("hook (-want +got):\n%s", diff)
	}
}

func TestEachSaveCreatesAVersionThatNeverChanges(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "first", "")
	if created.GetVersion() != 1 || !created.GetEnabled() || created.GetName() != "first" {
		t.Fatalf("created = %v", created)
	}
	wantHook(t, e.engine.last(t), user, created, 1, true)
	if diff := cmp.Diff(created, e.get(t, user, created.GetId()), protocmp.Transform()); diff != "" {
		t.Errorf("read back (-created +got):\n%s", diff)
	}

	e.clock.Advance(time.Hour)
	res, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: created.GetId(), Name: "second", Graph: graph(t, "second")})
	if err != nil {
		t.Fatal(err)
	}
	updated := res.GetWorkflow()
	if updated.GetVersion() != 2 || updated.GetVersionId() == created.GetVersionId() || updated.GetName() != "second" ||
		!proto.Equal(updated.GetCreatedAt(), created.GetCreatedAt()) || proto.Equal(updated.GetUpdatedAt(), created.GetUpdatedAt()) {
		t.Fatalf("updated = %v", updated)
	}
	wantHook(t, e.engine.last(t), user, updated, 2, true)

	for number, saved := range map[int32]*workflowv1.Workflow{1: created, 2: updated} {
		version, err := e.version(user, saved.GetVersionId())
		if err != nil {
			t.Fatal(err)
		}
		if version.GetVersion() != number || version.GetWorkflowId() != created.GetId() {
			t.Errorf("version = %v", version)
		}
		if diff := cmp.Diff(saved.GetGraph(), version.GetGraph(), protocmp.Transform()); diff != "" {
			t.Errorf("graph of version %d (-saved +got):\n%s", number, diff)
		}
	}
}

func TestEnablingAndDisablingCreateNoVersion(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "a", "")
	for i, enabled := range []bool{false, false, true} {
		got, err := e.setEnabled(user, created.GetId(), enabled)
		if err != nil {
			t.Fatal(err)
		}
		if got.GetEnabled() != enabled || got.GetVersion() != 1 || got.GetVersionId() != created.GetVersionId() {
			t.Errorf("after SetEnabled(%t) = %v", enabled, got)
		}
		wantHook(t, e.engine.last(t), user, created, int64(i)+2, enabled)
	}
	if n := e.count(t, "workflow_versions"); n != 1 {
		t.Errorf("%d versions, want 1", n)
	}
}

func TestAWorkflowIsCreatedPausedWithADescription(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	off, on := false, true
	request := &workflowv1.CreateRequest{
		Name: "a", Description: "Tell the team", Graph: graph(t, "a"), Enabled: &off, IdempotencyKey: "key-1",
	}
	res, err := e.server.Create(as(user), request)
	if err != nil {
		t.Fatal(err)
	}
	created := res.GetWorkflow()
	if created.GetEnabled() || created.GetDescription() != "Tell the team" || created.GetVersion() != 1 {
		t.Fatalf("created = %v", created)
	}
	wantHook(t, e.engine.last(t), user, created, 1, false)
	if diff := cmp.Diff(created, e.get(t, user, created.GetId()), protocmp.Transform()); diff != "" {
		t.Errorf("read back (-created +got):\n%s", diff)
	}
	res, err = e.server.Create(as(user), request)
	if diff := cmp.Diff(created, res.GetWorkflow(), protocmp.Transform()); diff != "" || err != nil {
		t.Errorf("replay: %v (-created +got):\n%s", err, diff)
	}
	for _, hook := range e.engine.hooks {
		if hook.GetEnabled() {
			t.Errorf("a paused workflow was sent enabled: %v", hook)
		}
	}

	// Another state or description is another request, and so is asking for the state or not.
	for _, other := range []*workflowv1.CreateRequest{
		{Name: "a", Description: "Tell the team", Graph: graph(t, "a"), IdempotencyKey: "key-1"},
		{Name: "a", Graph: graph(t, "a"), Enabled: &off, IdempotencyKey: "key-1"},
	} {
		_, err = e.server.Create(as(user), other)
		wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")
	}
	e.create(t, user, "b", "key-2")
	_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: "b", Graph: graph(t, "b"), Enabled: &on, IdempotencyKey: "key-2"})
	wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")
}

// The keys stored before the description and the state existed must still match
// their request, so a creation without them keeps its digest.
func TestACreationKeepsTheDigestOfTheKeysAlreadyStored(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	e.create(t, user, "a", "key-1")

	before, err := proto.MarshalOptions{Deterministic: true}.Marshal(&workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a")})
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err := e.pool.QueryRow(t.Context(), "SELECT request_digest FROM idempotency_keys WHERE user_id = $1", user).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, crypto.Digest(before)) {
		t.Error("the digest changed: a creation retried across the deployment would be refused")
	}
}

func TestPatchChangesOnlyTheFieldsGiven(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	want := e.create(t, user, "a", "")
	hooks := len(e.engine.hooks)
	name, description, none := "renamed", "Tell the team", ""

	// Neither the name nor the description concerns engine, which may be unreachable.
	e.engine.down = true
	for _, step := range []struct {
		change *workflowv1.PatchRequest
		apply  func(*workflowv1.Workflow)
	}{
		{&workflowv1.PatchRequest{Name: &name}, func(w *workflowv1.Workflow) { w.Name = name }},
		{&workflowv1.PatchRequest{Description: &description}, func(w *workflowv1.Workflow) { w.Description = description }},
		{&workflowv1.PatchRequest{Description: &none}, func(w *workflowv1.Workflow) { w.Description = "" }},
	} {
		e.clock.Advance(time.Hour)
		step.change.WorkflowId = want.GetId()
		got, err := e.patch(user, step.change)
		if err != nil {
			t.Fatal(err)
		}
		if !got.GetUpdatedAt().AsTime().After(want.GetUpdatedAt().AsTime()) {
			t.Errorf("updated at %v after %v", got.GetUpdatedAt().AsTime(), step.change)
		}
		step.apply(want)
		want.UpdatedAt = got.GetUpdatedAt()
		for from, w := range map[string]*workflowv1.Workflow{"answered": got, "stored": e.get(t, user, want.GetId())} {
			if diff := cmp.Diff(want, w, protocmp.Transform()); diff != "" {
				t.Errorf("%s after %v (-want +got):\n%s", from, step.change, diff)
			}
		}
	}
	e.engine.down = false
	if n := e.count(t, "workflow_versions"); n != 1 || len(e.engine.hooks) != hooks {
		t.Errorf("%d versions, %d hooks sent", n, len(e.engine.hooks)-hooks)
	}

	// The next state sent is not taken for an old one.
	off := false
	got, err := e.patch(user, &workflowv1.PatchRequest{WorkflowId: want.GetId(), Name: &name, Enabled: &off})
	if err != nil || got.GetEnabled() {
		t.Fatalf("paused = %v, %v", got, err)
	}
	wantHook(t, e.engine.last(t), user, want, 2, false)
}

func TestARefusedPatchChangesNothing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "a", "")
	text := func(s string) *string { return &s }
	for name, tc := range map[string]struct {
		change *workflowv1.PatchRequest
		want   [][3]string
	}{
		"nothing":    {&workflowv1.PatchRequest{}, [][3]string{{"", "validation.required", ""}}},
		"empty name": {&workflowv1.PatchRequest{Name: text("")}, [][3]string{{"/name", "validation.required", ""}}},
		"both too long": {
			&workflowv1.PatchRequest{Name: text(strings.Repeat("é", 101)), Description: text(strings.Repeat("é", 281))},
			[][3]string{{"/name", "validation.too_long", ""}, {"/description", "validation.too_long", ""}},
		},
		"line break": {&workflowv1.PatchRequest{Name: text("b"), Description: text("a\nb")}, [][3]string{{"/description", "validation.invalid", ""}}},
	} {
		tc.change.WorkflowId = created.GetId()
		_, err := e.patch(user, tc.change)
		if diff := cmp.Diff(tc.want, violations(t, err)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
	if diff := cmp.Diff(created, e.get(t, user, created.GetId()), protocmp.Transform()); diff != "" {
		t.Errorf("after refused patches (-before +after):\n%s", diff)
	}
	name := "mine"
	_, err := e.patch(uuid.NewV7(), &workflowv1.PatchRequest{WorkflowId: created.GetId(), Name: &name})
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
}

// The clients that know neither the description nor the state of a save must not erase them.
func TestUpdateKeepsTheFieldsLeftOut(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	off, on, description, none := false, true, "Tell the team", ""
	res, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: "a", Description: description, Graph: graph(t, "a"), Enabled: &off})
	if err != nil {
		t.Fatal(err)
	}
	id := res.GetWorkflow().GetId()
	for i, step := range []struct {
		request     *workflowv1.UpdateRequest
		description string
		enabled     bool
	}{
		{&workflowv1.UpdateRequest{Name: "b"}, description, false},
		{&workflowv1.UpdateRequest{Name: "c", Enabled: &on}, description, true},
		{&workflowv1.UpdateRequest{Name: "d", Description: &none}, "", true},
	} {
		step.request.WorkflowId, step.request.Graph = id, graph(t, step.request.GetName())
		res, err := e.server.Update(as(user), step.request)
		if err != nil {
			t.Fatal(err)
		}
		got := res.GetWorkflow()
		if got.GetName() != step.request.GetName() || got.GetDescription() != step.description || got.GetEnabled() != step.enabled ||
			got.GetVersion() != int32(i)+2 {
			t.Errorf("after %v: %v", step.request, got)
		}
		wantHook(t, e.engine.last(t), user, got, int64(i)+2, step.enabled)
	}
	long := strings.Repeat("é", 281)
	_, err = e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: id, Name: "e", Description: &long, Graph: graph(t, "e")})
	if diff := cmp.Diff([][3]string{{"/description", "validation.too_long", ""}}, violations(t, err)); diff != "" {
		t.Errorf("violations (-want +got):\n%s", diff)
	}
}

func TestDeleteDisablesTheHookThenRemovesEverything(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "a", "")
	if err := e.delete(user, created.GetId()); err != nil {
		t.Fatal(err)
	}
	wantHook(t, e.engine.last(t), user, created, 2, false)
	_, err := e.server.Get(as(user), &workflowv1.GetRequest{WorkflowId: created.GetId()})
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	_, err = e.version(user, created.GetVersionId())
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	if n := e.count(t, "workflow_versions"); n != 0 {
		t.Errorf("%d versions left", n)
	}
	wantStatus(t, e.delete(user, created.GetId()), codes.NotFound, "workflow.not_found")
}

func TestAnotherUsersWorkflowIsNotFound(t *testing.T) {
	e, owner, other := newEnv(t), uuid.NewV7(), uuid.NewV7()
	created := e.create(t, owner, "a", "")
	hooks := len(e.engine.hooks)

	_, err := e.server.Get(as(other), &workflowv1.GetRequest{WorkflowId: created.GetId()})
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	// A refused graph tells nothing either: the owner is checked first.
	for _, g := range []*workflowv1.Graph{graph(t, "x"), nested(t)} {
		_, err = e.server.Update(as(other), &workflowv1.UpdateRequest{WorkflowId: created.GetId(), Name: "mine", Graph: g})
		wantStatus(t, err, codes.NotFound, "workflow.not_found")
	}
	_, err = e.setEnabled(other, created.GetId(), false)
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	wantStatus(t, e.delete(other, created.GetId()), codes.NotFound, "workflow.not_found")
	_, err = e.version(other, created.GetVersionId())
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	list, err := e.server.List(as(other), &workflowv1.ListRequest{})
	if err != nil || len(list.GetWorkflows()) != 0 {
		t.Errorf("list of another user = %v, %v", list, err)
	}

	if diff := cmp.Diff(created, e.get(t, owner, created.GetId()), protocmp.Transform()); diff != "" || len(e.engine.hooks) != hooks {
		t.Errorf("%d hooks sent for another user, workflow (-before +after):\n%s", len(e.engine.hooks)-hooks, diff)
	}
}

func TestMethodsNeedAUserAndValidArguments(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	id := uuid.NewV7().String()
	_, err := e.server.Create(context.Background(), &workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a")})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	_, err = e.server.Get(context.Background(), &workflowv1.GetRequest{WorkflowId: id})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	_, err = e.server.List(context.Background(), &workflowv1.ListRequest{})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")

	_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: "a"})
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	_, err = e.server.Get(as(user), &workflowv1.GetRequest{WorkflowId: "one"})
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	_, err = e.version(user, "one")
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	// The last one is well formed, with a time that PostgreSQL cannot hold.
	forged := base64.RawURLEncoding.EncodeToString(append([]byte{0x80}, make([]byte, 23)...))
	for _, req := range []*workflowv1.ListRequest{{Limit: 101}, {Limit: -1}, {Cursor: "not a cursor"}, {Cursor: forged}} {
		_, err = e.server.List(as(user), req)
		wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	}
}

// violations gives the field, code and node of each violation of a refusal.
func violations(t *testing.T, err error) [][3]string {
	t.Helper()
	wantStatus(t, err, codes.InvalidArgument, "request.validation_failed")
	return entries(err)
}

// entries are the field, the code and the node of each violation of err.
func entries(err error) [][3]string {
	var got [][3]string
	for _, detail := range status.Convert(err).Details() {
		if d, ok := detail.(*workflowv1.GraphViolations); ok {
			for _, v := range d.GetViolations() {
				got = append(got, [3]string{v.GetField(), v.GetCode(), v.GetNodeId()})
			}
		}
	}
	return got
}

func TestARefusedSaveNamesTheNodeAndStoresNothing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	second := [3]string{"/graph/nodes/3", "workflow.second_condition", "d"}

	_, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: "a", Graph: nested(t)})
	if diff := cmp.Diff([][3]string{second}, violations(t, err)); diff != "" {
		t.Errorf("violations (-want +got):\n%s", diff)
	}
	for name, code := range map[string]string{
		"": "validation.required", strings.Repeat("é", 101): "validation.too_long", "a\x00b": "validation.invalid",
	} {
		_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: name, Graph: nested(t), IdempotencyKey: "k"})
		if diff := cmp.Diff([][3]string{{"/name", code, ""}, second}, violations(t, err)); diff != "" {
			t.Errorf("name %q (-want +got):\n%s", name, diff)
		}
	}
	if n, keys := e.count(t, "workflows"), e.count(t, "idempotency_keys"); n != 0 || keys != 0 || len(e.engine.hooks) != 0 {
		t.Errorf("%d workflows, %d keys, %d hooks after refusals", n, keys, len(e.engine.hooks))
	}

	created := e.create(t, user, strings.Repeat("é", 100), "")
	_, err = e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: created.GetId(), Name: "b", Graph: nested(t)})
	violations(t, err)
	if diff := cmp.Diff(created, e.get(t, user, created.GetId()), protocmp.Transform()); diff != "" {
		t.Errorf("after a refused update (-before +after):\n%s", diff)
	}

	e.catalog.err = status.Error(codes.Unavailable, "down")
	_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a")})
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
}

// When engine cannot be told, the call fails, the change stays saved and
// repeating the request sends it.
func TestAChangeIsNotLostWhenEngineIsUnreachable(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a"), IdempotencyKey: "key-1"}

	e.engine.down = true
	_, err := e.server.Create(as(user), request)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	_, err = e.server.Create(as(user), request)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	if n := e.count(t, "workflows"); n != 1 {
		t.Fatalf("%d workflows, want the one saved", n)
	}
	e.engine.down = false
	res, err := e.server.Create(as(user), request)
	if err != nil {
		t.Fatal(err)
	}
	created := res.GetWorkflow()
	wantHook(t, e.engine.last(t), user, created, 1, true)

	e.engine.down = true
	_, err = e.setEnabled(user, created.GetId(), false)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	if e.get(t, user, created.GetId()).GetEnabled() {
		t.Error("the change was not saved")
	}
	e.engine.down = false
	if _, err := e.setEnabled(user, created.GetId(), false); err != nil {
		t.Fatal(err)
	}
	wantHook(t, e.engine.last(t), user, created, 3, false)

	e.engine.down = true
	update := &workflowv1.UpdateRequest{WorkflowId: created.GetId(), Name: "b", Graph: graph(t, "b")}
	_, err = e.server.Update(as(user), update)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
	wantStatus(t, e.delete(user, created.GetId()), codes.Unavailable, "server.unavailable")
	if got := e.get(t, user, created.GetId()); got.GetName() != "b" || got.GetEnabled() {
		t.Errorf("after a failed update and delete = %v", got)
	}
	e.engine.down = false
	if err := e.delete(user, created.GetId()); err != nil {
		t.Fatal(err)
	}
	if hook := e.engine.last(t); hook.GetEnabled() || hook.GetRevision() != 6 {
		t.Errorf("last hook = %v", hook)
	}
}

func TestDeleteKeepsAWorkflowChangedMeanwhile(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "a", "")
	e.engine.during = func(hook *enginev1.SetHookRequest) {
		if hook.GetEnabled() {
			return
		}
		if _, err := e.setEnabled(user, created.GetId(), true); err != nil {
			t.Errorf("concurrent enable: %v", err)
		}
	}
	wantStatus(t, e.delete(user, created.GetId()), codes.Unavailable, "server.unavailable")
	if !e.get(t, user, created.GetId()).GetEnabled() {
		t.Error("the concurrent change is lost")
	}
}

// A double click: the second deletion finishes while the first one runs.
func TestTwoDeletionsAtOnceBothSucceed(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "a", "")
	nested := false
	e.engine.during = func(hook *enginev1.SetHookRequest) {
		if hook.GetEnabled() || nested {
			return
		}
		nested = true
		if err := e.delete(user, created.GetId()); err != nil {
			t.Errorf("second deletion: %v", err)
		}
	}
	if err := e.delete(user, created.GetId()); err != nil {
		t.Errorf("first deletion: %v", err)
	}
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("%d workflows left", n)
	}
}

func TestAnIdempotencyKeyCreatesOnce(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	first := e.create(t, user, "a", "key-1")

	e.clock.Advance(time.Hour)
	if _, err := e.setEnabled(user, first.GetId(), false); err != nil {
		t.Fatal(err)
	}
	// A catalogue that cannot be read does not refuse a replay.
	e.catalog.err = status.Error(codes.Unavailable, "down")
	if diff := cmp.Diff(first, e.create(t, user, "a", "key-1"), protocmp.Transform()); diff != "" {
		t.Errorf("replay (-first +got):\n%s", diff)
	}
	// The hook sent again is that of the present state.
	wantHook(t, e.engine.last(t), user, first, 2, false)
	e.catalog.err = nil

	_, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: "b", Graph: graph(t, "a"), IdempotencyKey: "key-1"})
	wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")
	_, err = e.server.Create(as(user), &workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a"), IdempotencyKey: strings.Repeat("k", 256)})
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	if other := e.create(t, uuid.NewV7(), "a", "key-1"); other.GetId() == first.GetId() {
		t.Error("a key is shared between users")
	}

	if err := e.delete(user, first.GetId()); err != nil {
		t.Fatal(err)
	}
	hooks := len(e.engine.hooks)
	if again := e.create(t, user, "a", "key-1"); again.GetId() != first.GetId() || len(e.engine.hooks) != hooks {
		t.Errorf("replay after deletion = %v, %d hooks sent", again, len(e.engine.hooks)-hooks)
	}
	if n := e.count(t, "workflows"); n != 1 {
		t.Errorf("%d workflows, want that of the other user only", n)
	}
}

func TestConcurrentCreationsWithOneKeyCreateOneWorkflow(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.CreateRequest{Name: "a", Graph: graph(t, "a"), IdempotencyKey: "key-1"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ids := map[string]bool{}
	for range 8 {
		wg.Go(func() {
			res, err := e.server.Create(as(user), request)
			if err != nil {
				if status.Code(err) != codes.Aborted {
					t.Errorf("create: %v", err)
				}
				return
			}
			mu.Lock()
			defer mu.Unlock()
			ids[res.GetWorkflow().GetId()] = true
		})
	}
	wg.Wait()
	if n := e.count(t, "workflows"); n != 1 || len(ids) != 1 {
		t.Errorf("%d workflows, %d ids", n, len(ids))
	}
}

func TestListIsPaginatedNewestFirst(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	var ids []string
	for _, name := range []string{"a", "b", "c"} {
		ids = append([]string{e.create(t, user, name, "").GetId()}, ids...)
		e.clock.Advance(time.Microsecond)
	}
	pages := func(limit int32) (got []string, sizes []int) {
		cursor := ""
		for {
			res, err := e.server.List(as(user), &workflowv1.ListRequest{Limit: limit, Cursor: cursor})
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range res.GetWorkflows() {
				got = append(got, w.GetId())
			}
			sizes = append(sizes, len(res.GetWorkflows()))
			if cursor = res.GetNextCursor(); cursor == "" {
				return got, sizes
			}
		}
	}
	for limit, want := range map[int32][]int{0: {3}, 2: {2, 1}, 3: {3}, 1: {1, 1, 1}} {
		got, sizes := pages(limit)
		if diff := cmp.Diff(ids, got); diff != "" || !cmp.Equal(sizes, want) {
			t.Errorf("limit %d: pages %v, order (-want +got):\n%s", limit, sizes, diff)
		}
	}

	// A page longer than one read of the store.
	for range 27 {
		ids = append([]string{e.create(t, user, "d", "").GetId()}, ids...)
		e.clock.Advance(time.Microsecond)
	}
	if got, sizes := pages(28); !cmp.Equal(sizes, []int{28, 2}) || !cmp.Equal(got, ids) {
		t.Errorf("long list: pages %v, order %v", sizes, got)
	}

	// Large graphs fill a page before the limit, to fit in one gRPC message.
	for _, id := range ids {
		_, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: id, Name: "big", Graph: graph(t, strings.Repeat("x", 200<<10))})
		if err != nil {
			t.Fatal(err)
		}
	}
	if got, sizes := pages(20); !cmp.Equal(sizes, []int{15, 15}) || !cmp.Equal(got, ids) {
		t.Errorf("large graphs: pages %v, order %v", sizes, got)
	}
}

func TestAUserHasAMaximumNumberOfWorkflows(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	e.service.LimitPerUser(3)
	first := e.create(t, user, "a", "key-1")

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: "b", Graph: graph(t, "b")})
			if err != nil {
				wantStatus(t, err, codes.FailedPrecondition, "workflow.limit_reached")
			}
		})
	}
	wg.Wait()
	if n := e.count(t, "workflows"); n != 3 {
		t.Fatalf("%d workflows after parallel creations, want 3", n)
	}

	refused := &workflowv1.CreateRequest{Name: "c", Graph: graph(t, "c"), IdempotencyKey: "key-2"}
	_, err := e.server.Create(as(user), refused)
	wantStatus(t, err, codes.FailedPrecondition, "workflow.limit_reached")
	// A replay creates nothing, so it is not refused; another user has their own limit.
	if again := e.create(t, user, "a", "key-1"); again.GetId() != first.GetId() {
		t.Errorf("replay = %v", again)
	}
	e.create(t, uuid.NewV7(), "a", "")

	if err := e.delete(user, first.GetId()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.server.Create(as(user), refused); err != nil {
		t.Errorf("after a deletion, the same key: %v", err)
	}
}
