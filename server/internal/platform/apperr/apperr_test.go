package apperr_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

func TestEveryCodeHasOneGRPCAndOneHTTPStatus(t *testing.T) {
	tests := []struct {
		code apperr.Code
		grpc codes.Code
		http int
	}{
		{"request.invalid", codes.InvalidArgument, 400},
		{"request.not_found", codes.NotFound, 404},
		{"request.validation_failed", codes.InvalidArgument, 422},
		{"request.canceled", codes.Canceled, 500},
		{"server.internal", codes.Internal, 500},
		{"server.not_implemented", codes.Unimplemented, 501},
		{"server.unavailable", codes.Unavailable, 503},
		{"auth.unauthenticated", codes.Unauthenticated, 401},
		{"auth.invalid_credentials", codes.Unauthenticated, 401},
		{"auth.email_not_confirmed", codes.PermissionDenied, 403},
		{"auth.invalid_confirmation_token", codes.InvalidArgument, 422},
		{"auth.rate_limited", codes.ResourceExhausted, 429},
		{"auth.reauthentication_required", codes.PermissionDenied, 403},
		{"auth.invalid_second_step", codes.Unauthenticated, 401},
		{"auth.challenge_expired", codes.Unauthenticated, 401},
		{"auth.factor_already_enabled", codes.FailedPrecondition, 409},
		{"auth.factor_not_enabled", codes.FailedPrecondition, 409},
		{"auth.enrolment_not_started", codes.FailedPrecondition, 409},
		{"auth.factor_required", codes.PermissionDenied, 403},
		{"auth.passkey_rejected", codes.InvalidArgument, 422},
		{"auth.passkey_already_registered", codes.FailedPrecondition, 409},
		{"auth.passkey_not_found", codes.NotFound, 404},
		{"connection.not_found", codes.NotFound, 404},
		{"connection.needs_reauth", codes.FailedPrecondition, 409},
		{"workflow.not_found", codes.NotFound, 404},
		{"workflow.unknown_component", codes.InvalidArgument, 422},
		{"workflow.invalid_param", codes.InvalidArgument, 422},
		{"import.invalid_format", codes.InvalidArgument, 422},
		{"import.unsupported_version", codes.InvalidArgument, 422},
		{"import.integrity_failed", codes.InvalidArgument, 422},
		{"import.service_missing", codes.InvalidArgument, 422},
		{"store.not_found", codes.NotFound, 404},
		{"store.service_missing", codes.InvalidArgument, 422},
		{"run.not_found", codes.NotFound, 404},
		{"hook.not_found", codes.NotFound, 404},
		{"hook.invalid_id", codes.InvalidArgument, 400},
		{"event.invalid", codes.InvalidArgument, 400},
		{"engine.unavailable", codes.Unavailable, 503},
		{"provider.rejected", codes.FailedPrecondition, 422},
		{"provider.rate_limited", codes.ResourceExhausted, 429},
		{"provider.unavailable", codes.Unavailable, 503},
		{"idempotency.key_reused", codes.FailedPrecondition, 409},
		{"idempotency.in_progress", codes.Aborted, 409},
		{"webhook.invalid_signature", codes.Unauthenticated, 401},
		{"auth.email_taken", codes.InvalidArgument, 422},
		{"validation.required", codes.InvalidArgument, 422},
		{"validation.format", codes.InvalidArgument, 422},
		{"validation.too_short", codes.InvalidArgument, 422},
		{"validation.too_long", codes.InvalidArgument, 422},
		{"validation.invalid", codes.InvalidArgument, 422},
		{"nobody.listed_it", codes.Internal, 500},
	}
	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			if got := tt.code.GRPC(); got != tt.grpc {
				t.Errorf("GRPC() = %v, want %v", got, tt.grpc)
			}
			if got := tt.code.HTTP(); got != tt.http {
				t.Errorf("HTTP() = %d, want %d", got, tt.http)
			}
		})
	}
}

func TestErrorKeepsItsCause(t *testing.T) {
	cause := errors.New("connection refused")
	err := apperr.Wrap(apperr.EngineUnavailable, cause, "events not recorded")
	if !errors.Is(err, cause) {
		t.Fatal("the cause is lost")
	}
	if got, want := err.Error(), "engine.unavailable: events not recorded: connection refused"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestToGRPCSendsTheCodeAndNotTheCause(t *testing.T) {
	err := fmt.Errorf("load: %w", apperr.Wrap(apperr.HookNotFound, errors.New("secret cause"), "unknown hook"))
	st, ok := status.FromError(apperr.ToGRPC("area.engine", err))
	if !ok || st.Code() != codes.NotFound || st.Message() != "unknown hook" {
		t.Fatalf("status = %v %q", st.Code(), st.Message())
	}
	info, ok := st.Details()[0].(*errdetails.ErrorInfo)
	if !ok || info.GetReason() != "hook.not_found" || info.GetDomain() != "area.engine" {
		t.Fatalf("details = %v", st.Details())
	}
}

func TestTheWaitCrossesAServiceBoundary(t *testing.T) {
	refused := apperr.New(apperr.AuthRateLimited, "Too many attempts.")
	refused.RetryAfter = 10 * time.Minute
	if got := apperr.From(apperr.ToGRPC("area.identity", refused)); got.Code != apperr.AuthRateLimited || got.RetryAfter != refused.RetryAfter {
		t.Fatalf("From() = %s after %s", got.Code, got.RetryAfter)
	}
}

func TestInvalidFieldsCrossAServiceBoundary(t *testing.T) {
	sent := apperr.ToGRPC("area.identity", apperr.Invalid(
		apperr.Field{Pointer: "/email", Code: apperr.AuthEmailTaken, Message: "taken"},
		apperr.Field{Pointer: "/password", Code: apperr.ValidationTooShort, Message: "too short"},
	))
	rec := httptest.NewRecorder()
	apperr.WriteProblem(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/register", nil), sent)

	var got apperr.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := []apperr.FieldError{
		{Field: "/email", Code: apperr.AuthEmailTaken, Message: "taken"},
		{Field: "/password", Code: apperr.ValidationTooShort, Message: "too short"},
	}
	if rec.Code != http.StatusUnprocessableEntity || got.Code != apperr.RequestValidationFailed {
		t.Fatalf("status %d, code %q", rec.Code, got.Code)
	}
	if diff := cmp.Diff(want, got.Errors); diff != "" {
		t.Fatalf("errors (-want +got):\n%s", diff)
	}
}

func TestToGRPCOfNoErrorIsNil(t *testing.T) {
	if err := apperr.ToGRPC("area.engine", nil); err != nil {
		t.Fatalf("ToGRPC(nil) = %v", err)
	}
}

func TestFrom(t *testing.T) {
	sent := apperr.ToGRPC("area.connector", apperr.New(apperr.ConnectionNeedsReauth, "token revoked"))
	tests := []struct {
		name    string
		err     error
		code    apperr.Code
		message string
	}{
		{"error of another service", fmt.Errorf("execute: %w", sent), apperr.ConnectionNeedsReauth, "token revoked"},
		{"unreachable service", status.Error(codes.Unavailable, "dial tcp 10.0.0.3"), apperr.ServerUnavailable, ""},
		{"status without a code", status.Error(codes.NotFound, "row 12"), apperr.ServerInternal, ""},
		{"method not served", status.Error(codes.Unimplemented, "unknown method"), apperr.ServerNotImplemented, ""},
		{"deadline", context.DeadlineExceeded, apperr.ServerUnavailable, ""},
		{"caller gone", fmt.Errorf("query: %w", context.Canceled), apperr.RequestCanceled, ""},
		{"caller of a service gone", status.Error(codes.Canceled, "context canceled"), apperr.RequestCanceled, ""},
		{"any other error", errors.New("boom"), apperr.ServerInternal, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apperr.From(tt.err)
			if got.Code != tt.code || got.Message != tt.message {
				t.Fatalf("From() = %q %q, want %q %q", got.Code, got.Message, tt.code, tt.message)
			}
		})
	}
}

func TestWriteProblem(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   apperr.Code
		detail string
	}{
		{"client error", apperr.New(apperr.RunNotFound, "no such run"), 404, apperr.RunNotFound, "no such run"},
		{"server error", apperr.Wrap(apperr.ServerInternal, errors.New("secret cause"), "secret message"), 500, apperr.ServerInternal, ""},
		{"cancellation seen by a live client", context.Canceled, 500, apperr.ServerInternal, ""},
		{"internal code", apperr.New(apperr.HookNotFound, "secret hook"), 500, apperr.ServerInternal, ""},
		{"internal code of another service", apperr.ToGRPC("area.engine", apperr.New(apperr.EngineUnavailable, "secret state")), 503, apperr.ServerUnavailable, ""},
		{"unlisted code", apperr.New("nobody.listed_it", "secret message"), 500, apperr.ServerInternal, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(requestid.WithID(t.Context(), "req-1"), http.MethodGet, "/v1/runs/1", nil)
			apperr.WriteProblem(rec, req, tt.err)

			if rec.Code != tt.status || rec.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("status %d, Content-Type %q", rec.Code, rec.Header().Get("Content-Type"))
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Fatalf("the body leaks the cause: %s", rec.Body)
			}
			var got apperr.Problem
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := apperr.Problem{
				Type: "about:blank", Title: http.StatusText(tt.status), Status: tt.status, Code: tt.code,
				Detail: tt.detail, Instance: "/v1/runs/1", RequestID: "req-1",
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("problem (-want +got):\n%s", diff)
			}
		})
	}
}

// The delay of a rate limit of a provider reaches the Retry-After of the gateway.
func TestTheDelayCrossesAServiceBoundary(t *testing.T) {
	st, err := status.Convert(apperr.ToGRPC("area.connector", apperr.New(apperr.ProviderRateLimited, "wait"))).
		WithDetails(&errdetails.RetryInfo{RetryDelay: durationpb.New(1500 * time.Millisecond)})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	apperr.WriteProblem(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil), st.Err())
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "2" {
		t.Errorf("status %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}
