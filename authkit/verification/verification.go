// Package verification makes and checks the single-use tokens sent to a user. Only the digest of a
// token is stored: reading the database gives no usable token.
package verification

// maxLength is the limit of the API contract, in characters.
const maxLength = 256

// Secrets makes random tokens and their digest.
type Secrets interface {
	NewToken() string
	HashToken(token string) []byte
}

// Token is a new token: its value for the user, its digest for the store.
type Token struct {
	Value string
	Hash  []byte
}

// New returns a fresh token.
func New(secrets Secrets) Token {
	value := secrets.NewToken()
	return Token{Value: value, Hash: secrets.HashToken(value)}
}

// Plausible tells whether token can be one of New: anything else is refused before the store.
func Plausible(token string) bool {
	return token != "" && len(token) <= maxLength
}
