package authtoken_test

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

const user = "0198c0de-0000-7000-8000-000000000000"

var start = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

// keyPair returns a fresh seed and its public key, in base64.
func keyPair(t *testing.T) (seed, public string) {
	t.Helper()
	pub, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(private.Seed()), base64.StdEncoding.EncodeToString(pub)
}

func pair(t *testing.T, now authtoken.Clock) (*authtoken.Issuer, *authtoken.Verifier) {
	t.Helper()
	seed, public := keyPair(t)
	issuer, err := authtoken.NewIssuer(seed, "production", now)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := authtoken.NewVerifier(public, "production", now)
	if err != nil {
		t.Fatal(err)
	}
	return issuer, verifier
}

func TestATokenNamesItsUser(t *testing.T) {
	issuer, verifier := pair(t, clock.NewFake(start))
	got, err := verifier.Verify(issuer.Issue(user))
	if err != nil || got != user {
		t.Fatalf("Verify() = %q, %v", got, err)
	}
}

func TestATokenOlderThanItsLifetimeIsRefused(t *testing.T) {
	now := clock.NewFake(start)
	issuer, verifier := pair(t, now)
	token := issuer.Issue(user)

	now.Advance(authtoken.Lifetime - time.Second)
	if _, err := verifier.Verify(token); err != nil {
		t.Fatalf("after 59 s: %v", err)
	}
	now.Advance(time.Second)
	if _, err := verifier.Verify(token); !errors.Is(err, authtoken.ErrExpired) {
		t.Fatalf("after 60 s: %v", err)
	}
}

func TestForgedTokensAreRefused(t *testing.T) {
	now := clock.NewFake(start)
	issuer, verifier := pair(t, now)
	other, _ := pair(t, now)
	token := issuer.Issue(user)
	parts := strings.Split(token, ".")
	encode := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

	for name, forged := range map[string]string{
		"empty":             "",
		"not a token":       "session-secret",
		"another key":       other.Issue(user),
		"other payload":     parts[0] + "." + encode(`{"iss":"gateway","sub":"someone","iat":1,"exp":2}`) + "." + parts[2],
		"no signature":      parts[0] + "." + parts[1] + ".",
		"algorithm none":    encode(`{"alg":"none","typ":"JWT"}`) + "." + parts[1] + ".",
		"one part too few":  parts[0] + "." + parts[1],
		"one part too many": token + ".x",
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := verifier.Verify(forged); !errors.Is(err, authtoken.ErrInvalid) || got != "" {
				t.Fatalf("Verify() = %q, %v", got, err)
			}
		})
	}
}

// Claims that only the holder of the key could sign, but that gateway never does.
func TestSignedTokensWithWrongClaimsAreRefused(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := authtoken.NewVerifier(base64.StdEncoding.EncodeToString(public), "production", clock.NewFake(start))
	if err != nil {
		t.Fatal(err)
	}
	sign := func(claims string) string {
		signed := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"EdDSA","typ":"JWT"}`)) + "." +
			base64.RawURLEncoding.EncodeToString([]byte(claims))
		return signed + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, []byte(signed)))
	}
	iat := start.Unix()
	claims := func(iss, sub string, issued, expires int64) string {
		return fmt.Sprintf(`{"iss":%q,"sub":%q,"iat":%d,"exp":%d}`, iss, sub, issued, expires)
	}
	if _, err := verifier.Verify(sign(claims("gateway", user, iat, iat+60))); err != nil {
		t.Fatalf("the reference token: %v", err)
	}
	for name, payload := range map[string]string{
		"another issuer":       claims("engine", user, iat, iat+60),
		"no user":              claims("gateway", "", iat, iat+60),
		"lives too long":       claims("gateway", user, iat, iat+3600),
		"issued in the future": claims("gateway", user, iat+30, iat+90),
		"not JSON":             "x",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := verifier.Verify(sign(payload)); !errors.Is(err, authtoken.ErrInvalid) {
				t.Fatalf("Verify() = %v", err)
			}
		})
	}
}

func TestKeysThatCannotBeUsedAreRefused(t *testing.T) {
	const (
		exampleSeed   = "YXJlYS1kZXYtb25seS1nYXRld2F5LXNpZ25pbmctMzI="
		examplePublic = "kjDjfHxkSKg/Men15cKC7K7H8nCayr/DeCdiyZNGFTo="
	)
	now := clock.NewFake(start)
	issuer, err := authtoken.NewIssuer(exampleSeed, "development", now)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := authtoken.NewVerifier(examplePublic, "development", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.Verify(issuer.Issue(user)); err != nil {
		t.Fatalf("the two example keys are not a pair: %v", err)
	}

	for _, key := range []string{"", "not base64", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := authtoken.NewIssuer(key, "development", now); err == nil {
			t.Errorf("NewIssuer(%q) succeeds", key)
		}
		if _, err := authtoken.NewVerifier(key, "development", now); err == nil {
			t.Errorf("NewVerifier(%q) succeeds", key)
		}
	}
	if _, err := authtoken.NewIssuer(exampleSeed, "production", now); err == nil || strings.Contains(err.Error(), exampleSeed) {
		t.Errorf("NewIssuer in production: %v", err)
	}
	// The last two decode to the example key although their text differs.
	for _, key := range []string{examplePublic, examplePublic + "\n", strings.TrimSuffix(examplePublic, "o=") + "p="} {
		if _, err := authtoken.NewVerifier(key, "staging", now); err == nil {
			t.Errorf("NewVerifier accepts %q in staging", key)
		}
	}
}
