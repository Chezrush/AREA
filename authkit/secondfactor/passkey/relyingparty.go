package passkey

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/go-webauthn/webauthn/protocol"
)

const localhost = "localhost"

// RelyingParty is the host that passkeys are made for. Each host has its own (ADR 0027): the
// application, the back-office and staging never accept each other's passkeys.
type RelyingParty struct {
	ID      string   // the domain, without scheme or port
	Name    string   // what an authenticator shows
	Origins []string // the web origins that may ask, such as https://area.example
}

// Validate refuses a configuration that browsers or this package would not work with: every origin
// is https (http for localhost only), on the domain of the relying party or under it.
func (rp RelyingParty) Validate() error {
	var errs []error
	if err := protocol.ValidateRPID(rp.ID); err != nil {
		errs = append(errs, fmt.Errorf("relying party ID %q: %w", rp.ID, err))
	}
	if strings.TrimSpace(rp.Name) == "" {
		errs = append(errs, errors.New("the relying party needs a name"))
	}
	if len(rp.Origins) == 0 {
		errs = append(errs, errors.New("the relying party needs an origin"))
	}
	for _, origin := range rp.Origins {
		u, err := url.Parse(origin)
		switch {
		case err != nil || u.Host == "" || origin != u.Scheme+"://"+u.Host || origin != strings.ToLower(origin):
			errs = append(errs, fmt.Errorf("origin %q must be scheme://host[:port] in lower case", origin))
		case u.Scheme != "https" && (u.Scheme != "http" || u.Hostname() != localhost):
			errs = append(errs, fmt.Errorf("origin %q must use https", origin))
		case u.Hostname() != rp.ID && !strings.HasSuffix(u.Hostname(), "."+rp.ID):
			errs = append(errs, fmt.Errorf("origin %q is not on %q", origin, rp.ID))
		}
	}
	return errors.Join(errs...)
}
