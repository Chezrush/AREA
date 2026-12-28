// Package microsoft declares sign-in with the Microsoft identity platform.
//
// https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc and, for the issuer
// and the tenant, https://learn.microsoft.com/en-us/entra/identity-platform/access-tokens
//
// With a tenant-independent document, Microsoft also asks to compare the issuer with the "issuer"
// property of the signing key: that belongs to the verification of the ID token.
package microsoft

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/Chezrush/AREA/authkit/federation"
)

// Tenants that name an audience rather than one directory.
const (
	Common        = "common"        // work, school and personal accounts
	Organizations = "organizations" // work and school accounts
	Consumers     = "consumers"     // personal accounts
)

const (
	authority = "https://login.microsoftonline.com/"
	// The tenant of all personal accounts.
	consumerTenant = "9188040d-6c67-4c5b-b112-36a304b66dad"
	placeholder    = "{tenantid}"
)

var (
	guid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// A directory is named by its GUID or by a domain: nothing else goes into the URL.
	domain = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)
)

// Provider is sign-in with Microsoft.
type Provider struct {
	id     string
	secret federation.Secret
	tenant string
}

// New returns the provider for the application that AREA registered in Microsoft Entra. tenant
// says who may sign in: Common, Organizations, Consumers, or the ID or a domain of one directory.
func New(clientID string, secret federation.Secret, tenant string) *Provider {
	return &Provider{id: clientID, secret: secret, tenant: strings.ToLower(tenant)}
}

// ID implements federation.Provider.
func (p *Provider) ID() string { return "microsoft" }

// Validate implements federation.Provider.
func (p *Provider) Validate() error {
	switch {
	case p.tenant == Common, p.tenant == Organizations, p.tenant == Consumers,
		guid.MatchString(p.tenant), domain.MatchString(p.tenant):
		return p.Client().Validate()
	default:
		return errors.New("the tenant must be common, organizations, consumers, a directory ID or a domain")
	}
}

// Client implements federation.Provider.
func (p *Provider) Client() federation.Client {
	return federation.Client{ID: p.id, Secret: p.secret, Scopes: []string{"openid", "email", "profile"}}
}

// Discover implements federation.Provider. For Common and Organizations, the issuer of the
// document is a template that Issuer completes with the tenant of the token.
func (p *Provider) Discover(ctx context.Context, client *http.Client) (federation.Metadata, error) {
	if err := p.Validate(); err != nil {
		return federation.Metadata{}, err
	}
	metadata, err := federation.FetchMetadata(ctx, client, authority+p.tenant+"/v2.0/.well-known/openid-configuration")
	if err != nil {
		return federation.Metadata{}, err
	}
	if !p.issues(metadata.Issuer) {
		return federation.Metadata{}, fmt.Errorf("discovery: %w", federation.ErrIssuer)
	}
	return metadata, nil
}

// Issuer implements federation.Provider: the tenant of the token must be a directory ID, must be
// the one of its issuer, and must be one that the configured tenant admits.
func (p *Provider) Issuer(metadata federation.Metadata, claims federation.Claims) (string, error) {
	if !guid.MatchString(claims.Tenant) || claims.Issuer != issuerOf(claims.Tenant) {
		return "", federation.ErrIssuer
	}
	if strings.Replace(metadata.Issuer, placeholder, claims.Tenant, 1) != claims.Issuer {
		return "", federation.ErrIssuer
	}
	if p.tenant == Organizations && claims.Tenant == consumerTenant {
		return "", federation.ErrIssuer
	}
	return claims.Issuer, nil
}

// issues tells whether discovered is the issuer that the document of the tenant must announce.
func (p *Provider) issues(discovered string) bool {
	switch {
	case p.tenant == Common || p.tenant == Organizations:
		return discovered == issuerOf(placeholder)
	case p.tenant == Consumers:
		return discovered == issuerOf(consumerTenant)
	case guid.MatchString(p.tenant):
		return discovered == issuerOf(p.tenant)
	default: // a domain: the document gives the ID of its directory
		id := strings.TrimSuffix(strings.TrimPrefix(discovered, authority), "/v2.0")
		return guid.MatchString(id) && discovered == issuerOf(id)
	}
}

func issuerOf(tenant string) string { return authority + tenant + "/v2.0" }
