package microsoft_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/authkit/federation"
	"github.com/Chezrush/AREA/authkit/providers/microsoft"
)

const (
	directory = "72f988bf-86f1-41af-91ab-2d7cd011db47"
	other     = "aaaabbbb-0000-cccc-1111-dddd2222eeee"
	personal  = "9188040d-6c67-4c5b-b112-36a304b66dad"
	template  = "{tenantid}"
)

func issuer(tenant string) string { return "https://login.microsoftonline.com/" + tenant + "/v2.0" }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// client answers the discovery request of tenant, without any network.
func client(t *testing.T, tenant, announced string) *http.Client {
	t.Helper()
	return &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if got, want := r.URL.String(), issuer(tenant)+"/.well-known/openid-configuration"; got != want {
			t.Errorf("request to %s, want %s", got, want)
		}
		body := `{"issuer":"` + announced + `","authorization_endpoint":"https://login.microsoftonline.com/a",` +
			`"token_endpoint":"https://login.microsoftonline.com/t","jwks_uri":"https://login.microsoftonline.com/k"}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
}

func provider(tenant string) *microsoft.Provider {
	return microsoft.New("id", federation.NewSecret("secret"), tenant)
}

func TestDiscoverChecksTheIssuerOfTheTenant(t *testing.T) {
	for name, tc := range map[string]struct {
		tenant, announced string
		refused           bool
	}{
		"common":                  {tenant: "common", announced: issuer(template)},
		"organizations":           {tenant: "organizations", announced: issuer(template)},
		"consumers":               {tenant: "consumers", announced: issuer(personal)},
		"directory":               {tenant: directory, announced: issuer(directory)},
		"domain":                  {tenant: "contoso.onmicrosoft.com", announced: issuer(directory)},
		"common, one directory":   {tenant: "common", announced: issuer(directory), refused: true},
		"consumers, directory":    {tenant: "consumers", announced: issuer(directory), refused: true},
		"another directory":       {tenant: directory, announced: issuer(other), refused: true},
		"domain, template":        {tenant: "contoso.com", announced: issuer(template), refused: true},
		"domain, another host":    {tenant: "contoso.com", announced: "https://evil.example/" + directory + "/v2.0", refused: true},
		"directory, another host": {tenant: directory, announced: "https://evil.example/", refused: true},
	} {
		_, err := provider(tc.tenant).Discover(context.Background(), client(t, tc.tenant, tc.announced))
		if tc.refused != errors.Is(err, federation.ErrIssuer) || (!tc.refused && err != nil) {
			t.Errorf("%s: Discover() = %v", name, err)
		}
	}
}

func TestIssuerChecksTheTenantOfTheToken(t *testing.T) {
	for name, tc := range map[string]struct {
		configured, announced, iss, tid string
		refused                         bool
	}{
		"common":                     {configured: "common", announced: issuer(template), iss: issuer(other), tid: other},
		"common, personal":           {configured: "common", announced: issuer(template), iss: issuer(personal), tid: personal},
		"organizations":              {configured: "organizations", announced: issuer(template), iss: issuer(other), tid: other},
		"organizations, personal":    {configured: "organizations", announced: issuer(template), iss: issuer(personal), tid: personal, refused: true},
		"directory":                  {configured: directory, announced: issuer(directory), iss: issuer(directory), tid: directory},
		"another directory":          {configured: directory, announced: issuer(directory), iss: issuer(other), tid: other, refused: true},
		"tid and iss differ":         {configured: "common", announced: issuer(template), iss: issuer(other), tid: directory, refused: true},
		"no tid":                     {configured: "common", announced: issuer(template), iss: issuer(""), refused: true},
		"tid is not a directory ID":  {configured: "common", announced: issuer(template), iss: issuer("common"), tid: "common", refused: true},
		"no metadata":                {configured: "common", iss: issuer(other), tid: other, refused: true},
		"template left in the token": {configured: "common", announced: issuer(template), iss: issuer(template), tid: template, refused: true},
	} {
		got, err := provider(tc.configured).Issuer(
			federation.Metadata{Issuer: tc.announced}, federation.Claims{Issuer: tc.iss, Tenant: tc.tid})
		switch {
		case tc.refused && !errors.Is(err, federation.ErrIssuer):
			t.Errorf("%s: Issuer() = %q, %v", name, got, err)
		case !tc.refused && (err != nil || got != tc.iss):
			t.Errorf("%s: Issuer() = %q, %v", name, got, err)
		}
	}
}

func TestTheTenantCannotRewriteTheURL(t *testing.T) {
	refuse := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		t.Errorf("request to %s", r.URL)
		return nil, io.ErrUnexpectedEOF
	})}
	for _, tenant := range []string{"", "..", "contoso", "common/../x", "a.com?x=1", "a.com#", "a@b.com"} {
		if err := provider(tenant).Validate(); err == nil {
			t.Errorf("tenant %q accepted", tenant)
		}
		if _, err := provider(tenant).Discover(context.Background(), refuse); err == nil {
			t.Errorf("tenant %q discovered", tenant)
		}
	}
	for _, tenant := range []string{"Common", strings.ToUpper(directory), "contoso.com"} {
		if err := provider(tenant).Validate(); err != nil {
			t.Errorf("tenant %q: %v", tenant, err)
		}
	}
}
