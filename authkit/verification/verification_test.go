package verification_test

import (
	"strings"
	"testing"

	"github.com/Chezrush/AREA/authkit/verification"
)

type secrets struct{}

func (secrets) NewToken() string              { return "value" }
func (secrets) HashToken(token string) []byte { return []byte("hash of " + token) }

func TestATokenComesWithItsDigest(t *testing.T) {
	got := verification.New(secrets{})
	if got.Value != "value" || string(got.Hash) != "hash of value" {
		t.Fatalf("New() = %q, %q", got.Value, got.Hash)
	}
}

func TestPlausible(t *testing.T) {
	for token, want := range map[string]bool{
		"": false, "a": true, strings.Repeat("a", 256): true, strings.Repeat("a", 257): false,
	} {
		if got := verification.Plausible(token); got != want {
			t.Errorf("Plausible(%d bytes) = %v", len(token), got)
		}
	}
}
