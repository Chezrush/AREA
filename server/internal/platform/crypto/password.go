// Package crypto is the only place where the services hash passwords and make
// secret tokens (contract §§ 6 and 17).
package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2id parameters of new hashes, the OWASP baseline: 19 MiB, 2 passes.
// Each hash records its own, so raising them keeps the old hashes valid.
const (
	argonMemory  = 19 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	saltBytes    = 16
	keyBytes     = 32
)

var errMalformedHash = errors.New("crypto: malformed password hash")

var encoding = base64.RawStdEncoding

// HashPassword returns the argon2id hash of password, with a fresh salt, in
// the PHC string format.
func HashPassword(password string) string {
	salt := make([]byte, saltBytes)
	_, _ = rand.Read(salt) // never fails: it stops the program instead
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, keyBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemory, argonTime, argonThreads, encoding.EncodeToString(salt), encoding.EncodeToString(key))
}

// VerifyPassword tells whether password gives hash, a value of HashPassword.
// It fails only when hash cannot be read.
func VerifyPassword(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errMalformedHash
	}
	var version int
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errMalformedHash
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil || passes == 0 || threads == 0 {
		return false, errMalformedHash
	}
	salt, err := encoding.DecodeString(parts[4])
	if err != nil {
		return false, errMalformedHash
	}
	key, err := encoding.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return false, errMalformedHash
	}
	got := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(key))) //nolint:gosec // G115: the length of a key read from our own hash
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}
