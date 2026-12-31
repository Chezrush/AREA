package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"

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
			account, err := s.account(r.Context())
			if err != nil {
				refuse(w, r, err)
				return
			}
			ctx := context.WithValue(r.Context(), accountKey{}, account)
			next.ServeHTTP(w, r.WithContext(authtoken.WithUser(ctx, account.GetId())))
		})
	}
}

// account asks identity for the user of the session that the request carries.
func (s *Server) account(ctx context.Context) (*identityv1.User, error) {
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
	return res.GetUser(), nil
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
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	user, err := userBody(res.GetUser())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	response := Login200JSONResponse{
		Body:    Session{User: user, ExpiresAt: res.GetExpiresAt().AsTime()},
		Headers: Login200ResponseHeaders{XRequestID: &id},
	}
	token := res.GetSessionToken()
	if request.Body.Session == LoginJSONBodySessionBearer {
		response.Body.Token = &token
		return response, nil
	}
	// identity ends an unused session itself: the cookie must not end a used one first.
	response.Headers.SetCookie = setCookie(token, res.GetMaxExpiresAt().AsTime(), 0)
	return response, nil
}

// Reauthenticate implements POST /v1/auth/reauthenticate. A wrong password here
// is a guess like any other: it takes from the same limit as a failed login.
func (s *Server) Reauthenticate(ctx context.Context, request ReauthenticateRequestObject) (ReauthenticateResponseObject, error) {
	account, _ := ctx.Value(accountKey{}).(*identityv1.User)
	attempt, err := s.auth.allow(ctx, operationReauthenticate, s.auth.Login, account.GetEmail())
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	given, _ := ctx.Value(credentialKey{}).(credential)
	res, err := s.identity.Reauthenticate(callCtx, &identityv1.ReauthenticateRequest{
		SessionToken: given.token,
		Proof:        &identityv1.ReauthenticateRequest_Password{Password: request.Body.Password},
	})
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
	id := requestid.FromContext(ctx)
	return GetMe200JSONResponse{Body: user, Headers: GetMe200ResponseHeaders{XRequestID: &id}}, nil
}
