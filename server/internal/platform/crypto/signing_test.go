package crypto_test

import (
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

func TestSignatures(t *testing.T) {
	seed := make([]byte, crypto.SigningSeedSize)
	signer, err := crypto.NewSigner(seed)
	if err != nil {
		t.Fatal(err)
	}
	// The public key of the all-zero seed (a known Ed25519 value).
	public := []byte{
		0x3b, 0x6a, 0x27, 0xbc, 0xce, 0xb6, 0xa4, 0x2d, 0x62, 0xa3, 0xa8, 0xd0, 0x2a, 0x6f, 0x0d, 0x73,
		0x65, 0x32, 0x15, 0x77, 0x1d, 0xe2, 0x43, 0xa6, 0x3a, 0xc0, 0x48, 0xa1, 0x8b, 0x59, 0xda, 0x29,
	}
	verifier, err := crypto.NewSignatureVerifier(public)
	if err != nil {
		t.Fatal(err)
	}
	signature := signer.Sign([]byte("message"))
	if !verifier.Verify([]byte("message"), signature) {
		t.Fatal("a good signature is refused")
	}
	if verifier.Verify([]byte("messagf"), signature) {
		t.Fatal("another message is accepted")
	}
}

func TestSigningKeysOfTheWrongSizeAreRefused(t *testing.T) {
	if _, err := crypto.NewSigner(make([]byte, 31)); err == nil {
		t.Error("NewSigner accepts 31 bytes")
	}
	if _, err := crypto.NewSignatureVerifier(make([]byte, 33)); err == nil {
		t.Error("NewSignatureVerifier accepts 33 bytes")
	}
}
