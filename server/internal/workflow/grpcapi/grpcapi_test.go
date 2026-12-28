package grpcapi_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
)

type fakeValidator struct {
	violations []*workflowv1.Violation
	err        error
}

func (f fakeValidator) Validate(context.Context, *workflowv1.Graph) ([]*workflowv1.Violation, error) {
	return f.violations, f.err
}

func server(v fakeValidator) *grpcapi.Server {
	return grpcapi.New(nil, v, slog.New(slog.DiscardHandler))
}

func reason(t *testing.T, err error) (code codes.Code, why, domain string) {
	t.Helper()
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("not a gRPC error: %v", err)
	}
	for _, detail := range st.Details() {
		if info, ok := detail.(*errdetails.ErrorInfo); ok {
			return st.Code(), info.GetReason(), info.GetDomain()
		}
	}
	t.Fatalf("no ErrorInfo: %v", err)
	return 0, "", ""
}

func TestValidateReturnsTheViolations(t *testing.T) {
	want := &workflowv1.Violation{Field: "/graph/nodes", Code: "workflow.no_trigger"}
	response, err := server(fakeValidator{violations: []*workflowv1.Violation{want}}).
		Validate(context.Background(), &workflowv1.ValidateRequest{Graph: &workflowv1.Graph{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := response.GetViolations(); len(got) != 1 || got[0] != want {
		t.Errorf("violations = %v", got)
	}
}

func TestValidateErrors(t *testing.T) {
	unavailable := apperr.Wrap(apperr.ServerUnavailable, errors.New("down"), "The service catalogue cannot be read.")
	for _, tc := range []struct {
		name    string
		request *workflowv1.ValidateRequest
		err     error
		code    codes.Code
		reason  string
	}{
		{"no graph", &workflowv1.ValidateRequest{}, nil, codes.InvalidArgument, "request.invalid"},
		{"catalogue unreachable", &workflowv1.ValidateRequest{Graph: &workflowv1.Graph{}}, unavailable, codes.Unavailable, "server.unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server(fakeValidator{err: tc.err}).Validate(context.Background(), tc.request)
			code, got, domain := reason(t, err)
			if code != tc.code || got != tc.reason || domain != "area.workflow" {
				t.Errorf("error = %v %s %s", code, got, domain)
			}
		})
	}
}
