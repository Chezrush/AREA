// Package apperr is the one error model of the services: a stable code, mapped
// to exactly one gRPC status and one HTTP status (contract §§ 6 and 7).
package apperr

import (
	"context"
	"errors"
	"net/http"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
	"google.golang.org/protobuf/types/known/durationpb"
)

// Code is the stable machine code of an error, which clients translate.
type Code string

// Codes common to every operation.
const (
	RequestInvalid          Code = "request.invalid"
	RequestNotFound         Code = "request.not_found"
	RequestValidationFailed Code = "request.validation_failed"
	RequestCanceled         Code = "request.canceled"
	ServerInternal          Code = "server.internal"
	ServerNotImplemented    Code = "server.not_implemented"
	ServerUnavailable       Code = "server.unavailable"
)

// Codes of the public API and of the internal services.
const (
	AuthUnauthenticated          Code = "auth.unauthenticated"
	AuthInvalidCredentials       Code = "auth.invalid_credentials" //nolint:gosec // G101: an error code, not a credential
	AuthForbidden                Code = "auth.forbidden"
	AuthEmailNotConfirmed        Code = "auth.email_not_confirmed"
	AuthInvalidConfirmationToken Code = "auth.invalid_confirmation_token" //nolint:gosec // G101: an error code, not a credential
	AuthInvalidResetToken        Code = "auth.invalid_reset_token"        //nolint:gosec // G101: an error code, not a credential
	AuthRateLimited              Code = "auth.rate_limited"
	AuthReauthenticationRequired Code = "auth.reauthentication_required"
	AuthInvalidSecondStep        Code = "auth.invalid_second_step"
	AuthChallengeExpired         Code = "auth.challenge_expired"
	AuthFactorAlreadyEnabled     Code = "auth.factor_already_enabled"
	AuthFactorNotEnabled         Code = "auth.factor_not_enabled"
	AuthEnrolmentNotStarted      Code = "auth.enrolment_not_started"
	AuthFactorRequired           Code = "auth.factor_required"
	AuthPasskeyRejected          Code = "auth.passkey_rejected"           //nolint:gosec // G101: an error code, not a credential
	AuthPasskeyAlreadyRegistered Code = "auth.passkey_already_registered" //nolint:gosec // G101: an error code, not a credential
	AuthPasskeyNotFound          Code = "auth.passkey_not_found"          //nolint:gosec // G101: an error code, not a credential
	ConnectionNotFound           Code = "connection.not_found"
	ConnectionNeedsReauth        Code = "connection.needs_reauth"
	ConnectionInvalidState       Code = "connection.invalid_state"
	ConnectionConsentRefused     Code = "connection.consent_refused"
	ConnectionExchangeFailed     Code = "connection.exchange_failed"
	WorkflowNotFound             Code = "workflow.not_found"
	WorkflowVersionNotFound      Code = "workflow.version_not_found"
	WorkflowLimitReached         Code = "workflow.limit_reached"
	WorkflowServiceNotConnected  Code = "workflow.service_not_connected"
	WorkflowUnknownComponent     Code = "workflow.unknown_component"
	WorkflowInvalidParam         Code = "workflow.invalid_param"
	WorkflowDisabled             Code = "workflow.disabled"
	OptionsUnknownSource         Code = "options.unknown_source"
	ImportInvalidFormat          Code = "import.invalid_format"
	ImportUnsupportedVersion     Code = "import.unsupported_version"
	ImportIntegrityFailed        Code = "import.integrity_failed"
	ImportServiceMissing         Code = "import.service_missing"
	StoreNotFound                Code = "store.not_found"
	StoreServiceMissing          Code = "store.service_missing"
	RunNotFound                  Code = "run.not_found"
	RunNotReplayable             Code = "run.not_replayable"
	RunAlreadyReplayed           Code = "run.already_replayed"
	DeadLetterNotFound           Code = "dead_letter.not_found"
	ReviewNotFound               Code = "review.not_found"
	ReviewAlreadyDecided         Code = "review.already_decided"
	ReviewExpired                Code = "review.expired"
	RunRateLimited               Code = "run.rate_limited"
	HookNotFound                 Code = "hook.not_found"
	HookInvalidID                Code = "hook.invalid_id"
	EventInvalid                 Code = "event.invalid"
	EngineUnavailable            Code = "engine.unavailable"
	ProviderRejected             Code = "provider.rejected"
	ProviderRateLimited          Code = "provider.rate_limited"
	ProviderUnavailable          Code = "provider.unavailable"
	IdempotencyKeyReused         Code = "idempotency.key_reused"
	IdempotencyInProgress        Code = "idempotency.in_progress"
	WebhookInvalidSignature      Code = "webhook.invalid_signature"
)

// Codes of one invalid value, carried by the errors of a request.validation_failed.
const (
	AuthEmailTaken           Code = "auth.email_taken"
	ConnectionUnknownService Code = "connection.unknown_service"
	ConnectionUnknownReturn  Code = "connection.unknown_return"
	ValidationRequired       Code = "validation.required"
	ValidationFormat         Code = "validation.format"
	ValidationTooShort       Code = "validation.too_short"
	ValidationTooLong        Code = "validation.too_long"
	ValidationInvalid        Code = "validation.invalid"
	WorkflowNoTrigger        Code = "workflow.no_trigger"
	WorkflowSecondTrigger    Code = "workflow.second_trigger"
	WorkflowSecondCondition  Code = "workflow.second_condition"
	WorkflowMerge            Code = "workflow.merge"
	WorkflowCycle            Code = "workflow.cycle"
	WorkflowUnreachableNode  Code = "workflow.unreachable_node"
	WorkflowInvalidEdge      Code = "workflow.invalid_edge"
	WorkflowInvalidReference Code = "workflow.invalid_reference"
	WorkflowInvalidNodeID    Code = "workflow.invalid_node_id"
	TemplateSyntax           Code = "template.syntax"
)

type mapping struct {
	grpc codes.Code
	http int
}

// table is the only place where a code gets its statuses. It is never written
// after start-up.
var table = map[Code]mapping{
	RequestInvalid:          {codes.InvalidArgument, http.StatusBadRequest},
	RequestNotFound:         {codes.NotFound, http.StatusNotFound},
	RequestValidationFailed: {codes.InvalidArgument, http.StatusUnprocessableEntity},
	RequestCanceled:         {codes.Canceled, http.StatusInternalServerError},
	ServerInternal:          {codes.Internal, http.StatusInternalServerError},
	ServerNotImplemented:    {codes.Unimplemented, http.StatusNotImplemented},
	ServerUnavailable:       {codes.Unavailable, http.StatusServiceUnavailable},

	AuthUnauthenticated:          {codes.Unauthenticated, http.StatusUnauthorized},
	AuthInvalidCredentials:       {codes.Unauthenticated, http.StatusUnauthorized},
	AuthForbidden:                {codes.PermissionDenied, http.StatusForbidden},
	AuthEmailNotConfirmed:        {codes.PermissionDenied, http.StatusForbidden},
	AuthInvalidConfirmationToken: {codes.InvalidArgument, http.StatusUnprocessableEntity},
	AuthInvalidResetToken:        {codes.InvalidArgument, http.StatusUnprocessableEntity},
	AuthRateLimited:              {codes.ResourceExhausted, http.StatusTooManyRequests},
	AuthReauthenticationRequired: {codes.PermissionDenied, http.StatusForbidden},
	AuthInvalidSecondStep:        {codes.Unauthenticated, http.StatusUnauthorized},
	AuthChallengeExpired:         {codes.Unauthenticated, http.StatusUnauthorized},
	AuthFactorAlreadyEnabled:     {codes.FailedPrecondition, http.StatusConflict},
	AuthFactorNotEnabled:         {codes.FailedPrecondition, http.StatusConflict},
	AuthEnrolmentNotStarted:      {codes.FailedPrecondition, http.StatusConflict},
	AuthFactorRequired:           {codes.PermissionDenied, http.StatusForbidden},
	AuthPasskeyRejected:          {codes.InvalidArgument, http.StatusUnprocessableEntity},
	AuthPasskeyAlreadyRegistered: {codes.FailedPrecondition, http.StatusConflict},
	AuthPasskeyNotFound:          {codes.NotFound, http.StatusNotFound},
	ConnectionNotFound:           {codes.NotFound, http.StatusNotFound},
	ConnectionNeedsReauth:        {codes.FailedPrecondition, http.StatusConflict},
	ConnectionInvalidState:       {codes.InvalidArgument, http.StatusBadRequest},
	ConnectionConsentRefused:     {codes.InvalidArgument, http.StatusBadRequest},
	ConnectionExchangeFailed:     {codes.FailedPrecondition, http.StatusBadGateway},
	WorkflowNotFound:             {codes.NotFound, http.StatusNotFound},
	WorkflowVersionNotFound:      {codes.NotFound, http.StatusNotFound},
	WorkflowServiceNotConnected:  {codes.FailedPrecondition, http.StatusConflict},
	WorkflowLimitReached:         {codes.FailedPrecondition, http.StatusConflict},
	WorkflowUnknownComponent:     {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowInvalidParam:         {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowDisabled:             {codes.FailedPrecondition, http.StatusConflict},
	OptionsUnknownSource:         {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ImportInvalidFormat:          {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ImportUnsupportedVersion:     {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ImportIntegrityFailed:        {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ImportServiceMissing:         {codes.InvalidArgument, http.StatusUnprocessableEntity},
	StoreNotFound:                {codes.NotFound, http.StatusNotFound},
	StoreServiceMissing:          {codes.InvalidArgument, http.StatusUnprocessableEntity},
	RunNotFound:                  {codes.NotFound, http.StatusNotFound},
	RunNotReplayable:             {codes.FailedPrecondition, http.StatusConflict},
	RunAlreadyReplayed:           {codes.FailedPrecondition, http.StatusConflict},
	DeadLetterNotFound:           {codes.NotFound, http.StatusNotFound},
	ReviewNotFound:               {codes.NotFound, http.StatusNotFound},
	ReviewAlreadyDecided:         {codes.FailedPrecondition, http.StatusConflict},
	ReviewExpired:                {codes.FailedPrecondition, http.StatusConflict},
	RunRateLimited:               {codes.ResourceExhausted, http.StatusTooManyRequests},
	HookNotFound:                 {codes.NotFound, http.StatusNotFound},
	HookInvalidID:                {codes.InvalidArgument, http.StatusBadRequest},
	EventInvalid:                 {codes.InvalidArgument, http.StatusBadRequest},
	EngineUnavailable:            {codes.Unavailable, http.StatusServiceUnavailable},
	ProviderRejected:             {codes.FailedPrecondition, http.StatusUnprocessableEntity},
	ProviderRateLimited:          {codes.ResourceExhausted, http.StatusTooManyRequests},
	ProviderUnavailable:          {codes.Unavailable, http.StatusServiceUnavailable},
	IdempotencyKeyReused:         {codes.FailedPrecondition, http.StatusConflict},
	IdempotencyInProgress:        {codes.Aborted, http.StatusConflict},
	WebhookInvalidSignature:      {codes.Unauthenticated, http.StatusUnauthorized},

	AuthEmailTaken:           {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ConnectionUnknownService: {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ConnectionUnknownReturn:  {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ValidationRequired:       {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ValidationFormat:         {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ValidationTooShort:       {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ValidationTooLong:        {codes.InvalidArgument, http.StatusUnprocessableEntity},
	ValidationInvalid:        {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowNoTrigger:        {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowSecondTrigger:    {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowSecondCondition:  {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowMerge:            {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowCycle:            {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowUnreachableNode:  {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowInvalidEdge:      {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowInvalidReference: {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowInvalidNodeID:    {codes.InvalidArgument, http.StatusUnprocessableEntity},
	TemplateSyntax:           {codes.InvalidArgument, http.StatusUnprocessableEntity},
}

// internalCodes are spoken between services only. The public contract does not
// list them: an HTTP client gets the common code given here, without detail.
var internalCodes = map[Code]Code{
	RequestCanceled:   ServerInternal,
	HookNotFound:      ServerInternal,
	HookInvalidID:     ServerInternal,
	EventInvalid:      ServerInternal,
	EngineUnavailable: ServerUnavailable,
}

// Error is a domain error. Message is English text for developers and may
// reach a client; Cause is for the logs and never leaves the process.
type Error struct {
	Code    Code
	Message string
	Cause   error
	// Fields details a request.validation_failed or the services that a user has to
	// connect. They reach the client.
	Fields []Field
	// RetryAfter, when positive, is how long the client should wait. It
	// becomes the Retry-After header of the HTTP answer, and crosses services
	// in a google.rpc.RetryInfo.
	RetryAfter time.Duration
}

// Field is one invalid value of a request.
type Field struct {
	Pointer string // JSON Pointer in the HTTP body: "/email"
	Code    Code
	Message string // English text for developers
	NodeID  string // node of a workflow graph in cause, empty when none
	// ServiceID is the service that the user has to connect, empty when none.
	ServiceID string
}

// Invalid is the error of a request with invalid values.
func Invalid(fields ...Field) *Error {
	return &Error{Code: RequestValidationFailed, Message: "Some values are invalid.", Fields: fields}
}

// New returns an error without a cause.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Wrap returns an error caused by cause.
func Wrap(code Code, cause error, message string) *Error {
	return &Error{Code: code, Message: message, Cause: cause}
}

// Error gives the code, the message and the cause, for the logs.
func (e *Error) Error() string {
	s := string(e.Code)
	if e.Message != "" {
		s += ": " + e.Message
	}
	if e.Cause != nil {
		s += ": " + e.Cause.Error()
	}
	return s
}

// Unwrap gives errors.Is and errors.As access to the cause.
func (e *Error) Unwrap() error { return e.Cause }

// GRPC returns the gRPC status code of c. An unlisted code is Internal.
func (c Code) GRPC() codes.Code { return table[c.listed()].grpc }

// HTTP returns the HTTP status of c. An unlisted code is 500.
func (c Code) HTTP() int { return table[c.listed()].http }

// listed is c, or ServerInternal when the table does not know it.
func (c Code) listed() Code {
	if _, ok := table[c]; ok {
		return c
	}
	return ServerInternal
}

// From reads any error as an Error: an Error of the chain, the gRPC error of
// an internal service, or else an internal error that keeps err as its cause.
func From(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	// status.FromError would replace the message of a wrapped status with the
	// whole error chain, which is not meant for a client.
	var carrier interface{ GRPCStatus() *status.Status }
	if errors.As(err, &carrier) {
		return fromStatus(carrier.GRPCStatus(), err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Wrap(ServerUnavailable, err, "")
	}
	if errors.Is(err, context.Canceled) {
		return Wrap(RequestCanceled, err, "")
	}
	return Wrap(ServerInternal, err, "")
}

// fromStatus trusts the message only when the status carries a listed code:
// any other message was not written for a client.
func fromStatus(st *status.Status, err error) *Error {
	var fields []Field
	var code Code
	var wait time.Duration
	for _, detail := range st.Details() {
		switch d := detail.(type) {
		case *errdetails.ErrorInfo:
			if _, listed := table[Code(d.GetReason())]; listed && code == "" {
				code = Code(d.GetReason())
			}
		case *errdetails.RetryInfo:
			wait = d.GetRetryDelay().AsDuration()
		case *errdetails.BadRequest:
			for _, v := range d.GetFieldViolations() {
				fields = append(fields, Field{Pointer: v.GetField(), Code: Code(v.GetReason()).listed(), Message: v.GetDescription()})
			}
		}
	}
	if code != "" {
		e := Wrap(code, err, st.Message())
		e.Fields, e.RetryAfter = fields, wait
		return e
	}
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded:
		return Wrap(ServerUnavailable, err, "")
	case codes.Canceled:
		return Wrap(RequestCanceled, err, "")
	case codes.Unimplemented:
		return Wrap(ServerNotImplemented, err, "")
	default:
		return Wrap(ServerInternal, err, "")
	}
}

// ToGRPC returns the gRPC error that a service of domain ("area.engine")
// answers for err: the mapped status, with the code in a google.rpc.ErrorInfo
// the invalid values in a google.rpc.BadRequest and the wait in a
// google.rpc.RetryInfo. The cause is not sent. A nil err gives nil.
func ToGRPC(domain string, err error) error {
	if err == nil {
		return nil
	}
	e := From(err)
	code := e.Code.listed()
	message := e.Message
	if message == "" {
		message = string(code)
	}
	details := []protoadapt.MessageV1{&errdetails.ErrorInfo{Reason: string(code), Domain: domain}}
	if len(e.Fields) > 0 {
		violations := make([]*errdetails.BadRequest_FieldViolation, len(e.Fields))
		for i, f := range e.Fields {
			violations[i] = &errdetails.BadRequest_FieldViolation{Field: f.Pointer, Reason: string(f.Code), Description: f.Message}
		}
		details = append(details, &errdetails.BadRequest{FieldViolations: violations})
	}
	if e.RetryAfter > 0 {
		details = append(details, &errdetails.RetryInfo{RetryDelay: durationpb.New(e.RetryAfter)})
	}
	st := status.New(code.GRPC(), message)
	if detailed, detailErr := st.WithDetails(details...); detailErr == nil {
		st = detailed
	}
	return st.Err()
}
