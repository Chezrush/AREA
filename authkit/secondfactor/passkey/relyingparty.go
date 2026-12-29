package passkey

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/go-webauthn/webauthn/protocol"
)

const localhost = "localhost"

// androidOrigin starts the origin that Android gives an app: the base64url SHA-256 of the
// certificate that signed it, without padding, follows.
const androidOrigin = "android:apk-key-hash:"

// certificateHashBytes is the length of a SHA-256.
const certificateHashBytes = 32

// RelyingParty is the host that passkeys are made for. Each host has its own (ADR 0027): the
// application, the back-office and staging never accept each other's passkeys.
type RelyingParty struct {
	ID      string   // the domain, without scheme or port
	Name    string   // what an authenticator shows
	Origins []string // the origins that may ask: web ones, such as https://area.example, and Android apps
}

// Validate refuses a configuration that browsers or this package would not work with: every web
// origin is https (http for localhost only), on the domain of the relying party or under it, and
// there is at least one. An Android origin is android:apk-key-hash: and the hash of a certificate.
// iOS apps send the https origin of the domain and need no entry of their own.
func (rp RelyingParty) Validate() error {
	var errs []error
	if err := protocol.ValidateRPID(rp.ID); err != nil {
		errs = append(errs, fmt.Errorf("relying party ID %q: %w", rp.ID, err))
	}
	if strings.TrimSpace(rp.Name) == "" {
		errs = append(errs, errors.New("the relying party needs a name"))
	}
	web, android := rp.split()
	if len(web) == 0 {
		errs = append(errs, errors.New("the relying party needs a web origin"))
	}
	for _, origin := range android {
		hash, err := base64.RawURLEncoding.Strict().DecodeString(strings.TrimPrefix(origin, androidOrigin))
		if err != nil || len(hash) != certificateHashBytes {
			errs = append(errs, fmt.Errorf("origin %q must end with a SHA-256 in base64url without padding", origin))
		}
	}
	for _, origin := range web {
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

// split separates the web origins from those of Android apps, which are compared as strings.
func (rp RelyingParty) split() (web, android []string) {
	for _, origin := range rp.Origins {
		if strings.HasPrefix(origin, androidOrigin) {
			android = append(android, origin)
		} else {
			web = append(web, origin)
		}
	}
	return web, android
}
