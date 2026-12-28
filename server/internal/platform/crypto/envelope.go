package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// KeySize is the size in bytes of an encryption key: AES-256.
const KeySize = 32

const (
	envelopeVersion = 1
	// gcmOverhead is the 12-byte nonce and the 16-byte tag GCM adds.
	gcmOverhead    = 28
	wrappedKeySize = KeySize + gcmOverhead
	keyIDSize      = 8
)

// ErrDecrypt is returned for any sealed value that cannot be opened: wrong key,
// wrong additional data or altered bytes. The cases are not told apart.
var ErrDecrypt = errors.New("crypto: cannot decrypt")

// Envelope encrypts secrets at rest with envelope encryption: each value gets
// its own data key, itself encrypted by the key of the envelope, which never
// reaches the database.
type Envelope struct {
	kek   cipher.AEAD
	keyID string
}

// NewEnvelope returns the envelope of a key of KeySize bytes.
func NewEnvelope(key []byte) (*Envelope, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("crypto: the key must be %d bytes, got %d", KeySize, len(key))
	}
	sum := sha256.Sum256(append([]byte("area key id\x00"), key...))
	return &Envelope{kek: newGCM(key), keyID: hex.EncodeToString(sum[:keyIDSize])}, nil
}

// KeyID names the key without revealing it. It is stored next to sealed values,
// so that a change of key can find the ones still sealed with the old one.
func (e *Envelope) KeyID() string { return e.keyID }

// Seal encrypts plaintext. aad is not stored: it names where the value belongs,
// and Open needs the same one, so a value copied elsewhere does not open.
func (e *Envelope) Seal(plaintext, aad []byte) []byte {
	dataKey := make([]byte, KeySize)
	_, _ = rand.Read(dataKey) // never fails: it stops the program instead
	sealed := seal(e.kek, []byte{envelopeVersion}, dataKey, aad)
	return seal(newGCM(dataKey), sealed, plaintext, aad)
}

// Open decrypts a value returned by Seal.
func (e *Envelope) Open(sealed, aad []byte) ([]byte, error) {
	if len(sealed) < 1+wrappedKeySize+gcmOverhead || sealed[0] != envelopeVersion {
		return nil, ErrDecrypt
	}
	wrapped, data := sealed[1:1+wrappedKeySize], sealed[1+wrappedKeySize:]
	dataKey, err := open(e.kek, wrapped, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	plaintext, err := open(newGCM(dataKey), data, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

// seal appends a fresh nonce, then the ciphertext and its tag, to dst.
func seal(aead cipher.AEAD, dst, plaintext, aad []byte) []byte {
	nonce := make([]byte, aead.NonceSize())
	_, _ = rand.Read(nonce)
	return aead.Seal(append(dst, nonce...), nonce, plaintext, aad)
}

// open reverses seal. sealed is at least gcmOverhead long.
func open(aead cipher.AEAD, sealed, aad []byte) ([]byte, error) {
	nonce, data := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	return aead.Open(nil, nonce, data, aad) //nolint:wrapcheck // Open answers ErrDecrypt and drops the cause
}

// newGCM panics only on a key that is not KeySize bytes, which no caller passes.
func newGCM(key []byte) cipher.AEAD {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err) //nolint:forbidigo // only a key of the wrong size, which no caller passes
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		panic(err) //nolint:forbidigo // only a key of the wrong size, which no caller passes
	}
	return aead
}
