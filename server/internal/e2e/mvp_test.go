// Package e2e runs the MVP workflow through the real services, in one process,
// against fake providers (contract § 13).
package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"io/fs"
	"log/slog"
	"net"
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
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	connapp "github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	conngrpc "github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
	connstore "github.com/Chezrush/AREA/server/internal/connector/store"
	connmigrations "github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	engineapp "github.com/Chezrush/AREA/server/internal/engine/app"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/service"
	wfapp "github.com/Chezrush/AREA/server/internal/workflow/app"
	wfgrpc "github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	wfstore "github.com/Chezrush/AREA/server/internal/workflow/store"
	wfmigrations "github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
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

// A new issue whose title contains "bug" is announced on Discord and answered
// on GitHub; another one ends the run on the empty branch. Nothing reaches a
// real third party: every provider call goes to the fake server.
func TestMVPWorkflow(t *testing.T) {
	ctx := context.Background()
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
	engineAddr := listen(t)
	workflowAddr := startWorkflow(t, connectorAddr, engineAddr.Addr().String(), verifier, logger)
	startEngine(t, engineAddr, connectorAddr, workflowAddr, verifier, logger)

	// The client stands for gateway: it signs a token for the user of each call.
	user := uuid.NewV7().String()
	ctx = authtoken.WithUser(ctx, user)
	connector := connectorv1.NewConnectorServiceClient(dial(t, connectorAddr, issuer))
	workflows := workflowv1.NewWorkflowServiceClient(dial(t, workflowAddr, issuer))
	engine := enginev1.NewEngineServiceClient(dial(t, engineAddr.Addr().String(), issuer))

	connect(ctx, t, connector, "github")
	connect(ctx, t, connector, "discord")

	created, err := workflows.Create(ctx, &workflowv1.CreateRequest{Name: "Bug triage", Graph: bugTriage(t)})
	if err != nil {
		t.Fatalf("create the workflow: %v", err)
	}
	workflowID := created.GetWorkflow().GetId()

	// The first poll only notes where the repository stands: issue 1 starts no run.
	waitFor(t, "the first poll", func() bool { return fake.issueReads() > 0 })
	fake.open("bug: the app crashes on start")
	fake.open("Add a dark mode")

	var runs []*enginev1.Run
	waitFor(t, "two finished runs", func() bool {
		list, err := engine.ListRuns(ctx, &enginev1.ListRunsRequest{WorkflowId: workflowID})
		if err != nil {
			t.Fatalf("list the runs: %v", err)
		}
		runs = list.GetRuns()
		return len(runs) == 2 && finished(runs[0]) && finished(runs[1])
	})

	byTitle := map[string]*enginev1.Run{}
	for _, r := range runs {
		got, err := engine.GetRun(ctx, &enginev1.GetRunRequest{RunId: r.GetId()})
		if err != nil {
			t.Fatalf("get run %s: %v", r.GetId(), err)
		}
		run := got.GetRun()
		if run.GetStatus() != enginev1.RunStatus_RUN_STATUS_SUCCEEDED {
			t.Fatalf("run %s is %s (%s at %s), want succeeded", run.GetId(), run.GetStatus(), run.GetErrorCode(), run.GetFailedNodeId())
		}
		byTitle[run.GetTriggerOutputs().GetFields()["title"].GetStringValue()] = run
	}

	bug := byTitle["bug: the app crashes on start"]
	if got := statuses(bug); got != "trigger=succeeded condition=succeeded announce=succeeded answer=succeeded" {
		t.Errorf("steps of the bug run: %s", got)
	}
	other := byTitle["Add a dark mode"]
	if got := statuses(other); got != "trigger=succeeded condition=succeeded" {
		t.Errorf("steps of the other run: %s", got)
	}

	// Both reactions reached the fake providers once, with the data of issue 2.
	posts := fake.received("POST /api/webhooks/")
	if len(posts) != 1 || !strings.Contains(posts[0], "New bug #2: bug: the app crashes on start") {
		t.Errorf("Discord messages: %q, want one about issue 2", posts)
	}
	comments := fake.received("POST /repos/octo/repo/issues/")
	if len(comments) != 1 || !strings.HasPrefix(comments[0], "POST /repos/octo/repo/issues/2/comments ") ||
		!strings.Contains(comments[0], "Thanks, we are on it.") {
		t.Errorf("GitHub comments: %q, want one on issue 2", comments)
	}
}

// bugTriage is the graph of the MVP: a GitHub trigger, a condition on the title,
// and two reactions on the branch where it holds.
func bugTriage(t *testing.T) *workflowv1.Graph {
	t.Helper()
	params := func(values map[string]any) *structpb.Struct {
		s, err := structpb.NewStruct(values)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	contains := "bug"
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(map[string]any{"repository": "octo/repo"})},
			{Id: "condition", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Condition: &workflowv1.Condition{
				Value: "{{ trigger.title }}", Operator: workflowv1.Operator_OPERATOR_CONTAINS, CompareTo: &contains,
			}},
			{Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(map[string]any{"message": "New bug #{{ trigger.issue_number }}: {{ trigger.title }}"})},
			{Id: "answer", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "github", ComponentId: "comment_issue",
				Params: params(map[string]any{
					"repository":   "{{ trigger.repository }}",
					"issue_number": "{{ trigger.issue_number }}",
					"body":         "Thanks, we are on it.",
				})},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "condition", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "condition", To: "announce", Branch: workflowv1.Branch_BRANCH_TRUE},
			{From: "announce", To: "answer", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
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
	built, err := catalog.Build(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	declared, err := catalog.OAuthProviders(providers.All())
	if err != nil {
		t.Fatal(err)
	}
	handlers, err := catalog.Registry(providers.All())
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
	}, logger)
	runner := connapp.NewRunner(connections, data, handlers, connapp.RunSettings{
		BatchEvents: 100, BatchBytes: 1 << 20, Lease: 4 * callTimeout, Retention: time.Hour,
	})
	srv := guarded(verifier, "connector", logger,
		connectorv1.ConnectorService_GetCatalog_FullMethodName,
		connectorv1.ConnectorService_Poll_FullMethodName,
		connectorv1.ConnectorService_Execute_FullMethodName,
	)
	connectorv1.RegisterConnectorServiceServer(srv, conngrpc.New(built, connections, runner, logger))
	return serve(t, srv, listen(t))
}

func startWorkflow(t *testing.T, connectorAddr, engineAddr string, verifier *authtoken.Verifier, logger *slog.Logger) string {
	t.Helper()
	pool := migrated(t, wfmigrations.FS)
	validator := validation.New(connectorv1.NewConnectorServiceClient(dial(t, connectorAddr, nil)), callTimeout)
	hooks := enginev1.NewEngineServiceClient(dial(t, engineAddr, nil))
	workflows := wfapp.New(wfstore.New(pool), validator, hooks, clock.System{}, callTimeout)
	srv := guarded(verifier, "workflow", logger, workflowv1.WorkflowService_GetVersion_FullMethodName)
	workflowv1.RegisterWorkflowServiceServer(srv, wfgrpc.New(workflows, validator, logger))
	return serve(t, srv, listen(t))
}

// startEngine runs the three modes of engine as cmd/engine does, with a poll
// interval short enough for a test.
func startEngine(t *testing.T, lis net.Listener, connectorAddr, workflowAddr string, verifier *authtoken.Verifier, logger *slog.Logger) {
	t.Helper()
	pool := storetest.NewPool(t)
	t.Setenv("ENGINE_POLL_INTERVAL", "1s")
	t.Setenv("ENGINE_SCHEDULER_TICK", "100ms")
	t.Setenv("ENGINE_CONNECTOR_ADDR", connectorAddr)
	t.Setenv("ENGINE_CONNECTOR_TIMEOUT", callTimeout.String())
	t.Setenv("ENGINE_WORKFLOW_ADDR", workflowAddr)
	srv := guarded(verifier, "engine", logger,
		enginev1.EngineService_SetHook_FullMethodName,
		enginev1.EngineService_RecordEvents_FullMethodName,
	)
	for _, mode := range []string{"api", "scheduler", "worker"} {
		proc, err := engineapp.Setup(context.Background(), service.Runtime{
			Mode: mode, EnvPrefix: "ENGINE_", DatabaseURL: pool.Config().ConnString(),
			ShutdownTimeout: callTimeout, Logger: logger, GRPC: srv,
		})
		if err != nil {
			t.Fatalf("engine %s: %v", mode, err)
		}
		if proc.Close != nil {
			t.Cleanup(proc.Close)
		}
		if proc.Run != nil {
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() { done <- proc.Run(ctx) }()
			t.Cleanup(func() {
				cancel()
				if err := <-done; err != nil {
					t.Errorf("engine %s: %v", mode, err)
				}
			})
		}
	}
	serve(t, srv, lis)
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

func finished(r *enginev1.Run) bool {
	return r.GetStatus() == enginev1.RunStatus_RUN_STATUS_SUCCEEDED || r.GetStatus() == enginev1.RunStatus_RUN_STATUS_FAILED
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
