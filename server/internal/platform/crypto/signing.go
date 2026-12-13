package crypto

import (
	"crypto/ed25519"
	"fmt"
)

// Sizes in bytes of the two halves of an Ed25519 key: the secret seed that
// signs, and the public key that verifies.
const (
	SigningSeedSize = ed25519.SeedSize
	PublicKeySize   = ed25519.PublicKeySize
)

// Signer signs messages with an Ed25519 key.
type Signer struct{ key ed25519.PrivateKey }

// NewSigner returns the signer of a secret seed of SigningSeedSize bytes.
func NewSigner(seed []byte) (*Signer, error) {
	if len(seed) != SigningSeedSize {
		return nil, fmt.Errorf("crypto: a signing seed is %d bytes", SigningSeedSize)
	}
	return &Signer{key: ed25519.NewKeyFromSeed(seed)}, nil
}

// Sign returns the signature of message.
func (s *Signer) Sign(message []byte) []byte { return ed25519.Sign(s.key, message) }

// SignatureVerifier checks the signatures of one Signer. It cannot sign.
type SignatureVerifier struct{ key ed25519.PublicKey }

// NewSignatureVerifier returns the verifier of a public key of PublicKeySize
// bytes.
func NewSignatureVerifier(public []byte) (*SignatureVerifier, error) {
	if len(public) != PublicKeySize {
		return nil, fmt.Errorf("crypto: a public key is %d bytes", PublicKeySize)
	}
	return &SignatureVerifier{key: ed25519.PublicKey(public)}, nil
}

// Verify reports whether signature is the signature of message.
func (v *SignatureVerifier) Verify(message, signature []byte) bool {
	return ed25519.Verify(v.key, message, signature)
}
