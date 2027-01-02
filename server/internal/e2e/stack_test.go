// Package e2e runs the MVP workflow through the real services, in one process,
// against fake providers (contract § 13).
package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	connapp "github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	conngrpc "github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
	"github.com/Chezrush/AREA/server/internal/connector/providers/ai"
	connstore "github.com/Chezrush/AREA/server/internal/connector/store"
	connmigrations "github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	engineapp "github.com/Chezrush/AREA/server/internal/engine/app"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/service"
	wfapp "github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	wfgrpc "github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	"github.com/Chezrush/AREA/server/internal/workflow/services"
	wfstore "github.com/Chezrush/AREA/server/internal/workflow/store"
	wfmigrations "github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
	"github.com/Chezrush/AREA/server/templates"
)

// The development keys of .env.example, accepted in development only.
const (
	environment   = "development"
	gatewaySeed   = "area-dev-only-gateway-signing-32"
	gatewayPublic = "kjDjfHxkSKg/Men15cKC7K7H8nCayr/DeCdiyZNGFTo="
	// callTimeout bounds every call between services and to a provider.
	callTimeout = 5 * time.Second
	// deadline bounds each wait of the test.
	deadline = time.Minute
)

// stack is the product without its clients: connector, workflow and engine,
// with one user who connected GitHub and Discord and saved a workflow.
type stack struct {
	// ctx carries the user: the clients sign a token for each call, as gateway.
	ctx        context.Context //nolint:containedctx // the context of every call of the test
	fake       *fakeProviders
	api        http.Handler
	connector  connectorv1.ConnectorServiceClient
	engine     enginev1.EngineServiceClient
	workflows  workflowv1.WorkflowServiceClient
	worker     *worker
	workflowID string
}

// newStack starts the services, saves graph and waits for the first poll, which
// only notes where the repository stands. env sets ENGINE_* variables of the test.
func newStack(t *testing.T, graph *workflowv1.Graph, env map[string]string) *stack {
	t.Helper()
	fake := newFakeProviders(t)
	logs := &lockedBuffer{}
	t.Cleanup(func() {
		if t.Failed() {
			t.Log(logs.String())
		}
	})
	logger := slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelWarn}))

	issuer, err := authtoken.NewIssuer(base64.StdEncoding.EncodeToString([]byte(gatewaySeed)), environment, clock.System{})
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := authtoken.NewVerifier(gatewayPublic, environment, clock.System{})
	if err != nil {
		t.Fatal(err)
	}

	connectorAddr := startConnector(t, fake, verifier, logger)
	engineLis := listen(t)
	engineAddr := engineLis.Addr().String()
	workflowAddr := startWorkflow(t, connectorAddr, engineAddr, verifier, logger)
	w := startEngine(t, engineLis, connectorAddr, workflowAddr, env, verifier, logger)

	user := uuid.NewV7().String()
	ctx := authtoken.WithUser(context.Background(), user)
	connector := connectorv1.NewConnectorServiceClient(dial(t, connectorAddr, issuer))
	engine := enginev1.NewEngineServiceClient(dial(t, engineAddr, issuer))
	workflowConn := dial(t, workflowAddr, issuer)
	workflows := workflowv1.NewWorkflowServiceClient(workflowConn)
	save := &workflowv1.CreateRequest{Name: "Under test", Graph: graph, Enabled: new(true)}
	for _, provider := range []string{"github", "discord"} {
		// An enabled workflow needs all of its services.
		if _, err := workflows.Create(ctx, save); apperr.From(err).Code != apperr.WorkflowServiceNotConnected {
			t.Fatalf("create the workflow before connecting %s: %v", provider, err)
		}
		connect(ctx, t, connector, provider)
	}
	created, err := workflows.Create(ctx, save)
	if err != nil {
		t.Fatalf("create the workflow: %v", err)
	}
	waitFor(t, "the first poll", func() bool { return fake.issueReads() > 0 })
	return &stack{
		ctx:        ctx,
		fake:       fake,
		api:        newGateway(t, user, connector, workflowConn, engine, logger),
		connector:  connector,
		engine:     engine,
		workflows:  workflows,
		worker:     w,
		workflowID: created.GetWorkflow().GetId(),
	}
}

// signedIn accepts every session as one of its user: identity is not part of the stack.
// userSession is the session of the user of the stack.
const userSession = "session"

type signedIn struct {
	httpapi.Identity
	user string
}

// The session of any other user is their id.
func (s signedIn) ValidateSession(_ context.Context, in *identityv1.ValidateSessionRequest, _ ...grpc.CallOption) (*identityv1.ValidateSessionResponse, error) {
	if session := in.GetSessionToken(); session != userSession {
		return &identityv1.ValidateSessionResponse{User: &identityv1.User{Id: session}}, nil
	}
	return &identityv1.ValidateSessionResponse{User: &identityv1.User{Id: s.user}}, nil
}

// newGateway is the public API over workflow and engine, for the routes of the workflows.
func newGateway(t *testing.T, user string, connector connectorv1.ConnectorServiceClient, workflow *grpc.ClientConn, engine enginev1.EngineServiceClient, logger *slog.Logger) http.Handler {
	t.Helper()
	pictures, err := shareimage.New("area.example")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := httpapi.NewHandler(httpapi.NewServer(nil, signedIn{user: user}, callTimeout, connector, callTimeout,
		workflowv1.NewWorkflowServiceClient(workflow), callTimeout, engine, callTimeout, httpapi.OAuthSettings{}, httpapi.AuthLimits{}).
		WithFiles(workflowv1.NewWorkflowFileServiceClient(workflow)).
		WithTemplates(workflowv1.NewTemplateServiceClient(workflow)).
		WithShareImages(pictures, callTimeout, logger), logger)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

// change sends body to the workflow through the public API and returns the workflow answered.
func (s *stack) change(t *testing.T, method string, body any) httpapi.Workflow {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	rec := s.call(t, method, "/v1/workflows/"+s.workflowID, encoded)
	var w httpapi.Workflow
	if err := json.Unmarshal(rec.Body.Bytes(), &w); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", method, rec.Code, rec.Body)
	}
	return w
}

// call sends a request of the user to the public API, with a JSON body if any.
func (s *stack) call(t *testing.T, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	return s.callAs(t, userSession, method, path, body)
}

func (s *stack) callAs(t *testing.T, session, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	return sendAs(t, s.api, session, method, path, body, nil)
}

// send makes a request of the user to the public API.
func send(t *testing.T, api http.Handler, method, path string, body []byte, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	return sendAs(t, api, userSession, method, path, body, header)
}

func sendAs(t *testing.T, api http.Handler, session, method, path string, body []byte, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(body))
	maps.Copy(req.Header, header)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+session)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec
}

// runs lists the runs of the workflow, newest first, without their steps.
func (s *stack) runs(t *testing.T) []*enginev1.Run {
	t.Helper()
	list, err := s.engine.ListRuns(s.ctx, &enginev1.ListRunsRequest{WorkflowId: s.workflowID})
	if err != nil {
		t.Fatalf("list the runs: %v", err)
	}
	return list.GetRuns()
}

// finishedRuns waits for n finished runs and returns them with their steps,
// by the title of their issue. Each must have succeeded.
func (s *stack) finishedRuns(t *testing.T, n int) map[string]*enginev1.Run {
	t.Helper()
	var runs []*enginev1.Run
	waitFor(t, "the runs to finish", func() bool {
		runs = s.runs(t)
		for _, r := range runs {
			if r.GetStatus() != enginev1.RunStatus_RUN_STATUS_SUCCEEDED && r.GetStatus() != enginev1.RunStatus_RUN_STATUS_FAILED {
				return false
			}
		}
		return len(runs) == n
	})
	byTitle := map[string]*enginev1.Run{}
	for _, r := range runs {
		got, err := s.engine.GetRun(s.ctx, &enginev1.GetRunRequest{RunId: r.GetId()})
		if err != nil {
			t.Fatalf("get run %s: %v", r.GetId(), err)
		}
		run := got.GetRun()
		if run.GetStatus() != enginev1.RunStatus_RUN_STATUS_SUCCEEDED {
			t.Fatalf("run %s is %s (%s at %s), want succeeded", run.GetId(), run.GetStatus(), run.GetErrorCode(), run.GetFailedNodeId())
		}
		byTitle[run.GetTriggerOutputs().GetFields()["title"].GetStringValue()] = run
	}
	return byTitle
}

// bugTriage is the graph of the MVP: a GitHub trigger, a condition on the title,
// and two reactions on the branch where it holds.
func bugTriage(t *testing.T) *workflowv1.Graph {
	t.Helper()
	contains := "bug"
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{
				Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(t, map[string]any{"repository": "octo/repo"}),
			},
			{Id: "condition", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_CONTAINS, CompareTo: &contains,
			}},
			{
				Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(t, map[string]any{"message": "New bug #{{ trigger.issue_number }}: {{ trigger.title }}"}),
			},
			{
				Id: "answer", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "github", ComponentId: "comment_issue",
				Params: params(t, map[string]any{
					"repository":   "{{ trigger.repository }}",
					"issue_number": "{{ trigger.issue_number }}",
					"body":         "Thanks, we are on it.",
				}),
			},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "condition", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "condition", To: "announce", Branch: workflowv1.Branch_BRANCH_TRUE},
			{From: "announce", To: "answer", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
}

func params(t *testing.T, values map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(values)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// connect goes through the authorization of a provider, as the browser of the
// user would.
func connect(ctx context.Context, t *testing.T, connector connectorv1.ConnectorServiceClient, provider string) {
	t.Helper()
	start, err := connector.StartConnection(ctx, &connectorv1.StartConnectionRequest{ProviderId: provider})
	if err != nil {
		t.Fatalf("start the connection to %s: %v", provider, err)
	}
	u, err := url.Parse(start.GetAuthorizationUrl())
	if err != nil {
		t.Fatal(err)
	}
	_, err = connector.CompleteConnection(ctx, &connectorv1.CompleteConnectionRequest{State: u.Query().Get("state"), Code: "code-" + provider})
	if err != nil {
		t.Fatalf("complete the connection to %s: %v", provider, err)
	}
}

func startConnector(t *testing.T, fake *fakeProviders, verifier *authtoken.Verifier, logger *slog.Logger) string {
	t.Helper()
	pool := migrated(t, connmigrations.FS)
	// Any key will do: the secrets only live as long as the test.
	key := make([]byte, crypto.KeySize)
	_, _ = rand.Read(key)
	envelope, err := crypto.NewEnvelope(key)
	if err != nil {
		t.Fatal(err)
	}
	assistant, err := ai.Load("../../../prompts", "deterministic")
	if err != nil {
		t.Fatal(err)
	}
	modules := append(providers.All(), assistant)
	built, err := catalog.Build(modules)
	if err != nil {
		t.Fatal(err)
	}
	declared, err := catalog.OAuthProviders(modules)
	if err != nil {
		t.Fatal(err)
	}
	handlers, err := catalog.Registry(modules)
	if err != nil {
		t.Fatal(err)
	}
	getenv := func(name string) string { return "fake-" + strings.ToLower(name) }
	data := connstore.New(pool, callTimeout)
	connections := connapp.New(data, envelope, fake.client(t), clock.System{}, declared, getenv, connapp.Settings{
		RedirectURL:     "http://localhost:8080/api/v1/oauth/callback",
		StateTTL:        10 * time.Minute,
		RefreshMargin:   time.Minute,
		ProviderTimeout: callTimeout,
		RevokeTimeout:   callTimeout,
		ReturnURLs:      []string{"area://services"},
	}, logger)
	t.Cleanup(func() {
		closing, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		connections.Close(closing)
	})
	runner := connapp.NewRunner(connections, data, handlers, connapp.RunSettings{
		BatchEvents: 100, BatchBytes: 1 << 20, Lease: 4 * callTimeout, Retention: time.Hour,
		OptionsTimeout: callTimeout, OptionsTTL: time.Minute, OptionsCapacity: 1000,
	})
	srv := guarded(verifier, "connector", logger, conngrpc.AnonymousMethods()...)
	connectorv1.RegisterConnectorServiceServer(srv, conngrpc.New(built, connections, runner, logger))
	return serve(t, srv, listen(t))
}

func startWorkflow(t *testing.T, connectorAddr, engineAddr string, verifier *authtoken.Verifier, logger *slog.Logger) string {
	t.Helper()
	pool := migrated(t, wfmigrations.FS)
	connector := connectorv1.NewConnectorServiceClient(dial(t, connectorAddr, nil))
	validator := validation.New(connector, callTimeout)
	hooks := enginev1.NewEngineServiceClient(dial(t, engineAddr, nil))
	workflows := wfapp.New(wfstore.New(pool), validator, hooks, connector, clock.System{}, wfapp.Timeouts{Connector: callTimeout, Engine: callTimeout})
	srv := guarded(verifier, "workflow", logger, wfgrpc.AnonymousMethods()...)
	server := wfgrpc.New(workflows, validator, logger)
	workflowv1.RegisterWorkflowServiceServer(srv, server)
	files := portable.New(workflows, services.New(connector, callTimeout))
	workflowv1.RegisterWorkflowFileServiceServer(srv, wfgrpc.NewFileServer(files, server))
	official, err := portable.NewTemplates(templates.FS, files, wfstore.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	workflowv1.RegisterTemplateServiceServer(srv, wfgrpc.NewTemplateServer(official, server))
	return serve(t, srv, listen(t))
}

// startEngine runs the three modes of engine as cmd/engine does, with a poll
// interval short enough for a test, and returns the worker.
func startEngine(t *testing.T, lis net.Listener, connectorAddr, workflowAddr string, env map[string]string,
	verifier *authtoken.Verifier, logger *slog.Logger,
) *worker {
	t.Helper()
	pool := storetest.NewPool(t)
	t.Setenv("ENGINE_POLL_INTERVAL", "1s")
	t.Setenv("ENGINE_SCHEDULER_TICK", "100ms")
	t.Setenv("ENGINE_CONNECTOR_ADDR", connectorAddr)
	t.Setenv("ENGINE_CONNECTOR_TIMEOUT", callTimeout.String())
	t.Setenv("ENGINE_WORKFLOW_ADDR", workflowAddr)
	t.Setenv("ENGINE_METRICS_ADDR", "127.0.0.1:0")
	for name, value := range env {
		t.Setenv(name, value)
	}
	srv := guarded(verifier, "engine", logger,
		enginev1.EngineService_SetHook_FullMethodName,
		enginev1.EngineService_RecordEvents_FullMethodName,
		enginev1.EngineService_LatestRuns_FullMethodName,
	)
	runtime := func(mode string) service.Runtime {
		return service.Runtime{
			Mode: mode, EnvPrefix: "ENGINE_", DatabaseURL: pool.Config().ConnString(),
			ShutdownTimeout: callTimeout, Logger: logger, GRPC: srv,
		}
	}
	api, err := engineapp.Setup(context.Background(), runtime("api"))
	if err != nil {
		t.Fatalf("engine api: %v", err)
	}
	t.Cleanup(api.Close)
	scheduler := &worker{t: t, runtime: runtime("scheduler")}
	scheduler.start()
	w := &worker{t: t, runtime: runtime("worker")}
	w.start()
	serve(t, srv, lis)
	return w
}

// worker is one engine mode with background work, which a test can stop and
// start again as an orchestrator would.
type worker struct {
	t       *testing.T
	runtime service.Runtime
	cancel  context.CancelFunc
	done    chan error
	close   func()
}

func (w *worker) start() {
	w.t.Helper()
	proc, err := engineapp.Setup(context.Background(), w.runtime)
	if err != nil {
		w.t.Fatalf("engine %s: %v", w.runtime.Mode, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel, w.done, w.close = cancel, make(chan error, 1), proc.Close
	go func() { w.done <- proc.Run(ctx) }()
	w.t.Cleanup(w.stop)
}

// stop ends the background work the way service.Main does on SIGTERM, then
// closes the connections.
func (w *worker) stop() {
	if w.cancel == nil {
		return
	}
	w.cancel()
	if err := <-w.done; err != nil {
		w.t.Errorf("engine %s: %v", w.runtime.Mode, err)
	}
	w.close()
	w.cancel = nil
}

// guarded is a gRPC server that verifies the token of gateway, as service.Main
// builds it.
func guarded(verifier *authtoken.Verifier, name string, logger *slog.Logger, anonymous ...string) *grpc.Server {
	guard := authtoken.Guard{Verifier: verifier, Domain: "area." + name, Anonymous: anonymous, Logger: logger}
	return grpcx.NewServer(logger, guard.ServerOptions()...)
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return lis
}

func serve(t *testing.T, srv *grpc.Server, lis net.Listener) string {
	t.Helper()
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

// dial connects to a service; with an issuer, a call made for a user carries
// its token.
func dial(t *testing.T, addr string, issuer *authtoken.Issuer) *grpc.ClientConn {
	t.Helper()
	var opts []grpc.DialOption
	if issuer != nil {
		opts = append(opts, grpc.WithChainUnaryInterceptor(issuer.UnaryClientInterceptor()))
	}
	conn, err := grpcx.NewClient(addr, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// migrated is a new database with the schema of one service.
func migrated(t *testing.T, migrations fs.FS) *pgxpool.Pool {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	limit := time.Now().Add(deadline)
	for !done() {
		if time.Now().After(limit) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// statuses lists the steps of a run in their order, "node=status".
func statuses(r *enginev1.Run) string {
	parts := make([]string, 0, len(r.GetSteps()))
	for _, s := range r.GetSteps() {
		status := strings.ToLower(strings.TrimPrefix(s.GetStatus().String(), "STEP_STATUS_"))
		parts = append(parts, s.GetNodeId()+"="+status)
	}
	return strings.Join(parts, " ")
}

// lockedBuffer collects the logs of every service, written concurrently.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
