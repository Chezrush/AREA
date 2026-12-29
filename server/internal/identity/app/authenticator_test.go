package app_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"slices"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

const origin = "http://localhost:8080"

// virtualKey is a security key with one ES256 credential. Its counter and handle may be changed.
type virtualKey struct {
	key     *ecdsa.PrivateKey
	id      []byte
	handle  []byte
	counter uint32
}

func newVirtualKey(t *testing.T, id string) *virtualKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &virtualKey{key: key, id: []byte(id)}
}

// registrationAnswer is what a new virtual key answers to the options of
// navigator.credentials.create, from a page on from.
func registrationAnswer(t *testing.T, options []byte, from string, id []byte) []byte {
	t.Helper()
	return newVirtualKey(t, string(id)).create(t, options, from)
}

// create answers navigator.credentials.create.
func (k *virtualKey) create(t *testing.T, options []byte, from string) []byte {
	t.Helper()
	var o struct {
		Challenge string `json:"challenge"`
		User      struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(options, &o); err != nil {
		t.Fatal(err)
	}
	handle, err := base64.RawURLEncoding.DecodeString(o.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	k.handle = handle
	id, key := k.id, k.key
	point, err := key.PublicKey.Bytes() // 0x04, x, y
	if err != nil {
		t.Fatal(err)
	}
	cose, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		t.Fatal(err)
	}
	host := sha256.Sum256([]byte("localhost"))
	// Flags: user present and verified, attested credential data. Then the counter and the AAGUID.
	data := binary.BigEndian.AppendUint32(append(host[:], 0x45), k.counter)
	data = append(data, make([]byte, 16)...)
	data = binary.BigEndian.AppendUint16(data, uint16(len(id))) //nolint:gosec // G115: a few bytes
	data = slices.Concat(data, id, cose)
	object, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": data})
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	client, err := json.Marshal(map[string]any{"type": "webauthn.create", "challenge": o.Challenge, "origin": from})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := json.Marshal(map[string]any{
		"id": b64(id), "rawId": b64(id), "type": "public-key",
		"response": map[string]any{"clientDataJSON": b64(client), "attestationObject": b64(object)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return answer
}

// get answers navigator.credentials.get, on the origin of the tests.
func (k *virtualKey) get(t *testing.T, options []byte) []byte {
	t.Helper()
	var o struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(options, &o); err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	client, err := json.Marshal(map[string]any{"type": "webauthn.get", "challenge": o.Challenge, "origin": origin})
	if err != nil {
		t.Fatal(err)
	}
	host := sha256.Sum256([]byte("localhost"))
	// Flags: user present and verified. Then the counter.
	data := binary.BigEndian.AppendUint32(append(host[:], 0x05), k.counter)
	digest := sha256.Sum256(client)
	signed := sha256.Sum256(slices.Concat(data, digest[:]))
	signature, err := ecdsa.SignASN1(rand.Reader, k.key, signed[:])
	if err != nil {
		t.Fatal(err)
	}
	answer, err := json.Marshal(map[string]any{
		"id": b64(k.id), "rawId": b64(k.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON": b64(client), "authenticatorData": b64(data),
			"signature": b64(signature), "userHandle": b64(k.handle),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return answer
}
