package catalog

import (
	"context"
	"errors"
	"net/http"
)

// Revocation is the access that a user withdraws, with the client registration
// of the product, which some providers ask for.
type Revocation struct {
	// Client reaches the provider. It adds no credential by itself.
	Client       *http.Client
	ClientID     string
	ClientSecret string
	AccessToken  string
	// RefreshToken is empty when the provider gave none.
	RefreshToken string
	// Secret is what Module.Secret kept; empty without it.
	Secret string
}

// Revoke makes the provider refuse an access from now on. The connection is
// already deleted: an error is only logged, by its kind, and nothing is tried
// again.
type Revoke func(ctx context.Context, access Revocation) error

// ErrNothingToRevoke is returned by a Revoke that was given no usable credential.
var ErrNothingToRevoke = errors.New("nothing to revoke")
