package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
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

// session asks identity for the user of the session that the request carries.
func (s *Server) session(ctx context.Context) (*identityv1.User, credential, error) {
	given, _ := ctx.Value(credentialKey{}).(credential)
	// A header may hold any byte, a protobuf string only UTF-8. No token we give
	// is anything else.
	if given.token == "" || !utf8.ValidString(given.token) {
		return nil, given, apperr.New(apperr.AuthUnauthenticated, "There is no session.")
	}
	res, err := s.identity.ValidateSession(ctx, &identityv1.ValidateSessionRequest{SessionToken: given.token})
	if err != nil {
		return nil, given, err
	}
	return res.GetUser(), given, nil
}

// Login implements POST /v1/auth/login.
func (s *Server) Login(ctx context.Context, request LoginRequestObject) (LoginResponseObject, error) {
	// Checked before identity opens a session that could not be handed over.
	if kind := request.Body.Session; !kind.Valid() {
		code := apperr.ValidationInvalid
		if kind == "" {
			code = apperr.ValidationRequired
		}
		return nil, apperr.Invalid(apperr.Field{Pointer: "/session", Code: code, Message: "The session must be cookie or bearer."})
	}
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.Login(ctx, &identityv1.LoginRequest{Email: request.Body.Email, Password: request.Body.Password})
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
	response.Headers.SetCookie = setCookie(token, res.GetExpiresAt().AsTime(), 0)
	return response, nil
}

// Logout implements POST /v1/auth/logout.
func (s *Server) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	_, given, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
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
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	account, _, err := s.session(ctx)
	if err != nil {
		return nil, err
	}
	user, err := userBody(account)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return GetMe200JSONResponse{Body: user, Headers: GetMe200ResponseHeaders{XRequestID: &id}}, nil
}
