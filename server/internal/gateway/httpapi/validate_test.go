package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// fieldErrors gives the "field code" pairs of a 422.
func fieldErrors(t *testing.T, res response) []string {
	t.Helper()
	assertProblem(t, res, http.StatusUnprocessableEntity, "request.validation_failed")
	var p httpapi.Problem
	if err := json.Unmarshal(res.body, &p); err != nil {
		t.Fatal(err)
	}
	var got []string
	if p.Errors != nil {
		for _, e := range *p.Errors {
			got = append(got, e.Field+" "+e.Code)
		}
	}
	return got
}

func TestABodyThatBreaksItsSchemaNeverReachesAHandler(t *testing.T) {
	const secret = "s3cret-pass"
	for name, tt := range map[string]struct {
		body string
		want []string
	}{
		"missing properties": {`{}`, []string{"/email validation.required", "/password validation.required"}},
		"short password": {
			`{"email":"ada@example.org","password":"` + secret + `"}`,
			[]string{"/password validation.too_short"},
		},
		"long values": {
			`{"email":"` + strings.Repeat("a", 255) + `","password":"` + strings.Repeat(secret, 12) + `"}`,
			[]string{"/email validation.too_long", "/password validation.too_long"},
		},
		// Both fields at once, not the address only after the password is fixed.
		"not an address": {
			`{"email":"ada","password":"short"}`,
			[]string{"/email validation.format", "/password validation.too_short"},
		},
		"empty address": {
			`{"email":"","password":"correct horse battery"}`,
			[]string{"/email validation.required"},
		},
		"wrong type":    {`{"email":7,"password":"correct horse battery"}`, []string{"/email validation.invalid"}},
		"null":          {`{"email":null,"password":"correct horse battery"}`, []string{"/email validation.invalid"}},
		"not an object": {`["` + secret + `"]`, []string{" validation.invalid"}},
		// encoding/json would read "Password" as the password.
		"unknown property": {
			`{"email":"ada@example.org","password":"correct horse battery","Pass/word~":"` + secret + `"}`,
			[]string{"/Pass~1word~0 validation.invalid"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			identity := &fakeIdentity{}
			res := post(t, identity, "/v1/auth/register", tt.body, nil)
			if got := fieldErrors(t, res); strings.Join(got, ", ") != strings.Join(tt.want, ", ") {
				t.Errorf("errors %q, want %q", got, tt.want)
			}
			if identity.register != nil {
				t.Error("identity was called")
			}
			if strings.Contains(string(res.body), secret) {
				t.Errorf("a value of the request is in the response: %s", res.body)
			}
		})
	}
}

// session is the header of a request to a route that needs one, and signedIn an
// identity that accepts it.
var session = map[string]string{"Authorization": "Bearer live"}

func signedIn() *fakeIdentity { return &fakeIdentity{live: map[string]bool{"live": true}} }

// Neither a parameter that cannot be read nor a bad body is mentioned to a
// request without a session.
func TestTheSessionIsCheckedBeforeTheRequest(t *testing.T) {
	for _, path := range []string{"/v1/runs/not-a-uuid", "/v1/workflows?limit=many"} {
		assertProblem(t, call(t, &fakeIdentity{}, http.MethodGet, path, nil), http.StatusUnauthorized, "auth.unauthenticated")
	}
	assertProblem(t, post(t, &fakeIdentity{}, "/v1/workflows", `{}`, nil), http.StatusUnauthorized, "auth.unauthenticated")
}

func TestAnErrorOfANodePointsAtIt(t *testing.T) {
	body := `{"name":"","graph":{"nodes":[{"id":"Not An Id","kind":"trigger"}],"edges":[]}}`
	res := post(t, signedIn(), "/v1/workflows", body, session)
	got := strings.Join(fieldErrors(t, res), ", ")
	const want = "/graph/nodes/0/id validation.format, /name validation.required"
	if got != want {
		t.Fatalf("errors %q, want %q", got, want)
	}
}

func TestA422HasABoundedNumberOfErrors(t *testing.T) {
	var body strings.Builder
	body.WriteString(`{"token":"tok"`)
	for i := range 100 {
		body.WriteString(`,"p` + strconv.Itoa(i) + `":1`)
	}
	body.WriteString(`}`)
	res := post(t, &fakeIdentity{}, "/v1/auth/confirm", body.String(), nil)
	if got := len(fieldErrors(t, res)); got != 20 {
		t.Fatalf("%d errors, want 20", got)
	}
}

func TestARequestThatCannotBeReadIsA400(t *testing.T) {
	huge := `{"token":"` + strings.Repeat("a", 1<<20) + `"}`
	for name, tt := range map[string]struct {
		method, path, body string
		header             map[string]string
	}{
		"no body":         {http.MethodPost, "/v1/auth/confirm", "", nil},
		"truncated body":  {http.MethodPost, "/v1/auth/confirm", `{"token":`, nil},
		"body over 1 MiB": {http.MethodPost, "/v1/auth/confirm", huge, nil},
		"text after JSON": {http.MethodPost, "/v1/auth/confirm", `{"token":"tok"} trailing`, nil},
		// The generated binding reads these two as UUIDs.
		"UUID without dashes": {http.MethodGet, "/v1/runs/0198c0de000070008000000000000000", "", session},
		"UUID as a URN":       {http.MethodGet, "/v1/runs/urn:uuid:0198c0de-0000-7000-8000-000000000000", "", session},
		"limit too high":      {http.MethodGet, "/v1/workflows?limit=101", "", session},
		"long header":         {http.MethodPost, "/v1/auth/register", registerBody, map[string]string{"Idempotency-Key": strings.Repeat("k", 256)}},
		"long cursor":         {http.MethodGet, "/v1/connections?cursor=" + strings.Repeat("c", 513), "", session},
	} {
		t.Run(name, func(t *testing.T) {
			identity := signedIn()
			var res response
			if tt.method == http.MethodPost {
				res = post(t, identity, tt.path, tt.body, tt.header)
			} else {
				res = call(t, identity, tt.method, tt.path, tt.header)
			}
			assertProblem(t, res, http.StatusBadRequest, "request.invalid")
			if identity.register != nil || identity.confirm != nil {
				t.Error("identity was called")
			}
		})
	}
}
