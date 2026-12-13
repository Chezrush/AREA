// Package apperr is the one error model of the services: a stable code, mapped
// to exactly one gRPC status and one HTTP status (contract §§ 6 and 7).
package apperr

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Code is the stable machine code of an error, which clients translate.
type Code string

// Codes common to every operation.
const (
	RequestInvalid          Code = "request.invalid"
	RequestNotFound         Code = "request.not_found"
	RequestValidationFailed Code = "request.validation_failed"
	ServerInternal          Code = "server.internal"
	ServerNotImplemented    Code = "server.not_implemented"
	ServerUnavailable       Code = "server.unavailable"
)

// Codes of the public API and of the internal services.
const (
	AuthUnauthenticated          Code = "auth.unauthenticated"
	AuthInvalidCredentials       Code = "auth.invalid_credentials" //nolint:gosec // G101: an error code, not a credential
	AuthEmailNotConfirmed        Code = "auth.email_not_confirmed"
	AuthInvalidConfirmationToken Code = "auth.invalid_confirmation_token" //nolint:gosec // G101: an error code, not a credential
	AuthRateLimited              Code = "auth.rate_limited"
	ConnectionNotFound           Code = "connection.not_found"
	ConnectionNeedsReauth        Code = "connection.needs_reauth"
	WorkflowNotFound             Code = "workflow.not_found"
	WorkflowUnknownComponent     Code = "workflow.unknown_component"
	WorkflowInvalidParam         Code = "workflow.invalid_param"
	RunNotFound                  Code = "run.not_found"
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
	ServerInternal:          {codes.Internal, http.StatusInternalServerError},
	ServerNotImplemented:    {codes.Unimplemented, http.StatusNotImplemented},
	ServerUnavailable:       {codes.Unavailable, http.StatusServiceUnavailable},

	AuthUnauthenticated:          {codes.Unauthenticated, http.StatusUnauthorized},
	AuthInvalidCredentials:       {codes.Unauthenticated, http.StatusUnauthorized},
	AuthEmailNotConfirmed:        {codes.PermissionDenied, http.StatusForbidden},
	AuthInvalidConfirmationToken: {codes.InvalidArgument, http.StatusUnprocessableEntity},
	AuthRateLimited:              {codes.ResourceExhausted, http.StatusTooManyRequests},
	ConnectionNotFound:           {codes.NotFound, http.StatusNotFound},
	ConnectionNeedsReauth:        {codes.FailedPrecondition, http.StatusConflict},
	WorkflowNotFound:             {codes.NotFound, http.StatusNotFound},
	WorkflowUnknownComponent:     {codes.InvalidArgument, http.StatusUnprocessableEntity},
	WorkflowInvalidParam:         {codes.InvalidArgument, http.StatusUnprocessableEntity},
	RunNotFound:                  {codes.NotFound, http.StatusNotFound},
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
}

// internalCodes are spoken between services only. The public contract does not
// list them: an HTTP client gets the common code given here, without detail.
var internalCodes = map[Code]Code{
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
	var e *Error
	if errors.As(err, &e) {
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
	return Wrap(ServerInternal, err, "")
}

// fromStatus trusts the message only when the status carries a listed code:
// any other message was not written for a client.
func fromStatus(st *status.Status, err error) *Error {
	for _, d := range st.Details() {
		info, ok := d.(*errdetails.ErrorInfo)
		if !ok {
			continue
		}
		if _, listed := table[Code(info.GetReason())]; listed {
			return Wrap(Code(info.GetReason()), err, st.Message())
		}
	}
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded:
		return Wrap(ServerUnavailable, err, "")
	case codes.Unimplemented:
		return Wrap(ServerNotImplemented, err, "")
	default:
		return Wrap(ServerInternal, err, "")
	}
}

// ToGRPC returns the gRPC error that a service of domain ("area.engine")
// answers for err: the mapped status, with the code in a google.rpc.ErrorInfo.
// The cause is not sent. A nil err gives nil.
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
	st := status.New(code.GRPC(), message)
	if withInfo, detailErr := st.WithDetails(&errdetails.ErrorInfo{Reason: string(code), Domain: domain}); detailErr == nil {
		st = withInfo
	}
	return st.Err()
}
