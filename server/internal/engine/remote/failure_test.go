package remote_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
	"google.golang.org/protobuf/types/known/durationpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
)

func TestFailureOf(t *testing.T) {
	with := func(details ...protoadapt.MessageV1) error {
		st, err := status.New(codes.ResourceExhausted, "refused").WithDetails(details...)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Errorf("connector: execute: %w", st.Err())
	}
	for name, tt := range map[string]struct {
		err  error
		want remote.Failure
	}{
		"complete": {
			with(&connectorv1.ProviderFailure{HttpStatus: 429, Reason: "QUOTA_EXCEEDED"}, &errdetails.RetryInfo{RetryDelay: durationpb.New(time.Minute)}),
			remote.Failure{Status: 429, Reason: "QUOTA_EXCEEDED", RetryAfter: time.Minute},
		},
		"no answer":            {with(&connectorv1.ProviderFailure{Reason: "timeout"}), remote.Failure{Reason: "timeout"}},
		"status out of bounds": {with(&connectorv1.ProviderFailure{HttpStatus: 99999}), remote.Failure{}},
		"token as a reason":    {with(&connectorv1.ProviderFailure{HttpStatus: 403, Reason: "a1.b2_c3"}), remote.Failure{Status: 403}},
		"text as a reason":     {with(&connectorv1.ProviderFailure{HttpStatus: 403, Reason: "not allowed"}), remote.Failure{Status: 403}},
		"endless reason":       {with(&connectorv1.ProviderFailure{HttpStatus: 403, Reason: strings.Repeat("a", 41)}), remote.Failure{Status: 403}},
		"without detail":       {with(), remote.Failure{}},
		"not a gRPC error":     {context.DeadlineExceeded, remote.Failure{}},
	} {
		if got := remote.FailureOf(tt.err); got != tt.want {
			t.Errorf("%s: %+v, want %+v", name, got, tt.want)
		}
	}
}
