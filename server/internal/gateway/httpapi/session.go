package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// sessionCookie carries the session of the web client. The __Host- prefix makes
// the browser require Secure, Path=/ and no Domain.
const sessionCookie = "__Host-area_session"

type credentialKey struct{}

// credential is the session token that a request carries.
type credential struct {
	token      string
	fromCookie bool
}

// sessionCredential keeps the session token of the request in its context, for
// the strict handlers, which do not see the request.
func sessionCredential(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), credentialKey{}, readCredential(r))))
	})
}

// readCredential prefers the Authorization header: a client that sets it says
// which session it means, while a browser adds the cookie by itself.
func readCredential(r *http.Request) credential {
	if scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " "); found && strings.EqualFold(scheme, "Bearer") {
		return credential{token: strings.TrimSpace(token)}
	}
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		return credential{token: cookie.Value, fromCookie: true}
	}
	return credential{}
}

// setCookie is the Set-Cookie value of the session cookie. A negative maxAge
// removes it.
func setCookie(value string, expires time.Time, maxAge int) *string {
	header := (&http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", Expires: expires, MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}).String()
	return &header
}

// guardedMux runs guard before anything that the generated code does for a
// route. A generated middleware would run after the parameters are read, and a
// request without a session would get their 400 instead of its 401.
type guardedMux struct {
	*http.ServeMux
	guard MiddlewareFunc
}

// HandleFunc registers handler behind guard.
func (m guardedMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, m.guard(http.HandlerFunc(handler)))
}

type accountKey struct{}

// secondStepKey keeps when the session passed its second step, a *timestamppb.Timestamp.
type secondStepKey struct{}

// authenticator returns the middleware that asks identity for the user of the
// session, on every operation of the contract that does not say `security: []`.
// The calls made for the request then carry that user. A public operation that
// still needs the session, as the OAuth callback does, asks for it itself.
func (s *Server) authenticator(doc *openapi3.T, refuse func(http.ResponseWriter, *http.Request, error)) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, _, _, operation := routeOperation(doc, r); operation.Security != nil && len(*operation.Security) == 0 {
				next.ServeHTTP(w, r)
				return
			}
			live, err := s.session(r.Context())
			if err != nil {
				refuse(w, r, err)
				return
			}
			ctx := context.WithValue(r.Context(), accountKey{}, live.GetUser())
			ctx = context.WithValue(ctx, secondStepKey{}, live.GetSecondFactorAt())
			next.ServeHTTP(w, r.WithContext(authtoken.WithUser(ctx, live.GetUser().GetId())))
		})
	}
}

// session asks identity for the session that the request carries, and its user.
func (s *Server) session(ctx context.Context) (*identityv1.ValidateSessionResponse, error) {
	given, _ := ctx.Value(credentialKey{}).(credential)
	// A header may hold any byte, a protobuf string only UTF-8. No token we give
	// is anything else.
	if given.token == "" || !utf8.ValidString(given.token) {
		return nil, apperr.New(apperr.AuthUnauthenticated, "There is no session.")
	}
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.ValidateSession(ctx, &identityv1.ValidateSessionRequest{SessionToken: given.token})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// Login implements POST /v1/auth/login.
func (s *Server) Login(ctx context.Context, request LoginRequestObject) (LoginResponseObject, error) {
	attempt, err := s.auth.allow(ctx, operationLogin, s.auth.Login, request.Body.Email)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.Login(callCtx, &identityv1.LoginRequest{Email: request.Body.Email, Password: request.Body.Password})
	if second := res.GetSecondStep(); second != nil {
		attempt.success = "second_step_required"
		if second.GetEnrolmentRequired() {
			// identity bounds the codes of the account: no challenge is counted here.
			attempt.success = "enrolment_required"
		} else if err := s.auth.allowChallenge(ctx, request.Body.Email, userAttrs(res.GetUser())...); err != nil {
			// Counted here: the second step does not say which account it is for. identity has made
			// the challenge already, so a refused one is not given back to the login limit: after a few,
			// the login is refused before identity is asked for another.
			return nil, err
		}
	}
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	if second := res.GetSecondStep(); second != nil {
		body := SecondStepRequired{Challenge: second.GetChallenge(), ExpiresAt: second.GetExpiresAt().AsTime(), Methods: []SecondStepMethod{}}
		for _, method := range second.GetMethods() {
			body.Methods = append(body.Methods, SecondStepMethod(method))
		}
		if second.GetEnrolmentRequired() {
			required := true
			body.EnrolmentRequired = &required
		}
		return Login202JSONResponse{Body: body, Headers: Login202ResponseHeaders{XRequestID: &id}}, nil
	}
	body, cookie, err := openedSession(res, request.Body.Session == LoginJSONBodySessionBearer)
	if err != nil {
		return nil, err
	}
	return Login200JSONResponse{Body: body, Headers: Login200ResponseHeaders{XRequestID: &id, SetCookie: cookie}}, nil
}

// LoginSecondStep implements POST /v1/auth/login/second-step. identity bounds the attempts on one
// challenge; here the failures of an address are bounded, and Login bounds the challenges of an
// account.
func (s *Server) LoginSecondStep(ctx context.Context, request LoginSecondStepRequestObject) (LoginSecondStepResponseObject, error) {
	attempt, err := s.auth.allowSecondStep(ctx)
	if err != nil {
		return nil, err
	}
	req := &identityv1.CompleteSecondStepRequest{Challenge: request.Body.Challenge, Method: string(request.Body.Method)}
	if request.Body.Code != nil {
		req.Code = *request.Body.Code
	}
	assertion, err := assertionJSON(request.Body.Credential)
	if err != nil {
		return nil, err
	}
	req.PasskeyAssertionJson = assertion
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.CompleteSecondStep(callCtx, req)
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	s.auth.returnChallenge(ctx, res.GetUser().GetEmail())
	body, cookie, err := openedSession(res, request.Body.Session == LoginSecondStepJSONBodySessionBearer)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return LoginSecondStep200JSONResponse{Body: body, Headers: LoginSecondStep200ResponseHeaders{XRequestID: &id, SetCookie: cookie}}, nil
}

// opened is what identity returns for a session just opened.
type opened interface {
	GetUser() *identityv1.User
	GetSessionToken() string
	GetExpiresAt() *timestamppb.Timestamp
	GetMaxExpiresAt() *timestamppb.Timestamp
}

// openedSession gives the body of a session just opened and, for the web, its cookie.
func openedSession(res opened, bearer bool) (Session, *string, error) {
	user, err := userBody(res.GetUser())
	if err != nil {
		return Session{}, nil, err
	}
	body := Session{User: user, ExpiresAt: res.GetExpiresAt().AsTime()}
	token := res.GetSessionToken()
	if bearer {
		body.Token = &token
		return body, nil, nil
	}
	// identity ends an unused session itself: the cookie must not end a used one first.
	return body, setCookie(token, res.GetMaxExpiresAt().AsTime(), 0), nil
}

// Reauthenticate implements POST /v1/auth/reauthenticate. A wrong password here
// is a guess like any other: it takes from the same limit as a failed login.
func (s *Server) Reauthenticate(ctx context.Context, request ReauthenticateRequestObject) (ReauthenticateResponseObject, error) {
	account, _ := ctx.Value(accountKey{}).(*identityv1.User)
	attempt, err := s.auth.allow(ctx, operationReauthenticate, s.auth.Login, account.GetEmail(), userAttrs(account)...)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	given, _ := ctx.Value(credentialKey{}).(credential)
	var res *identityv1.ReauthenticateResponse
	req, err := reauthenticateRequest(given.token, request.Body)
	if err == nil {
		res, err = s.identity.Reauthenticate(callCtx, req)
	}
	attempt.done(ctx, err, userAttrs(account)...)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return Reauthenticate200JSONResponse{
		Body:    Reauthentication{ReauthenticatedUntil: res.GetReauthenticatedUntil().AsTime()},
		Headers: Reauthenticate200ResponseHeaders{XRequestID: &id},
	}, nil
}

// reauthenticateRequest carries the proof of the method: the password unless the body says otherwise.
func reauthenticateRequest(token string, body *ReauthenticateJSONRequestBody) (*identityv1.ReauthenticateRequest, error) {
	req := &identityv1.ReauthenticateRequest{SessionToken: token}
	if body.Method != nil && *body.Method == ReauthenticateJSONBodyMethodPasskey {
		assertion, err := assertionJSON(body.Credential)
		req.Proof = &identityv1.ReauthenticateRequest_PasskeyAssertionJson{PasskeyAssertionJson: assertion}
		return req, err
	}
	if body.Password == nil {
		return nil, apperr.Invalid(apperr.Field{Pointer: "/password", Code: apperr.ValidationRequired, Message: "The password is required."})
	}
	req.Proof = &identityv1.ReauthenticateRequest_Password{Password: *body.Password}
	return req, nil
}

// assertionJSON is the credential of a request as identity reads it, nil without one.
func assertionJSON(credential map[string]any) ([]byte, error) {
	if credential == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("encode passkey credential: %w", err)
	}
	return encoded, nil
}

// Logout implements POST /v1/auth/logout.
func (s *Server) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	given, _ := ctx.Value(credentialKey{}).(credential)
	if _, err := s.identity.Logout(ctx, &identityv1.LogoutRequest{SessionToken: given.token}); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	response := Logout204Response{Headers: Logout204ResponseHeaders{XRequestID: &id}}
	if given.fromCookie {
		response.Headers.SetCookie = setCookie("", time.Time{}, -1)
	}
	return response, nil
}

// GetMe implements GET /v1/auth/me.
func (s *Server) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	account, _ := ctx.Value(accountKey{}).(*identityv1.User)
	user, err := userBody(account)
	if err != nil {
		return nil, err
	}
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	factors, err := s.identity.GetFactors(callCtx, &identityv1.GetFactorsRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	body := Me{Id: user.Id, Email: user.Email, EmailConfirmed: user.EmailConfirmed, CreatedAt: user.CreatedAt}
	body.SecondStep.Enabled = factors.GetSecondStepEnabled()
	if at, _ := ctx.Value(secondStepKey{}).(*timestamppb.Timestamp); at != nil {
		passedAt := at.AsTime()
		body.SecondStep.PassedAt = &passedAt
	}
	id := requestid.FromContext(ctx)
	return GetMe200JSONResponse{Body: body, Headers: GetMe200ResponseHeaders{XRequestID: &id}}, nil
}
