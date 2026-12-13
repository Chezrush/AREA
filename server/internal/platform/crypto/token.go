package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// tokenBytes is the entropy of a token: too large to guess, so a plain digest
// is enough to store it.
const tokenBytes = 32

// NewToken returns a random secret, safe in a URL and in a header.
func NewToken() string {
	b := make([]byte, tokenBytes)
	_, _ = rand.Read(b) // never fails: it stops the program instead
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken is what the database keeps of a token: its SHA-256 digest.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
