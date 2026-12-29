package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	startEnrolmentBody   = `{"challenge":"challenge-secret","code":"123456"}`
	confirmEnrolmentBody = `{"challenge":"challenge-secret","code":"654321","session":"cookie"}`
)

func (f *fakeIdentity) StartStaffEnrolment(context.Context, *identityv1.StartStaffEnrolmentRequest, ...grpc.CallOption) (*identityv1.StartStaffEnrolmentResponse, error) {
	if f.stepErr != nil {
		return nil, f.stepErr
	}
	return &identityv1.StartStaffEnrolmentResponse{Uri: "otpauth://totp/AREA", Secret: "SECRET"}, nil
}

func (f *fakeIdentity) ConfirmStaffEnrolment(context.Context, *identityv1.ConfirmStaffEnrolmentRequest, ...grpc.CallOption) (*identityv1.ConfirmStaffEnrolmentResponse, error) {
	if f.stepErr != nil {
		return nil, f.stepErr
	}
	at, _ := time.Parse(time.RFC3339, sessionExpiry)
	end, _ := time.Parse(time.RFC3339, sessionEnd)
	return &identityv1.ConfirmStaffEnrolmentResponse{
		User: account(), SessionToken: "session-secret", ExpiresAt: timestamppb.New(at), MaxExpiresAt: timestamppb.New(end),
		RecoveryCodes: []string{"AAAA-BBBB-CCCC-DDDD"},
	}, nil
}

func passwordAsksAnEnrolment(f *fakes) { f.identity = &fakeIdentity{secondStep: true, enrolment: true} }

func TestAStaffLoginAsksForAnEnrollmentWithoutASession(t *testing.T) {
	res := post(t, &fakeIdentity{secondStep: true, enrolment: true}, "/v1/auth/login", loginBody("bearer"), nil)
	var body httpapi.SecondStepRequired
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusAccepted || body.EnrolmentRequired == nil || !*body.EnrolmentRequired || len(body.Methods) != 0 {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if res.header.Get("Set-Cookie") != "" || strings.Contains(string(res.body), "token") {
		t.Fatalf("a session without the enrollment: %s", res.body)
	}
}

func TestTheConfirmedEnrollmentOpensACookieOrABearerSession(t *testing.T) {
	const path = "/v1/auth/login/enrolment/totp/confirm"
	for _, session := range []string{"cookie", "bearer"} {
		res := post(t, &fakeIdentity{}, path, strings.Replace(confirmEnrolmentBody, "cookie", session, 1), nil)
		var body httpapi.StaffEnrolmentSession
		if err := json.Unmarshal(res.body, &body); err != nil {
			t.Fatal(err)
		}
		cookie := res.header.Get("Set-Cookie")
		if res.status != http.StatusOK || !slices.Equal(body.RecoveryCodes, []string{"AAAA-BBBB-CCCC-DDDD"}) ||
			(session == "cookie") != strings.HasPrefix(cookie, "__Host-area_session=session-secret") ||
			(session == "bearer") != (body.Token != nil) {
			t.Fatalf("%s: status %d: %s", session, res.status, res.body)
		}
	}
	refused := &fakeIdentity{stepErr: apperr.ToGRPC("area.identity", apperr.New(apperr.AuthChallengeExpired, "over"))}
	res := post(t, refused, path, confirmEnrolmentBody, nil)
	assertProblem(t, res, http.StatusUnauthorized, string(apperr.AuthChallengeExpired))
	if res.header.Get("Set-Cookie") != "" {
		t.Fatal("a refused enrollment set a cookie")
	}
}
