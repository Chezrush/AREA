// Package authtoken is the signed internal token: gateway states which user a
// call is made for, and the internal services accept a user identity from
// nothing else (contract § 17).
//
// The token is a JWT signed with Ed25519 (RFC 8037). gateway holds the private
// key, the services only the public one, so a service cannot forge a token.
package authtoken

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Lifetime is how long a token is accepted after it was issued.
const Lifetime = time.Minute

const (
	// clockSkew is how far ahead of the verifier the clock of gateway may be.
	clockSkew = 5 * time.Second
	issuer    = "gateway"
	// developmentEnvironment is the only one where the public keys of the
	// .env.example files are accepted.
	developmentEnvironment = "development"
	exampleSeed            = "area-dev-only-gateway-signing-32"
	examplePublicKey       = "kjDjfHxkSKg/Men15cKC7K7H8nCayr/DeCdiyZNGFTo="
)

var encoding = base64.RawURLEncoding

// header is the only one issued and accepted: a token cannot choose how it is
// verified.
var header = encoding.EncodeToString([]byte(`{"alg":"EdDSA","typ":"JWT"}`))

// The two ways a token is refused.
var (
	ErrInvalid = errors.New("authtoken: invalid token")
	ErrExpired = errors.New("authtoken: expired token")
)

type claims struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

// Clock gives the current time.
type Clock interface{ Now() time.Time }

// Issuer issues tokens. Only gateway has one.
type Issuer struct {
	signer *crypto.Signer
	clock  Clock
}

// NewIssuer reads the signing seed, in base64. The errors never quote it.
func NewIssuer(seed, environment string, clock Clock) (*Issuer, error) {
	raw, err := base64.StdEncoding.DecodeString(seed)
	if err != nil || len(raw) != crypto.SigningSeedSize {
		return nil, fmt.Errorf("the signing key must be %d bytes in base64 (see .env.example to generate the pair)", crypto.SigningSeedSize)
	}
	if string(raw) == exampleSeed && environment != developmentEnvironment {
		return nil, errors.New("the signing key is the public one of .env.example: it is refused outside development")
	}
	signer, err := crypto.NewSigner(raw)
	if err != nil {
		return nil, err
	}
	return &Issuer{signer: signer, clock: clock}, nil
}

// Issue returns a token for the user userID, accepted during Lifetime.
func (i *Issuer) Issue(userID string) string {
	now := i.clock.Now()
	// Marshaling strings and integers cannot fail.
	payload, _ := json.Marshal(claims{Issuer: issuer, Subject: userID, IssuedAt: now.Unix(), ExpiresAt: now.Add(Lifetime).Unix()}) //nolint:errchkjson // strings and integers always marshal
	signed := header + "." + encoding.EncodeToString(payload)
	return signed + "." + encoding.EncodeToString(i.signer.Sign([]byte(signed)))
}

// Verifier checks tokens. It cannot issue one.
type Verifier struct {
	signatures *crypto.SignatureVerifier
	clock      Clock
}

// NewVerifier reads the public key of gateway, in base64.
func NewVerifier(publicKey, environment string, clock Clock) (*Verifier, error) {
	raw, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(raw) != crypto.PublicKeySize {
		return nil, fmt.Errorf("the public key of gateway must be %d bytes in base64", crypto.PublicKeySize)
	}
	// Compared as bytes: several texts decode to the same key.
	if base64.StdEncoding.EncodeToString(raw) == examplePublicKey && environment != developmentEnvironment {
		return nil, errors.New("the public key is the one of .env.example: it is refused outside development")
	}
	signatures, err := crypto.NewSignatureVerifier(raw)
	if err != nil {
		return nil, err
	}
	return &Verifier{signatures: signatures, clock: clock}, nil
}

// Verify returns the user of a token: ErrInvalid for one that gateway did not
// sign or that is malformed, ErrExpired for one that is too old.
func (v *Verifier) Verify(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != header {
		return "", ErrInvalid
	}
	signature, err := encoding.DecodeString(parts[2])
	if err != nil || !v.signatures.Verify([]byte(parts[0]+"."+parts[1]), signature) {
		return "", ErrInvalid
	}
	payload, err := encoding.DecodeString(parts[1])
	if err != nil {
		return "", ErrInvalid
	}
	var c claims
	if err := json.Unmarshal(payload, &c); err != nil || c.Issuer != issuer || c.Subject == "" {
		return "", ErrInvalid
	}
	now := v.clock.Now()
	issued, expires := time.Unix(c.IssuedAt, 0), time.Unix(c.ExpiresAt, 0)
	if expires.Sub(issued) > Lifetime || issued.After(now.Add(clockSkew)) {
		return "", ErrInvalid
	}
	if !now.Before(expires) {
		return "", ErrExpired
	}
	return c.Subject, nil
}
