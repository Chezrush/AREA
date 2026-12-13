package crypto_test

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

func TestPasswordHashIsSaltedArgon2id(t *testing.T) {
	const password = "correct horse battery"
	first := crypto.HashPassword(password)
	second := crypto.HashPassword(password)

	if !strings.HasPrefix(first, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash %q does not carry the expected algorithm and parameters", first)
	}
	if first == second {
		t.Fatal("two hashes of one password are equal: the salt is not random")
	}
	if strings.Contains(first, password) {
		t.Fatal("the password is readable in the hash")
	}
	for _, hash := range []string{first, second} {
		if ok, err := crypto.VerifyPassword(password, hash); err != nil || !ok {
			t.Fatalf("VerifyPassword(right) = %v, %v", ok, err)
		}
		if ok, err := crypto.VerifyPassword(password+"!", hash); err != nil || ok {
			t.Fatalf("VerifyPassword(wrong) = %v, %v", ok, err)
		}
	}
}

// A hash made with other parameters stays verifiable after they are raised.
func TestVerifyUsesTheParametersOfTheHash(t *testing.T) {
	salt := []byte("somesaltsomesalt")
	key := argon2.IDKey([]byte("password"), salt, 3, 64, 2, 24)
	hash := "$argon2id$v=19$m=64,t=3,p=2$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
	if ok, err := crypto.VerifyPassword("password", hash); err != nil || !ok {
		t.Fatalf("VerifyPassword() = %v, %v", ok, err)
	}
}

func TestVerifyRefusesAMalformedHash(t *testing.T) {
	valid := crypto.HashPassword("correct horse battery")
	parts := strings.Split(valid, "$")
	with := func(i int, value string) string {
		altered := append([]string(nil), parts...)
		altered[i] = value
		return strings.Join(altered, "$")
	}
	for name, hash := range map[string]string{
		"empty":           "",
		"other algorithm": with(1, "argon2i"),
		"other version":   with(2, "v=16"),
		"no parameters":   with(3, "m=64"),
		"zero passes":     with(3, "m=64,t=0,p=1"),
		"salt not base64": with(4, "!!"),
		"key not base64":  with(5, "!!"),
		"no key":          with(5, ""),
	} {
		t.Run(name, func(t *testing.T) {
			if ok, err := crypto.VerifyPassword("correct horse battery", hash); err == nil || ok {
				t.Fatalf("VerifyPassword() = %v, %v, want an error", ok, err)
			}
		})
	}
}

func TestTokens(t *testing.T) {
	first, second := crypto.NewToken(), crypto.NewToken()
	if first == second {
		t.Fatal("two tokens are equal")
	}
	if raw, err := base64.RawURLEncoding.DecodeString(first); err != nil || len(raw) != 32 {
		t.Fatalf("token %q: %d bytes, %v, want 32 URL-safe bytes", first, len(raw), err)
	}
	// SHA-256("abc"), FIPS 180-2.
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := hex.EncodeToString(crypto.HashToken("abc")); got != want {
		t.Fatalf("HashToken() = %s, want its SHA-256", got)
	}
}
