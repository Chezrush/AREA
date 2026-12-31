package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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

// RandomBytes returns n random bytes, for a secret that has its own format.
func RandomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails: it stops the program instead
	return b
}

// HashToken is what the database keeps of a token: its SHA-256 digest.
func HashToken(token string) []byte {
	return Digest([]byte(token))
}

// Digest is the SHA-256 of content, to tell two versions of it apart. It does
// not protect a secret that can be guessed.
func Digest(content []byte) []byte {
	sum := sha256.Sum256(content)
	return sum[:]
}

// RandomHex returns n random bytes in hexadecimal.
func RandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails: it stops the program instead
	return hex.EncodeToString(b)
}
