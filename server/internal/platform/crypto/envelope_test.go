package crypto_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

func newEnvelope(t *testing.T, fill byte) *crypto.Envelope {
	t.Helper()
	e, err := crypto.NewEnvelope(bytes.Repeat([]byte{fill}, crypto.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestEnvelopeOpensWhatItSealed(t *testing.T) {
	e := newEnvelope(t, 1)
	aad := []byte("row 1")
	for _, plaintext := range []string{"", "ya29.a-third-party-token"} {
		first := e.Seal([]byte(plaintext), aad)
		second := e.Seal([]byte(plaintext), aad)
		if bytes.Equal(first, second) {
			t.Fatal("one value sealed twice gives the same bytes: the data key or the nonce is not random")
		}
		if plaintext != "" && bytes.Contains(first, []byte(plaintext)) {
			t.Fatal("the plaintext is readable in the sealed value")
		}
		got, err := e.Open(first, aad)
		if err != nil || string(got) != plaintext {
			t.Fatalf("Open() = %q, %v, want %q", got, err, plaintext)
		}
	}
}

func TestEnvelopeRefusesAlteredData(t *testing.T) {
	e := newEnvelope(t, 1)
	aad := []byte("row 1")
	sealed := e.Seal([]byte("token"), aad)

	// Every byte counts: version, wrapped data key, nonces, ciphertext and tags.
	for i := range sealed {
		altered := bytes.Clone(sealed)
		altered[i] ^= 1
		if _, err := e.Open(altered, aad); !errors.Is(err, crypto.ErrDecrypt) {
			t.Fatalf("Open() with byte %d altered = %v, want ErrDecrypt", i, err)
		}
	}
	for length := range sealed {
		if _, err := e.Open(sealed[:length], aad); !errors.Is(err, crypto.ErrDecrypt) {
			t.Fatalf("Open() truncated to %d bytes = %v, want ErrDecrypt", length, err)
		}
	}
	if _, err := e.Open(append(bytes.Clone(sealed), 0), aad); !errors.Is(err, crypto.ErrDecrypt) {
		t.Fatalf("Open() with a byte added = %v, want ErrDecrypt", err)
	}
}

func TestEnvelopeBindsKeyAndContext(t *testing.T) {
	e := newEnvelope(t, 1)
	sealed := e.Seal([]byte("token"), []byte("row 1"))

	if _, err := e.Open(sealed, []byte("row 2")); !errors.Is(err, crypto.ErrDecrypt) {
		t.Fatalf("Open() for another row = %v, want ErrDecrypt", err)
	}
	if _, err := newEnvelope(t, 2).Open(sealed, []byte("row 1")); !errors.Is(err, crypto.ErrDecrypt) {
		t.Fatalf("Open() with another key = %v, want ErrDecrypt", err)
	}
}

func TestKeyIDNamesTheKey(t *testing.T) {
	id := newEnvelope(t, 1).KeyID()
	if len(id) != 16 {
		t.Fatalf("KeyID() = %q, want 16 characters", id)
	}
	if again := newEnvelope(t, 1).KeyID(); again != id {
		t.Fatalf("KeyID() of the same key = %q then %q", id, again)
	}
	if other := newEnvelope(t, 2).KeyID(); other == id {
		t.Fatal("two keys have the same id")
	}
}

func TestNewEnvelopeRefusesAKeyOfTheWrongSize(t *testing.T) {
	for _, size := range []int{0, 16, 31, 33} {
		if _, err := crypto.NewEnvelope(make([]byte, size)); err == nil {
			t.Fatalf("NewEnvelope() accepted a key of %d bytes", size)
		}
	}
}
