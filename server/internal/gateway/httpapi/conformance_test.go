package httpapi_test

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// transportHeaders are set on every response by the middlewares of the gateway. The contract does
// not describe them, so they are accepted with these exact values and no other.
var transportHeaders = map[string]string{
	"Cache-Control":          "no-store",
	"Referrer-Policy":        "no-referrer",
	"X-Content-Type-Options": "nosniff",
	"X-Frame-Options":        "DENY",
}

// commonCodes are the codes that info.description of the contract gives to every operation, each
// with its status.
var commonCodes = map[string]int{
	"request.invalid":        http.StatusBadRequest,
	"request.not_found":      http.StatusNotFound,
	"server.internal":        http.StatusInternalServerError,
	"server.not_implemented": http.StatusNotImplemented,
	"server.unavailable":     http.StatusServiceUnavailable,
}

// operationCodes lists, per status that an operation declares, the codes that its problem may carry
// besides the common ones. The contract names them in prose only.
var operationCodes = map[string]map[int][]string{
	"register": {
		409: {"idempotency.key_reused", "idempotency.in_progress"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"confirmEmail":         {422: {"request.validation_failed", "auth.invalid_confirmation_token"}, 429: {"auth.rate_limited"}},
	"requestPasswordReset": {422: {"request.validation_failed"}, 429: {"auth.rate_limited"}},
	"confirmPasswordReset": {422: {"request.validation_failed", "auth.invalid_reset_token"}, 429: {"auth.rate_limited"}},
	"login": {
		401: {"auth.invalid_credentials"},
		403: {"auth.email_not_confirmed"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"loginSecondStep": {
		401: {"auth.invalid_second_step", "auth.challenge_expired"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"startStaffEnrolment": {
		401: {"auth.invalid_second_step", "auth.challenge_expired"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"confirmStaffEnrolment": {
		401: {"auth.invalid_second_step", "auth.challenge_expired"},
		409: {"auth.enrolment_not_started"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"beginPasskeySecondStep": {
		401: {"auth.invalid_second_step", "auth.challenge_expired"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"beginPasskeyReauthentication": {
		401: {"auth.unauthenticated"},
		403: {"auth.factor_required"},
		409: {"auth.factor_not_enabled"},
	},
	"reauthenticate": {
		401: {"auth.unauthenticated", "auth.invalid_credentials", "auth.invalid_second_step"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"getFactors": {401: {"auth.unauthenticated"}},
	"startTotpEnrolment": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required"},
		409: {"auth.factor_already_enabled"},
	},
	"confirmTotpEnrolment": {
		401: {"auth.unauthenticated", "auth.invalid_second_step"},
		403: {"auth.reauthentication_required"},
		409: {"auth.enrolment_not_started", "auth.factor_already_enabled"},
		422: {"request.validation_failed"},
		429: {"auth.rate_limited"},
	},
	"disableTotp": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required", "auth.factor_required"},
		409: {"auth.factor_not_enabled"},
	},
	"regenerateRecoveryCodes": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required"},
		409: {"auth.factor_not_enabled"},
	},
	"beginPasskeyRegistration": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required", "auth.factor_required"},
	},
	"registerPasskey": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required", "auth.factor_required"},
		409: {"auth.enrolment_not_started", "auth.passkey_already_registered"},
		422: {"request.validation_failed", "auth.passkey_rejected"},
	},
	"renamePasskey": {
		401: {"auth.unauthenticated"},
		404: {"auth.passkey_not_found"},
		422: {"request.validation_failed"},
	},
	"deletePasskey": {
		401: {"auth.unauthenticated"},
		403: {"auth.reauthentication_required", "auth.factor_required"},
		404: {"auth.passkey_not_found"},
	},
	"logout":          {401: {"auth.unauthenticated"}},
	"getMe":           {401: {"auth.unauthenticated"}},
	"listConnections": {401: {"auth.unauthenticated"}},
	"getConnection":   {401: {"auth.unauthenticated"}, 404: {"connection.not_found"}},
	"listServiceOptions": {
		401: {"auth.unauthenticated"},
		404: {"connection.not_found"},
		409: {"connection.needs_reauth"},
		422: {"options.unknown_source", "provider.rejected"},
		429: {"provider.rate_limited"},
		503: {"provider.unavailable"},
	},
	"startConnection": {
		401: {"auth.unauthenticated"},
		422: {"request.validation_failed"},
		503: {"provider.unavailable"},
	},
	"finishConnection": {
		400: {"connection.invalid_state"},
		401: {"auth.unauthenticated"},
		422: {"request.validation_failed"},
		502: {"connection.exchange_failed"},
	},
	"deleteConnection": {401: {"auth.unauthenticated"}, 404: {"connection.not_found"}},
	"listWorkflows":    {401: {"auth.unauthenticated"}},
	"createWorkflow": {
		401: {"auth.unauthenticated"},
		409: {"idempotency.key_reused", "idempotency.in_progress", "workflow.service_not_connected"},
		422: {"request.validation_failed"},
	},
	"getWorkflow": {401: {"auth.unauthenticated"}, 404: {"workflow.not_found"}},
	"updateWorkflow": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		409: {"workflow.service_not_connected"},
		422: {"request.validation_failed"},
	},
	"setWorkflowEnabled": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		409: {"workflow.service_not_connected"},
		422: {"request.validation_failed"},
	},
	"duplicateWorkflow": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		409: {"idempotency.key_reused", "idempotency.in_progress", "workflow.limit_reached"},
		422: {"request.validation_failed"},
	},
	"listWorkflowVersions": {401: {"auth.unauthenticated"}, 404: {"workflow.not_found"}},
	"getWorkflowVersion": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found", "workflow.version_not_found"},
	},
	"restoreWorkflowVersion": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found", "workflow.version_not_found"},
		422: {"request.validation_failed"},
	},
	"deleteWorkflow": {401: {"auth.unauthenticated"}, 404: {"workflow.not_found"}},
	"importWorkflow": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		409: {"idempotency.key_reused", "idempotency.in_progress", "workflow.limit_reached"},
		422: {
			"request.validation_failed", "import.invalid_format", "import.unsupported_version", "import.integrity_failed", "import.service_missing",
		},
	},
	"listTemplates": {401: {"auth.unauthenticated"}},
	"getTemplate":   {401: {"auth.unauthenticated"}, 404: {"store.not_found"}},
	"installTemplate": {
		401: {"auth.unauthenticated"},
		404: {"store.not_found", "workflow.not_found"},
		409: {"idempotency.key_reused", "idempotency.in_progress", "workflow.limit_reached"},
		422: {"request.validation_failed", "store.service_missing"},
	},
	"exportWorkflow": {401: {"auth.unauthenticated"}, 404: {"workflow.not_found"}},
	"listRuns":       {401: {"auth.unauthenticated"}, 404: {"workflow.not_found"}},
	"startRun": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		409: {"workflow.disabled", "idempotency.key_reused"},
		422: {"request.validation_failed"},
		429: {"run.rate_limited"},
	},
	"getRun":          {401: {"auth.unauthenticated"}, 404: {"run.not_found"}},
	"listAllRuns":     {401: {"auth.unauthenticated"}, 422: {"request.validation_failed"}},
	"countRuns":       {401: {"auth.unauthenticated"}, 422: {"request.validation_failed"}},
	"listDeadLetters": {401: {"auth.unauthenticated"}},
	"getDeadLetter":   {401: {"auth.unauthenticated"}, 404: {"dead_letter.not_found"}},
	"listReviews":     {401: {"auth.unauthenticated"}},
	"getReview":       {401: {"auth.unauthenticated"}, 404: {"review.not_found"}},
	"approveReview": {
		401: {"auth.unauthenticated"},
		403: {"auth.forbidden"},
		404: {"review.not_found"},
		409: {"review.already_decided", "review.expired"},
		422: {"request.validation_failed"},
	},
	"rejectReview": {
		401: {"auth.unauthenticated"},
		403: {"auth.forbidden"},
		404: {"review.not_found"},
		409: {"review.already_decided", "review.expired"},
	},
	"replayRun": {
		401: {"auth.unauthenticated"},
		404: {"run.not_found"},
		409: {"run.not_replayable", "run.already_replayed"},
		429: {"run.rate_limited"},
	},
	"replayDeadLetter": {
		401: {"auth.unauthenticated"},
		404: {"dead_letter.not_found"},
		409: {"run.not_replayable", "run.already_replayed"},
		429: {"run.rate_limited"},
	},
	"getRunStats": {
		401: {"auth.unauthenticated"},
		404: {"workflow.not_found"},
		422: {"request.validation_failed"},
	},
}

// responseFormats checks the formats of the contract that kin-openapi ignores by default.
var responseFormats = openapi3.WithStringFormatValidators(map[string]openapi3.StringFormatValidator{
	"email": openapi3.NewRegexpFormatValidator(`^[^@\s]+@[^@\s]+$`),
	"uuid":  openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForUUIDOfRFC9562),
	"uri": openapi3.NewCallbackValidator(func(value string) error {
		parsed, err := url.Parse(value)
		if err == nil && !parsed.IsAbs() {
			err = errors.New("the URI is not absolute")
		}
		return err
	}),
	"uri-reference": openapi3.NewCallbackValidator(func(value string) error {
		_, err := url.Parse(value)
		return err
	}),
})

// divergences lists what res holds that the contract does not describe for the operation of route.
// kin-openapi alone is not enough: it lets any status fall under `default`, ignores the headers
// that are not declared, accepts any body where no content is declared and skips a 304 entirely.
func divergences(ctx context.Context, req *http.Request, route *routers.Route, params map[string]string, res response) []string {
	var found []string
	report := func(format string, args ...any) { found = append(found, fmt.Sprintf(format, args...)) }

	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route},
		Status:                 res.status,
		Header:                 res.header,
		Options: &openapi3filter.Options{
			IncludeResponseStatus:   true,
			SchemaValidationOptions: []openapi3.SchemaValidationOption{responseFormats},
		},
	}
	input.SetBodyBytes(res.body)
	if err := openapi3filter.ValidateResponse(ctx, input); err != nil {
		report("%v", err)
	}

	var problem struct {
		Status int    `json:"status"`
		Code   string `json:"code"`
	}
	media, _, _ := mime.ParseMediaType(res.header.Get("Content-Type"))
	isProblem := media == "application/problem+json"
	if isProblem {
		if err := json.Unmarshal(res.body, &problem); err != nil {
			report("unreadable problem: %v", err)
		} else if problem.Status != res.status {
			report("the problem says status %d on a %d", problem.Status, res.status)
		}
	}

	operation := route.Operation
	ref := operation.Responses.Status(res.status)
	// A status that is not listed may only use `default` with a common code. A listed one carries a
	// common code or one of its own.
	common, known := commonCodes[problem.Code]
	described := known && common == res.status ||
		ref != nil && slices.Contains(operationCodes[operation.OperationID][res.status], problem.Code)
	if (ref == nil || isProblem) && !described {
		report("status %d with code %q is not described for %s", res.status, problem.Code, operation.OperationID)
	}
	if ref == nil {
		ref = operation.Responses.Default()
	}
	if ref == nil {
		return found
	}

	declared := map[string]bool{}
	for name, header := range ref.Value.Headers {
		name = http.CanonicalHeaderKey(name)
		declared[name] = true
		if header.Value.Required && res.header.Get(name) == "" {
			report("required header %s is missing", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(res.header)) {
		values := res.header[name]
		want := transportHeaders[name]
		// The catalogue may be kept by a client that revalidates it with its ETag.
		revalidated := res.status == http.StatusOK || res.status == http.StatusNotModified
		if name == "Cache-Control" && route.Operation.OperationID == "getAbout" && revalidated {
			want = "no-cache"
		}
		switch {
		case declared[name]:
		case name == "Content-Type" && len(ref.Value.Content) > 0:
		case want != "" && len(values) == 1 && values[0] == want:
		default:
			report("header %s: %q is not described", name, values)
		}
	}
	if len(ref.Value.Content) == 0 && len(res.body) > 0 {
		report("a %d is described without a body, got %q", res.status, res.body)
	}
	return found
}

// fakes are the internal services behind the gateway of one case.
type fakes struct {
	health    httpapi.HealthChecker
	identity  httpapi.Identity
	connector fakeConnector
	workflows *fakeWorkflows
	runs      *fakeRuns
	limits    httpapi.AuthLimits
}

// workingFakes answers every operation with a success, with as many optional fields as possible so
// that the schemas are checked on them too.
func workingFakes(t *testing.T) *fakes {
	t.Helper()
	return &fakes{
		health: fakeChecker{health.Report{OK: true, Checks: map[string]health.Result{"identity": {OK: true}, health.DatabaseName: {OK: true}}}},
		identity: &fakeIdentity{
			live:     map[string]bool{"live": true},
			passedAt: timestamppb.Now(),
		},
		connector: fakeConnector{fakeConnections: &fakeConnections{}, catalog: someCatalog(t)},
		workflows: &fakeWorkflows{versions: map[string]int32{"current": 2}},
		runs:      &fakeRuns{runs: []*enginev1.Run{runWithEveryField(t)}, next: "after", stats: statsWithEveryField(), counts: &enginev1.CountRunsResponse{Total: 1, Failed: 1}, letters: []*enginev1.DeadLetter{aDeadLetter("current")}, reviews: []*enginev1.Review{aReview("current")}},
		limits:    noLimits(),
	}
}

func runWithEveryField(t *testing.T) *enginev1.Run {
	t.Helper()
	result, err := structpb.NewStruct(map[string]any{"result": true})
	if err != nil {
		t.Fatal(err)
	}
	run := aRun("current")
	at := timestamppb.New(run.GetCreatedAt().AsTime())
	run.Status, run.FailedNodeId, run.ErrorCode = enginev1.RunStatus_RUN_STATUS_FAILED, "2", "provider.rejected"
	run.LastNodeId, run.NextRetryAt, run.ReplayOf = "2", at, replayID
	run.Steps = []*enginev1.Step{
		{NodeId: "trigger", Status: enginev1.StepStatus_STEP_STATUS_SUCCEEDED, Attempt: 1, StartedAt: at, FinishedAt: at, Reused: true},
		{NodeId: "c", Status: enginev1.StepStatus_STEP_STATUS_SUCCEEDED, Attempt: 1, Outputs: result},
		{
			NodeId: "2", Status: enginev1.StepStatus_STEP_STATUS_FAILED, Attempt: 3, ErrorCode: "provider.rejected", Inputs: result,
			Attempts: []*enginev1.StepAttempt{{Attempt: 3, StartedAt: at, ErrorCode: "provider.rejected"}},
			Failure:  &enginev1.StepFailure{ProviderStatus: 403, Reason: "forbidden", RetryAfter: durationpb.New(time.Second)},
		},
		{NodeId: "d", Status: enginev1.StepStatus_STEP_STATUS_SKIPPED, SkippedReason: enginev1.SkippedReason_SKIPPED_REASON_BRANCH_NOT_TAKEN},
	}
	run.TriggerOutputs = result
	return run
}

func statsWithEveryField() *enginev1.GetRunStatsResponse {
	rate, seconds := 0.5, 1.5
	counts := &enginev1.RunCounts{Total: 3, Succeeded: 1, Failed: 1}
	return &enginev1.GetRunStatsResponse{
		From: "2026-12-23", To: "2026-12-23", Counts: counts, FailureRate: &rate, LongestSeconds: &seconds,
		Days:             []*enginev1.DayStats{{Date: "2026-12-23", Counts: counts, P50Seconds: &seconds, P95Seconds: &seconds}},
		FailingWorkflows: []*enginev1.WorkflowFailures{{WorkflowId: workflowID, Failed: 1, Finished: 2}},
	}
}

// brokenLogout accepts the session and then fails to close it.
type brokenLogout struct{ httpapi.Identity }

func (brokenLogout) Logout(context.Context, *identityv1.LogoutRequest, ...grpc.CallOption) (*identityv1.LogoutResponse, error) {
	return nil, status.Error(codes.Unavailable, "down")
}

// unreadableUser answers a session with a user whose id is not a UUID.
type unreadableUser struct{ httpapi.Identity }

func (unreadableUser) ValidateSession(context.Context, *identityv1.ValidateSessionRequest, ...grpc.CallOption) (*identityv1.ValidateSessionResponse, error) {
	return &identityv1.ValidateSessionResponse{User: &identityv1.User{Id: "not-a-uuid"}}, nil
}

type panickingChecker struct{}

func (panickingChecker) Check(context.Context) health.Report { panic("broken check") }

// fullLimiter refuses every attempt: the caller has used all of its own.
type fullLimiter struct{ httpapi.Limiter }

func (fullLimiter) Take(context.Context, ...ratelimit.Rule) (time.Duration, error) {
	return time.Minute, nil
}

// The arrangements below make one dependency of a case refuse or fail.

func tooManyAttempts(f *fakes) { f.limits.Limiter = fullLimiter{} }

func identityAnswers(code apperr.Code) func(*fakes) {
	return func(f *fakes) {
		f.identity = &fakeIdentity{err: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
	}
}

// reauthenticationAnswers keeps the session live, which identityAnswers does not.
func reauthenticationAnswers(code apperr.Code) func(*fakes) {
	return func(f *fakes) {
		f.identity = &fakeIdentity{live: map[string]bool{"live": true}, reauthErr: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
	}
}

// factorsAnswer keeps the session live, which identityAnswers does not.
func factorsAnswer(code apperr.Code) func(*fakes) {
	return func(f *fakes) {
		f.identity = &fakeIdentity{live: map[string]bool{"live": true}, factorErr: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
	}
}

func passwordAsksASecondStep(f *fakes) { f.identity = &fakeIdentity{secondStep: true} }

func secondStepAnswers(code apperr.Code) func(*fakes) {
	return func(f *fakes) {
		f.identity = &fakeIdentity{stepErr: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
	}
}

func connectorAnswers(err error) func(*fakes) {
	return func(f *fakes) { f.connector = fakeConnector{fakeConnections: &fakeConnections{err: err}, err: err} }
}

// optionsAnswer is the refusal of connector, which gives a delay with every rate limit.
func optionsAnswer(code apperr.Code) func(*fakes) {
	refusal := status.Convert(apperr.ToGRPC("area.connector", apperr.New(code, "refused")))
	if code == apperr.ProviderRateLimited {
		detailed, err := refusal.WithDetails(&errdetails.RetryInfo{RetryDelay: durationpb.New(time.Minute)})
		if err != nil {
			panic(err)
		}
		refusal = detailed
	}
	return connectorAnswers(refusal.Err())
}

func workflowAnswers(err error) func(*fakes) {
	return func(f *fakes) { f.workflows = &fakeWorkflows{err: err} }
}

func engineAnswers(err error) func(*fakes) {
	return func(f *fakes) { f.runs = &fakeRuns{err: err} }
}

// replayAnswers refuses the replay of a run that can be read.
func replayAnswers(code apperr.Code) func(*fakes) {
	return func(f *fakes) { f.runs.replayErr = apperr.ToGRPC("area.engine", apperr.New(code, "refused")) }
}

// contractCase is one request and the response that the gateway must give to it.
type contractCase struct {
	operation string
	status    int
	// code is that of the problem, empty on a success.
	code apperr.Code
	// query and body replace the ones of a valid request when set.
	query, body string
	// badID puts an unreadable identifier in the path.
	badID     bool
	anonymous bool
	header    map[string]string
	arrange   func(*fakes)
	// sends names a header that the response must carry, although the contract does not require it.
	sends string
}

// requestBodies holds a valid body for the operations that validBodies leaves out.
var requestBodies = map[string]string{ //nolint:gosec // G101: made-up bodies, not credentials
	"register":     registerBody,
	"confirmEmail": `{"token":"tok-123","password":"correct horse battery"}`,
	"login":        loginBody("cookie"),

	"requestPasswordReset": `{"email":"ada@example.org"}`,
	"confirmPasswordReset": `{"token":"tok-123","password":"correct horse battery"}`,

	"loginSecondStep": secondStepBody("cookie"),
	"reauthenticate":  reauthBody,

	"beginPasskeySecondStep": optionsBody,
}

// unreachable lists the responses that the contract declares and that no request can obtain yet.
var unreachable = map[string][]string{}

// contractCases returns every case. An operation needs one per status that it declares, and one for
// its `default` response, or TestEveryResponseOfTheContractHasACase fails.
func contractCases(t *testing.T) []contractCase {
	t.Helper()
	// The session of the web client; the other cases have the bearer one of the mobile.
	web := map[string]string{"Cookie": "__Host-area_session=live"}
	down := status.Error(codes.Unavailable, "down")
	noTemplate := apperr.ToGRPC("area.workflow", apperr.New(apperr.StoreNotFound, "The Store has no such template."))
	noWorkflow := apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowNotFound, "No such workflow."))
	noVersion := apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowVersionNotFound, "The workflow has no such version."))
	keyReused := apperr.ToGRPC("area.workflow", apperr.New(apperr.IdempotencyKeyReused, "reused"))
	invalidPeriod := apperr.ToGRPC("area.engine", apperr.Invalid(apperr.Field{Pointer: "/from", Code: apperr.ValidationInvalid}))
	unauthenticated := func(operation string) contractCase {
		return contractCase{operation: operation, status: 401, code: apperr.AuthUnauthenticated, anonymous: true}
	}
	return []contractCase{
		{operation: "getHealth", status: 200},
		{operation: "getHealth", status: 503, arrange: func(f *fakes) {
			f.health = fakeChecker{health.Report{Checks: map[string]health.Result{
				"identity": {OK: true}, health.DatabaseName: {Err: "NOT_SERVING"},
			}}}
		}},
		{operation: "getHealth", status: 500, code: apperr.ServerInternal, arrange: func(f *fakes) { f.health = panickingChecker{} }},

		{operation: "getAbout", status: 200},
		{operation: "getAbout", status: 304, header: map[string]string{"If-None-Match": `"abc"`}},
		{operation: "getAbout", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},

		{operation: "register", status: 201},
		{operation: "register", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "register", status: 409, code: apperr.IdempotencyKeyReused, arrange: identityAnswers(apperr.IdempotencyKeyReused)},
		{operation: "register", status: 409, code: apperr.IdempotencyInProgress, arrange: identityAnswers(apperr.IdempotencyInProgress)},
		{operation: "register", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "register", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "register", status: 503, code: apperr.ServerUnavailable, arrange: identityAnswers(apperr.ServerUnavailable)},

		{operation: "confirmEmail", status: 204},
		{operation: "confirmEmail", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "confirmEmail", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "confirmEmail", status: 422, code: apperr.AuthInvalidConfirmationToken, arrange: identityAnswers(apperr.AuthInvalidConfirmationToken)},
		{operation: "confirmEmail", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "confirmEmail", status: 503, code: apperr.ServerUnavailable, arrange: identityAnswers(apperr.ServerUnavailable)},

		{operation: "login", status: 200},
		{operation: "login", status: 200, body: loginBody("bearer")},
		{operation: "login", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "login", status: 401, code: apperr.AuthInvalidCredentials, arrange: identityAnswers(apperr.AuthInvalidCredentials)},
		{operation: "login", status: 403, code: apperr.AuthEmailNotConfirmed, arrange: identityAnswers(apperr.AuthEmailNotConfirmed)},
		{operation: "login", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "login", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "login", status: 503, code: apperr.ServerUnavailable, arrange: identityAnswers(apperr.ServerUnavailable)},

		{operation: "login", status: 202, arrange: passwordAsksASecondStep},

		{operation: "loginSecondStep", status: 200},
		{operation: "loginSecondStep", status: 200, body: secondStepBody("bearer")},
		{operation: "loginSecondStep", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "loginSecondStep", status: 401, code: apperr.AuthInvalidSecondStep, arrange: secondStepAnswers(apperr.AuthInvalidSecondStep)},
		{operation: "loginSecondStep", status: 401, code: apperr.AuthChallengeExpired, arrange: secondStepAnswers(apperr.AuthChallengeExpired)},
		{operation: "loginSecondStep", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "loginSecondStep", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "loginSecondStep", status: 503, code: apperr.ServerUnavailable, arrange: secondStepAnswers(apperr.ServerUnavailable)},

		{operation: "login", status: 202, arrange: passwordAsksAnEnrolment},

		{operation: "startStaffEnrolment", status: 200},
		{operation: "startStaffEnrolment", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "startStaffEnrolment", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "startStaffEnrolment", status: 401, code: apperr.AuthInvalidSecondStep, arrange: secondStepAnswers(apperr.AuthInvalidSecondStep)},
		{operation: "startStaffEnrolment", status: 401, code: apperr.AuthChallengeExpired, arrange: secondStepAnswers(apperr.AuthChallengeExpired)},
		{operation: "startStaffEnrolment", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "startStaffEnrolment", status: 503, code: apperr.ServerUnavailable, arrange: secondStepAnswers(apperr.ServerUnavailable)},

		{operation: "confirmStaffEnrolment", status: 200},
		{operation: "confirmStaffEnrolment", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "confirmStaffEnrolment", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "confirmStaffEnrolment", status: 401, code: apperr.AuthInvalidSecondStep, arrange: secondStepAnswers(apperr.AuthInvalidSecondStep)},
		{operation: "confirmStaffEnrolment", status: 409, code: apperr.AuthEnrolmentNotStarted, arrange: secondStepAnswers(apperr.AuthEnrolmentNotStarted)},
		{operation: "confirmStaffEnrolment", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "confirmStaffEnrolment", status: 503, code: apperr.ServerUnavailable, arrange: secondStepAnswers(apperr.ServerUnavailable)},

		{operation: "loginSecondStep", status: 200, body: keyStepBody},

		{operation: "beginPasskeySecondStep", status: 200},
		{operation: "beginPasskeySecondStep", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "beginPasskeySecondStep", status: 401, code: apperr.AuthInvalidSecondStep, arrange: secondStepAnswers(apperr.AuthInvalidSecondStep)},
		{operation: "beginPasskeySecondStep", status: 401, code: apperr.AuthChallengeExpired, arrange: secondStepAnswers(apperr.AuthChallengeExpired)},
		{operation: "beginPasskeySecondStep", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "beginPasskeySecondStep", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "beginPasskeySecondStep", status: 503, code: apperr.ServerUnavailable, arrange: secondStepAnswers(apperr.ServerUnavailable)},

		{operation: "beginPasskeyReauthentication", status: 200},
		unauthenticated("beginPasskeyReauthentication"),
		{operation: "beginPasskeyReauthentication", status: 403, code: apperr.AuthFactorRequired, arrange: factorsAnswer(apperr.AuthFactorRequired)},
		{operation: "beginPasskeyReauthentication", status: 409, code: apperr.AuthFactorNotEnabled, arrange: factorsAnswer(apperr.AuthFactorNotEnabled)},
		{operation: "requestPasswordReset", status: 202},
		{operation: "requestPasswordReset", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "requestPasswordReset", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "requestPasswordReset", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "requestPasswordReset", status: 503, code: apperr.ServerUnavailable, arrange: identityAnswers(apperr.ServerUnavailable)},
		{operation: "confirmPasswordReset", status: 204},
		{operation: "confirmPasswordReset", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "confirmPasswordReset", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "confirmPasswordReset", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "confirmPasswordReset", status: 503, code: apperr.ServerUnavailable, arrange: identityAnswers(apperr.ServerUnavailable)},
		{operation: "confirmPasswordReset", status: 422, code: apperr.AuthInvalidResetToken, arrange: identityAnswers(apperr.AuthInvalidResetToken)},

		{operation: "beginPasskeyReauthentication", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "reauthenticate", status: 200, body: keyProofBody},
		{operation: "reauthenticate", status: 401, code: apperr.AuthInvalidSecondStep, body: keyProofBody, arrange: reauthenticationAnswers(apperr.AuthInvalidSecondStep)},
		{operation: "reauthenticate", status: 200},
		{operation: "reauthenticate", status: 400, code: apperr.RequestInvalid, body: "{"},
		unauthenticated("reauthenticate"),
		{operation: "reauthenticate", status: 401, code: apperr.AuthInvalidCredentials, arrange: reauthenticationAnswers(apperr.AuthInvalidCredentials)},
		{operation: "reauthenticate", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "reauthenticate", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "reauthenticate", status: 503, code: apperr.ServerUnavailable, arrange: reauthenticationAnswers(apperr.ServerUnavailable)},

		{operation: "getFactors", status: 200},
		unauthenticated("getFactors"),
		{operation: "getFactors", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "startTotpEnrolment", status: 200},
		unauthenticated("startTotpEnrolment"),
		{operation: "startTotpEnrolment", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "startTotpEnrolment", status: 409, code: apperr.AuthFactorAlreadyEnabled, arrange: factorsAnswer(apperr.AuthFactorAlreadyEnabled)},
		{operation: "startTotpEnrolment", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "confirmTotpEnrolment", status: 200},
		unauthenticated("confirmTotpEnrolment"),
		{operation: "confirmTotpEnrolment", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "confirmTotpEnrolment", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "confirmTotpEnrolment", status: 401, code: apperr.AuthInvalidSecondStep, arrange: factorsAnswer(apperr.AuthInvalidSecondStep)},
		{operation: "confirmTotpEnrolment", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "confirmTotpEnrolment", status: 409, code: apperr.AuthEnrolmentNotStarted, arrange: factorsAnswer(apperr.AuthEnrolmentNotStarted)},
		{operation: "confirmTotpEnrolment", status: 409, code: apperr.AuthFactorAlreadyEnabled, arrange: factorsAnswer(apperr.AuthFactorAlreadyEnabled)},
		{operation: "confirmTotpEnrolment", status: 429, code: apperr.AuthRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "confirmTotpEnrolment", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "disableTotp", status: 204},
		unauthenticated("disableTotp"),
		{operation: "disableTotp", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "disableTotp", status: 403, code: apperr.AuthFactorRequired, arrange: factorsAnswer(apperr.AuthFactorRequired)},
		{operation: "disableTotp", status: 409, code: apperr.AuthFactorNotEnabled, arrange: factorsAnswer(apperr.AuthFactorNotEnabled)},
		{operation: "disableTotp", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "regenerateRecoveryCodes", status: 200},
		unauthenticated("regenerateRecoveryCodes"),
		{operation: "regenerateRecoveryCodes", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "regenerateRecoveryCodes", status: 409, code: apperr.AuthFactorNotEnabled, arrange: factorsAnswer(apperr.AuthFactorNotEnabled)},
		{operation: "regenerateRecoveryCodes", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "beginPasskeyRegistration", status: 200},
		unauthenticated("beginPasskeyRegistration"),
		{operation: "beginPasskeyRegistration", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "beginPasskeyRegistration", status: 403, code: apperr.AuthFactorRequired, arrange: factorsAnswer(apperr.AuthFactorRequired)},
		{operation: "beginPasskeyRegistration", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "registerPasskey", status: 201},
		unauthenticated("registerPasskey"),
		{operation: "registerPasskey", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "registerPasskey", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "registerPasskey", status: 422, code: apperr.AuthPasskeyRejected, arrange: factorsAnswer(apperr.AuthPasskeyRejected)},
		{operation: "registerPasskey", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "registerPasskey", status: 403, code: apperr.AuthFactorRequired, arrange: factorsAnswer(apperr.AuthFactorRequired)},
		{operation: "registerPasskey", status: 409, code: apperr.AuthEnrolmentNotStarted, arrange: factorsAnswer(apperr.AuthEnrolmentNotStarted)},
		{operation: "registerPasskey", status: 409, code: apperr.AuthPasskeyAlreadyRegistered, arrange: factorsAnswer(apperr.AuthPasskeyAlreadyRegistered)},
		{operation: "registerPasskey", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "renamePasskey", status: 204},
		unauthenticated("renamePasskey"),
		{operation: "renamePasskey", status: 400, code: apperr.RequestInvalid, badID: true},
		{operation: "renamePasskey", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "renamePasskey", status: 404, code: apperr.AuthPasskeyNotFound, arrange: factorsAnswer(apperr.AuthPasskeyNotFound)},
		{operation: "renamePasskey", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "deletePasskey", status: 204},
		unauthenticated("deletePasskey"),
		{operation: "deletePasskey", status: 400, code: apperr.RequestInvalid, badID: true},
		{operation: "deletePasskey", status: 403, code: apperr.AuthReauthenticationRequired, arrange: factorsAnswer(apperr.AuthReauthenticationRequired)},
		{operation: "deletePasskey", status: 403, code: apperr.AuthFactorRequired, arrange: factorsAnswer(apperr.AuthFactorRequired)},
		{operation: "deletePasskey", status: 404, code: apperr.AuthPasskeyNotFound, arrange: factorsAnswer(apperr.AuthPasskeyNotFound)},
		{operation: "deletePasskey", status: 503, code: apperr.ServerUnavailable, arrange: factorsAnswer(apperr.ServerUnavailable)},

		{operation: "logout", status: 204},
		{operation: "logout", status: 204, anonymous: true, header: web},
		unauthenticated("logout"),
		{operation: "logout", status: 503, code: apperr.ServerUnavailable, arrange: func(f *fakes) { f.identity = brokenLogout{f.identity} }},

		{operation: "getMe", status: 200},
		unauthenticated("getMe"),
		{operation: "getMe", status: 500, code: apperr.ServerInternal, arrange: func(f *fakes) { f.identity = unreadableUser{f.identity} }},

		{operation: "listConnections", status: 200},
		{operation: "listConnections", status: 400, code: apperr.RequestInvalid, query: "limit=many"},
		unauthenticated("listConnections"),
		{operation: "listConnections", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},

		{operation: "getConnection", status: 200},
		{operation: "getConnection", status: 200, arrange: workflowAnswers(down)},
		{operation: "getConnection", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getConnection"),
		{operation: "getConnection", status: 404, code: apperr.ConnectionNotFound, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.New(apperr.ConnectionNotFound, "No such connection.")))},
		{operation: "getConnection", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},

		{operation: "listServiceOptions", status: 200},
		{operation: "listServiceOptions", status: 400, code: apperr.RequestInvalid, query: "source="},
		unauthenticated("listServiceOptions"),
		{operation: "listServiceOptions", status: 404, code: apperr.ConnectionNotFound, arrange: optionsAnswer(apperr.ConnectionNotFound)},
		{operation: "listServiceOptions", status: 409, code: apperr.ConnectionNeedsReauth, arrange: optionsAnswer(apperr.ConnectionNeedsReauth)},
		{operation: "listServiceOptions", status: 422, code: apperr.OptionsUnknownSource, arrange: optionsAnswer(apperr.OptionsUnknownSource)},
		{operation: "listServiceOptions", status: 422, code: apperr.ProviderRejected, arrange: optionsAnswer(apperr.ProviderRejected)},
		{operation: "listServiceOptions", status: 429, code: apperr.ProviderRateLimited, arrange: optionsAnswer(apperr.ProviderRateLimited), sends: "Retry-After"},
		{operation: "listServiceOptions", status: 503, code: apperr.ProviderUnavailable, arrange: optionsAnswer(apperr.ProviderUnavailable)},
		{operation: "listServiceOptions", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},
		{operation: "listServiceOptions", status: 500, code: apperr.ServerInternal, arrange: connectorAnswers(status.Error(codes.Internal, "bug"))},

		{operation: "startConnection", status: 200},
		{operation: "startConnection", status: 400, code: apperr.RequestInvalid, body: "{"},
		unauthenticated("startConnection"),
		{operation: "startConnection", status: 422, code: apperr.RequestValidationFailed, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.Invalid(apperr.Field{Pointer: "/serviceId", Code: apperr.ConnectionUnknownService})))},
		{operation: "startConnection", status: 503, code: apperr.ProviderUnavailable, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.New(apperr.ProviderUnavailable, "not registered")))},
		{operation: "startConnection", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},
		{operation: "startConnection", status: 500, code: apperr.ServerInternal, arrange: connectorAnswers(status.Error(codes.Internal, "broken"))},

		{operation: "deleteConnection", status: 204},
		{operation: "deleteConnection", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("deleteConnection"),
		{operation: "deleteConnection", status: 404, code: apperr.ConnectionNotFound, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.New(apperr.ConnectionNotFound, "No such connection.")))},
		{operation: "deleteConnection", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "finishConnection", status: 200},
		{operation: "finishConnection", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "finishConnection", status: 400, code: apperr.ConnectionInvalidState, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.New(apperr.ConnectionInvalidState, "used")))},
		unauthenticated("finishConnection"),
		{operation: "finishConnection", status: 422, code: apperr.RequestValidationFailed, body: `{"ticket":""}`},
		{operation: "finishConnection", status: 502, code: apperr.ConnectionExchangeFailed, arrange: connectorAnswers(apperr.ToGRPC("area.connector",
			apperr.New(apperr.ConnectionExchangeFailed, "refused")))},
		{operation: "finishConnection", status: 503, code: apperr.ServerUnavailable, arrange: connectorAnswers(down)},
		{operation: "finishConnection", status: 500, code: apperr.ServerInternal, arrange: connectorAnswers(status.Error(codes.Internal, "broken"))},

		{operation: "oauthCallback", status: 303},
		{operation: "oauthCallback", status: 303, anonymous: true, arrange: func(f *fakes) {
			f.connector = fakeConnector{fakeConnections: &fakeConnections{appURL: "area://services?ticket=t"}}
		}},
		{operation: "oauthCallback", status: 303, anonymous: true},
		{operation: "oauthCallback", status: 303, arrange: connectorAnswers(down)},
		{operation: "oauthCallback", status: 400, code: apperr.RequestInvalid, query: "state=a&state=b"},

		{operation: "listWorkflows", status: 200},
		{operation: "listWorkflows", status: 200, query: "q=release&state=attention&serviceId=github"},
		{operation: "listWorkflows", status: 400, code: apperr.RequestInvalid, query: "limit=many"},
		{operation: "listWorkflows", status: 400, code: apperr.RequestInvalid, query: "state=broken"},
		unauthenticated("listWorkflows"),
		{operation: "listWorkflows", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "createWorkflow", status: 201},
		{operation: "createWorkflow", status: 400, code: apperr.RequestInvalid, body: "{"},
		unauthenticated("createWorkflow"),
		{operation: "createWorkflow", status: 409, code: apperr.IdempotencyKeyReused, arrange: workflowAnswers(keyReused)},
		{operation: "createWorkflow", status: 409, code: apperr.WorkflowServiceNotConnected, arrange: workflowAnswers(notConnected(t))},
		{operation: "createWorkflow", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "createWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "getWorkflow", status: 200},
		{operation: "getWorkflow", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getWorkflow"),
		{operation: "getWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "getWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "updateWorkflow", status: 200},
		{operation: "updateWorkflow", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("updateWorkflow"),
		{operation: "updateWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "updateWorkflow", status: 409, code: apperr.WorkflowServiceNotConnected, arrange: workflowAnswers(notConnected(t))},
		{operation: "updateWorkflow", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "updateWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "setWorkflowEnabled", status: 200},
		{operation: "setWorkflowEnabled", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("setWorkflowEnabled"),
		{operation: "setWorkflowEnabled", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "setWorkflowEnabled", status: 409, code: apperr.WorkflowServiceNotConnected, arrange: workflowAnswers(notConnected(t))},
		{operation: "setWorkflowEnabled", status: 422, code: apperr.RequestValidationFailed, body: `{}`},
		{operation: "setWorkflowEnabled", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "duplicateWorkflow", status: 201, sends: "Location"},
		{operation: "duplicateWorkflow", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("duplicateWorkflow"),
		{operation: "duplicateWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "duplicateWorkflow", status: 409, code: apperr.IdempotencyKeyReused, arrange: workflowAnswers(keyReused)},
		{operation: "duplicateWorkflow", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "duplicateWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "listWorkflowVersions", status: 200},
		{operation: "listWorkflowVersions", status: 400, code: apperr.RequestInvalid, query: "limit=many"},
		unauthenticated("listWorkflowVersions"),
		{operation: "listWorkflowVersions", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "listWorkflowVersions", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "getWorkflowVersion", status: 200},
		{operation: "getWorkflowVersion", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getWorkflowVersion"),
		{operation: "getWorkflowVersion", status: 404, code: apperr.WorkflowVersionNotFound, arrange: workflowAnswers(noVersion)},
		{operation: "getWorkflowVersion", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "restoreWorkflowVersion", status: 200},
		{operation: "restoreWorkflowVersion", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("restoreWorkflowVersion"),
		{operation: "restoreWorkflowVersion", status: 404, code: apperr.WorkflowVersionNotFound, arrange: workflowAnswers(noVersion)},
		{operation: "restoreWorkflowVersion", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "restoreWorkflowVersion", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "deleteWorkflow", status: 204},
		{operation: "deleteWorkflow", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("deleteWorkflow"),
		{operation: "deleteWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "deleteWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "importWorkflow", status: 200, body: `{"file":{},"dryRun":true}`},
		{operation: "importWorkflow", status: 201},
		{operation: "importWorkflow", status: 400, code: apperr.RequestInvalid, body: "{"},
		unauthenticated("importWorkflow"),
		{operation: "importWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "importWorkflow", status: 409, code: apperr.IdempotencyKeyReused, arrange: workflowAnswers(keyReused)},
		{operation: "importWorkflow", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "importWorkflow", status: 422, code: apperr.RequestValidationFailed, body: `{"file":"{}"}`},
		{operation: "importWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "listTemplates", status: 200},
		{operation: "listTemplates", status: 200, query: "q=spotify&category=music&serviceId=discord&limit=5&cursor=a"},
		{operation: "listTemplates", status: 400, code: apperr.RequestInvalid, query: "category=Dev"},
		{operation: "listTemplates", status: 400, code: apperr.RequestInvalid, query: "q=" + strings.Repeat("a", 101)},
		unauthenticated("listTemplates"),
		{operation: "listTemplates", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "getTemplate", status: 200},
		{operation: "getTemplate", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getTemplate"),
		{operation: "getTemplate", status: 404, code: apperr.StoreNotFound, arrange: workflowAnswers(noTemplate)},
		{operation: "getTemplate", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "installTemplate", status: 201},
		{operation: "installTemplate", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "installTemplate", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("installTemplate"),
		{operation: "installTemplate", status: 404, code: apperr.StoreNotFound, arrange: workflowAnswers(noTemplate)},
		{operation: "installTemplate", status: 409, code: apperr.IdempotencyKeyReused, arrange: workflowAnswers(keyReused)},
		{operation: "installTemplate", status: 422, code: apperr.RequestValidationFailed, arrange: workflowAnswers(refusedGraph(t))},
		{operation: "installTemplate", status: 422, code: apperr.RequestValidationFailed, body: `{"language":"de"}`},
		{operation: "installTemplate", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "exportWorkflow", status: 200},
		{operation: "exportWorkflow", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("exportWorkflow"),
		{operation: "exportWorkflow", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "exportWorkflow", status: 503, code: apperr.ServerUnavailable, arrange: workflowAnswers(down)},

		{operation: "listRuns", status: 200},
		{operation: "listRuns", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("listRuns"),
		{operation: "listRuns", status: 404, code: apperr.WorkflowNotFound, arrange: workflowAnswers(noWorkflow)},
		{operation: "listRuns", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.EngineUnavailable, "retry later")))},

		{operation: "listAllRuns", status: 200},
		{operation: "listAllRuns", status: 200, query: "status=failed&status=expired&group=attention&from=2026-12-01T00:00:00%2B01:00&to=2026-12-23T00:00:00Z&limit=50&workflowId=" + workflowID},
		{operation: "listAllRuns", status: 200, arrange: func(f *fakes) { f.workflows.versions = nil }},
		{operation: "listAllRuns", status: 200, arrange: func(f *fakes) { f.workflows.describeErr = down }},
		{operation: "listAllRuns", status: 400, code: apperr.RequestInvalid, query: "status=lost"},
		{operation: "listAllRuns", status: 400, code: apperr.RequestInvalid, query: "group=lost"},
		{operation: "listAllRuns", status: 400, code: apperr.RequestInvalid, query: "from=yesterday"},
		{operation: "listAllRuns", status: 400, code: apperr.RequestInvalid, query: "q="},
		{operation: "listAllRuns", status: 400, code: apperr.RequestInvalid, query: "q=%ff"},
		unauthenticated("listAllRuns"),
		{operation: "listAllRuns", status: 422, code: apperr.RequestValidationFailed, arrange: engineAnswers(invalidPeriod)},
		{operation: "listAllRuns", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},
		{operation: "listAllRuns", status: 503, code: apperr.ServerUnavailable, query: "q=a", arrange: workflowAnswers(down)},

		{operation: "countRuns", status: 200},
		{operation: "countRuns", status: 200, query: "q=a&from=2026-12-01T00:00:00Z&to=2026-12-23T00:00:00Z&workflowId=" + workflowID},
		{operation: "countRuns", status: 400, code: apperr.RequestInvalid, query: "workflowId=x"},
		unauthenticated("countRuns"),
		{operation: "countRuns", status: 422, code: apperr.RequestValidationFailed, arrange: engineAnswers(invalidPeriod)},
		{operation: "countRuns", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "getRunStats", status: 200},
		{operation: "getRunStats", status: 200, query: "from=2026-12-01&to=2026-12-23&workflowId=" + workflowID},
		{operation: "getRunStats", status: 400, code: apperr.RequestInvalid, query: "from=yesterday"},
		unauthenticated("getRunStats"),
		{operation: "getRunStats", status: 404, code: apperr.WorkflowNotFound, query: "workflowId=" + workflowID, arrange: workflowAnswers(noWorkflow)},
		{operation: "getRunStats", status: 422, code: apperr.RequestValidationFailed, arrange: engineAnswers(invalidPeriod)},
		{operation: "getRunStats", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "startRun", status: 202, body: `{"triggerValues":{"title":"Bug","count":2}}`, sends: "Location"},
		{operation: "startRun", status: 202, body: "{}", header: map[string]string{"Idempotency-Key": "k"}, sends: "Location"},
		{operation: "startRun", status: 400, code: apperr.RequestInvalid, body: "{"},
		{operation: "startRun", status: 400, code: apperr.RequestInvalid, body: "{}", header: map[string]string{"Idempotency-Key": "\xff"}},
		{operation: "startRun", status: 400, code: apperr.RequestInvalid, body: "{}", badID: true},
		{operation: "startRun", status: 401, code: apperr.AuthUnauthenticated, body: "{}", anonymous: true},
		{operation: "startRun", status: 404, code: apperr.WorkflowNotFound, body: "{}", arrange: workflowAnswers(noWorkflow)},
		{operation: "startRun", status: 409, code: apperr.WorkflowDisabled, body: "{}", arrange: workflowAnswers(
			apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowDisabled, "disabled")))},
		{operation: "startRun", status: 409, code: apperr.IdempotencyKeyReused, body: "{}", header: map[string]string{"Idempotency-Key": "k"}, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.IdempotencyKeyReused, "another run")))},
		{operation: "startRun", status: 422, code: apperr.RequestValidationFailed, body: `{"triggerValues":"x"}`},
		{operation: "startRun", status: 422, code: apperr.RequestValidationFailed, body: `{"triggerValues":{"nope":1}}`, arrange: workflowAnswers(
			apperr.ToGRPC("area.workflow", apperr.Invalid(apperr.Field{Pointer: "/triggerValues/nope", Code: apperr.ValidationInvalid})))},
		{operation: "startRun", status: 429, code: apperr.RunRateLimited, body: "{}", arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "startRun", status: 503, code: apperr.ServerUnavailable, body: "{}", arrange: engineAnswers(down)},

		{operation: "listDeadLetters", status: 200, query: "limit=5&cursor=c"},
		{operation: "listDeadLetters", status: 400, code: apperr.RequestInvalid, query: "limit=101"},
		{operation: "listDeadLetters", status: 400, code: apperr.RequestInvalid, query: "cursor=%ff"},
		unauthenticated("listDeadLetters"),
		{operation: "listDeadLetters", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "getDeadLetter", status: 200},
		{operation: "getDeadLetter", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getDeadLetter"),
		{operation: "getDeadLetter", status: 404, code: apperr.DeadLetterNotFound, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.DeadLetterNotFound, "no such dead letter")))},
		{operation: "getDeadLetter", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "listReviews", status: 200, query: "limit=5&cursor=c&status=decided"},
		{operation: "listReviews", status: 400, code: apperr.RequestInvalid, query: "status=approved"},
		{operation: "listReviews", status: 400, code: apperr.RequestInvalid, query: "cursor=%ff"},
		unauthenticated("listReviews"),
		{operation: "listReviews", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "getReview", status: 200},
		{operation: "getReview", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getReview"),
		{operation: "getReview", status: 404, code: apperr.ReviewNotFound, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewNotFound, "no such review")))},
		{operation: "getReview", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "approveReview", status: 200, anonymous: true, header: web},
		{operation: "approveReview", status: 400, code: apperr.RequestInvalid, badID: true, anonymous: true, header: web},
		unauthenticated("approveReview"),
		{operation: "approveReview", status: 403, code: apperr.AuthForbidden},
		{operation: "approveReview", status: 404, code: apperr.ReviewNotFound, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewNotFound, "no such review")))},
		{operation: "approveReview", status: 409, code: apperr.ReviewAlreadyDecided, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewAlreadyDecided, "decided")))},
		{operation: "approveReview", status: 409, code: apperr.ReviewExpired, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewExpired, "expired")))},
		{operation: "approveReview", status: 503, code: apperr.ServerUnavailable, anonymous: true, header: web, arrange: engineAnswers(down)},
		{operation: "approveReview", status: 200, body: "{}", anonymous: true, header: web},
		{operation: "approveReview", status: 422, code: apperr.RequestValidationFailed, body: `{"value":""}`, anonymous: true, header: web},
		{operation: "approveReview", status: 422, code: apperr.RequestValidationFailed, body: `{"value":" "}`, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.Invalid(apperr.Field{Pointer: "/value", Code: apperr.ValidationRequired})))},

		{operation: "rejectReview", status: 200, anonymous: true, header: web},
		{operation: "rejectReview", status: 400, code: apperr.RequestInvalid, badID: true, anonymous: true, header: web},
		unauthenticated("rejectReview"),
		{operation: "rejectReview", status: 403, code: apperr.AuthForbidden},
		{operation: "rejectReview", status: 404, code: apperr.ReviewNotFound, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewNotFound, "no such review")))},
		{operation: "rejectReview", status: 409, code: apperr.ReviewAlreadyDecided, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewAlreadyDecided, "decided")))},
		{operation: "rejectReview", status: 409, code: apperr.ReviewExpired, anonymous: true, header: web, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.ReviewExpired, "expired")))},
		{operation: "rejectReview", status: 503, code: apperr.ServerUnavailable, anonymous: true, header: web, arrange: engineAnswers(down)},

		{operation: "replayRun", status: 202, header: map[string]string{"Idempotency-Key": "k"}, sends: "Location"},
		{operation: "replayRun", status: 400, code: apperr.RequestInvalid, badID: true},
		{operation: "replayRun", status: 400, code: apperr.RequestInvalid, header: map[string]string{"Idempotency-Key": "\xff"}},
		unauthenticated("replayRun"),
		{operation: "replayRun", status: 404, code: apperr.RunNotFound, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.RunNotFound, "not found")))},
		{operation: "replayRun", status: 409, code: apperr.RunNotReplayable, arrange: replayAnswers(apperr.RunNotReplayable)},
		{operation: "replayRun", status: 409, code: apperr.RunAlreadyReplayed, arrange: replayAnswers(apperr.RunAlreadyReplayed)},
		{operation: "replayRun", status: 409, code: apperr.RunNotReplayable, arrange: func(f *fakes) { f.workflows = &fakeWorkflows{} }},
		{operation: "replayRun", status: 429, code: apperr.RunRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "replayRun", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "replayDeadLetter", status: 202, header: map[string]string{"Idempotency-Key": "k"}, sends: "Location"},
		{operation: "replayDeadLetter", status: 400, code: apperr.RequestInvalid, badID: true},
		{operation: "replayDeadLetter", status: 400, code: apperr.RequestInvalid, header: map[string]string{"Idempotency-Key": "\xff"}},
		unauthenticated("replayDeadLetter"),
		{operation: "replayDeadLetter", status: 404, code: apperr.DeadLetterNotFound, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.DeadLetterNotFound, "not found")))},
		{operation: "replayDeadLetter", status: 409, code: apperr.RunNotReplayable, arrange: replayAnswers(apperr.RunNotReplayable)},
		{operation: "replayDeadLetter", status: 409, code: apperr.RunAlreadyReplayed, arrange: replayAnswers(apperr.RunAlreadyReplayed)},
		{operation: "replayDeadLetter", status: 409, code: apperr.RunNotReplayable, arrange: func(f *fakes) { f.workflows = &fakeWorkflows{} }},
		{operation: "replayDeadLetter", status: 429, code: apperr.RunRateLimited, arrange: tooManyAttempts, sends: "Retry-After"},
		{operation: "replayDeadLetter", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},

		{operation: "getRun", status: 200},
		{operation: "getRun", status: 304, header: map[string]string{"If-None-Match": "*"}},
		{operation: "getRun", status: 400, code: apperr.RequestInvalid, badID: true},
		unauthenticated("getRun"),
		{operation: "getRun", status: 404, code: apperr.RunNotFound, arrange: engineAnswers(
			apperr.ToGRPC("area.engine", apperr.New(apperr.RunNotFound, "no such run")))},
		{operation: "getRun", status: 503, code: apperr.ServerUnavailable, arrange: engineAnswers(down)},
	}
}

// route is where the contract puts an operation.
type route struct {
	method, path string
	operation    *openapi3.Operation
}

func operations(t *testing.T) map[string]route {
	t.Helper()
	all := map[string]route{}
	for path, item := range loadDocument(t).Paths.Map() {
		for method, operation := range item.Operations() {
			all[operation.OperationID] = route{method, path, operation}
		}
	}
	return all
}

var pathParameter = regexp.MustCompile(`\{[^}]+\}`)

// request builds the request of c for the route of its operation.
func (c contractCase) request(t *testing.T, to route) *http.Request {
	t.Helper()
	id := workflowID
	if c.badID {
		id = "not-a-uuid"
		if strings.Contains(to.path, "{slug}") {
			id = "Not_a_slug"
		}
	}
	query := c.query
	if c.operation == "listServiceOptions" {
		id, query = "github", cmp.Or(query, "source=github.repositories")
	}
	url := pathParameter.ReplaceAllString(strings.ReplaceAll(to.path, "{version}", "1"), id)
	if query == "" && c.operation == "oauthCallback" {
		query = "state=a&code=b"
	}
	if query != "" {
		url += "?" + query
	}
	body := cmp.Or(c.body, validBodies[c.operation], requestBodies[c.operation])
	req := httptest.NewRequestWithContext(t.Context(), to.method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if !c.anonymous {
		req.Header.Set("Authorization", "Bearer live")
	}
	for name, value := range c.header {
		req.Header.Set(name, value)
	}
	return req
}

// Each response of the gateway is checked against the contract by serveRequest.
func TestResponsesMatchContract(t *testing.T) {
	router := loadContract(t)
	routes := operations(t)
	for _, c := range contractCases(t) {
		t.Run(fmt.Sprintf("%s %d %s", c.operation, c.status, c.code), func(t *testing.T) {
			to, known := routes[c.operation]
			if !known {
				t.Fatalf("the contract has no operation %q", c.operation)
			}
			f := workingFakes(t)
			if c.arrange != nil {
				c.arrange(f)
			}
			server := httpapi.NewServer(f.health, f.identity, time.Second, f.connector, time.Second, f.workflows, time.Second, f.runs, time.Second, oauthSettings, f.limits).
				WithFiles(fakeFiles{f.workflows}).WithTemplates(fakeTemplates{f.workflows})
			req := c.request(t, to)
			// serveRequest skips a request that matches no route of the contract.
			if found, _, err := router.FindRoute(req); err != nil || found.Operation.OperationID != c.operation {
				t.Fatalf("%s %s is not %s: %v", req.Method, req.URL, c.operation, err)
			}
			res := serveRequest(t, router, server, req)
			if res.status != c.status {
				t.Fatalf("status %d, want %d: %s", res.status, c.status, res.body)
			}
			if c.code != "" {
				assertProblem(t, res, c.status, string(c.code))
			}
			if c.sends != "" && res.header.Get(c.sends) == "" {
				t.Errorf("no %s header", c.sends)
			}
		})
	}
}

// A route or a status added to the contract cannot go unchecked.
func TestEveryResponseOfTheContractHasACase(t *testing.T) {
	routes := operations(t)
	covered := map[string]map[string]bool{}
	for _, c := range contractCases(t) {
		to, known := routes[c.operation]
		if !known {
			t.Errorf("case of the unknown operation %q", c.operation)
			continue
		}
		response := strconv.Itoa(c.status)
		if to.operation.Responses.Status(c.status) == nil {
			response = "default"
		}
		if covered[c.operation] == nil {
			covered[c.operation] = map[string]bool{}
		}
		covered[c.operation][response] = true
	}
	for _, id := range slices.Sorted(maps.Keys(routes)) {
		for _, response := range slices.Sorted(maps.Keys(routes[id].operation.Responses.Map())) {
			switch excluded := slices.Contains(unreachable[id], response); {
			case !covered[id][response] && !excluded:
				t.Errorf("%s: no case for its %s response", id, response)
			case covered[id][response] && excluded:
				t.Errorf("%s: its %s response has a case, remove it from unreachable", id, response)
			}
		}
	}
}

// A code cannot stay listed for a response that left the contract.
func TestEveryListedCodeHasADeclaredResponse(t *testing.T) {
	routes := operations(t)
	for id, byStatus := range operationCodes {
		for code := range byStatus {
			if to, known := routes[id]; !known || to.operation.Responses.Status(code) == nil {
				t.Errorf("operationCodes: the contract declares no %d response for %q", code, id)
			}
		}
	}
}

// The check itself must refuse what the contract does not describe.
func TestADivergenceFromTheContractIsReported(t *testing.T) {
	router := loadContract(t)
	routes := operations(t)
	const me = `{"id":"0198c0de-0000-7000-8000-000000000000","email":"ada@example.org","emailConfirmed":true,"createdAt":"2026-12-13T12:00:00Z","secondStep":{"enabled":false}}`
	problem := func(status int, code string) string {
		return fmt.Sprintf(`{"type":"about:blank","title":"t","status":%d,"code":%q}`, status, code)
	}
	// reply is a response as the gateway would write it, with the headers given on top.
	reply := func(status int, contentType, body string, headers ...string) response {
		header := http.Header{}
		for name, value := range transportHeaders {
			header.Set(name, value)
		}
		header.Set("X-Request-ID", "r")
		if contentType != "" {
			header.Set("Content-Type", contentType)
		}
		for i := 0; i+1 < len(headers); i += 2 {
			header.Set(headers[i], headers[i+1])
		}
		return response{status: status, header: header, body: []byte(body)}
	}
	const jsonType, problemType = "application/json", "application/problem+json"

	for name, tt := range map[string]struct {
		operation string
		res       response
		described bool
	}{
		"described success":            {"getMe", reply(200, jsonType, me), true},
		"described error":              {"getMe", reply(401, problemType, problem(401, "auth.unauthenticated")), true},
		"common error under default":   {"getMe", reply(503, problemType, problem(503, "server.unavailable")), true},
		"status not listed":            {"getMe", reply(404, problemType, problem(404, "workflow.not_found")), false},
		"common code, another status":  {"getMe", reply(418, problemType, problem(418, "server.internal")), false},
		"success status not listed":    {"getMe", reply(202, jsonType, me), false},
		"problem with another status":  {"getMe", reply(401, problemType, problem(403, "auth.unauthenticated")), false},
		"header not declared":          {"getMe", reply(200, jsonType, me, "X-Debug", "1"), false},
		"transport header changed":     {"getMe", reply(200, jsonType, me, "Cache-Control", "public"), false},
		"property not declared":        {"getMe", reply(200, jsonType, strings.Replace(me, "{", `{"password":"x",`, 1)), false},
		"property missing":             {"getMe", reply(200, jsonType, `{}`), false},
		"format not respected":         {"getMe", reply(200, jsonType, strings.Replace(me, "ada@example.org", "ada", 1)), false},
		"content type not declared":    {"getMe", reply(200, "text/plain", me), false},
		"body where none is described": {"deleteWorkflow", reply(204, "", `{}`), false},
		"304 without its ETag":         {"getAbout", reply(304, "", "", "Cache-Control", "no-cache"), false},
		"304 on an operation without":  {"getMe", reply(304, "", ""), false},
		"code of the operation":        {"startConnection", reply(503, problemType, problem(503, "provider.unavailable")), true},
		"code on a status not listed":  {"startConnection", reply(429, problemType, problem(429, "provider.unavailable")), false},
		"code of another operation":    {"getMe", reply(503, problemType, problem(503, "provider.unavailable")), false},
		"common code not found":        {"getMe", reply(404, problemType, problem(404, "request.not_found")), true},

		"listed status, another code":   {"getMe", reply(401, problemType, problem(401, "workflow.not_found")), false},
		"listed status, code elsewhere": {"register", reply(422, problemType, problem(422, "idempotency.key_reused")), false},
		"problem with a parameter":      {"getMe", reply(401, problemType+"; charset=utf-8", problem(401, "workflow.not_found")), false},

		"absolute URI":             {"startConnection", reply(200, jsonType, `{"authorizationUrl":"https://provider.example/a"}`), true},
		"URI that is not absolute": {"startConnection", reply(200, jsonType, `{"authorizationUrl":"/authorize"}`), false},
		"unreadable URI reference": {"getMe", reply(401, problemType, strings.Replace(problem(401, "auth.unauthenticated"), "{", `{"instance":"%zz",`, 1)), false},
	} {
		t.Run(name, func(t *testing.T) {
			req := contractCase{operation: tt.operation}.request(t, routes[tt.operation])
			found, params, err := router.FindRoute(req)
			if err != nil {
				t.Fatal(err)
			}
			got := divergences(t.Context(), req, found, params, tt.res)
			if (len(got) == 0) != tt.described {
				t.Errorf("divergences %q, described = %v", got, tt.described)
			}
		})
	}
}
