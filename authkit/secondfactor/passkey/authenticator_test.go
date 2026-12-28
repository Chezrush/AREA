package passkey_test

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

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
)

// The flags of the authenticator data (WebAuthn § 6.1).
const (
	userPresent    byte = 0x01
	userVerified   byte = 0x04
	backupEligible byte = 0x08
	backedUp       byte = 0x10
	attestedData   byte = 0x40
)

// authenticator is a virtual security key with one ES256 credential. Its fields may be changed to
// answer wrongly.
type authenticator struct {
	key          *ecdsa.PrivateKey
	id           []byte
	userHandle   []byte
	rpID, origin string
	flags        byte
	counter      uint32
}

func newAuthenticator(t *testing.T) *authenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &authenticator{
		key: key, id: secrets{}.RandomBytes(32),
		rpID: rpID, origin: origin, flags: userPresent | userVerified,
	}
}

type options struct {
	Challenge        string `json:"challenge"`
	UserVerification string `json:"userVerification"`
	User             struct {
		ID string `json:"id"`
	} `json:"user"`
	ExcludeCredentials     []struct{ ID string } `json:"excludeCredentials"`
	AllowCredentials       []struct{ ID string } `json:"allowCredentials"`
	AuthenticatorSelection struct {
		UserVerification string `json:"userVerification"`
		ResidentKey      string `json:"residentKey"`
	} `json:"authenticatorSelection"`
	Attestation string `json:"attestation"`
}

func read(t *testing.T, ceremony passkey.Ceremony) options {
	t.Helper()
	var o options
	if err := json.Unmarshal(ceremony.Options, &o); err != nil {
		t.Fatal(err)
	}
	return o
}

var b64 = base64.RawURLEncoding.EncodeToString

func (a *authenticator) clientData(t *testing.T, kind, challenge string) []byte {
	t.Helper()
	return marshal(t, map[string]any{"type": kind, "challenge": challenge, "origin": a.origin})
}

func (a *authenticator) data(flags byte) []byte {
	host := sha256.Sum256([]byte(a.rpID))
	return binary.BigEndian.AppendUint32(append(host[:], flags), a.counter)
}

// create answers navigator.credentials.create with a "none" attestation.
func (a *authenticator) create(t *testing.T, ceremony passkey.Ceremony) []byte {
	t.Helper()
	o := read(t, ceremony)
	handle, err := base64.RawURLEncoding.DecodeString(o.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	a.userHandle = handle
	point, err := a.key.PublicKey.Bytes() // 0x04, x, y
	if err != nil {
		t.Fatal(err)
	}
	// A COSE EC2 key on P-256 for ES256.
	coseKey, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		t.Fatal(err)
	}
	authData := a.data(a.flags | attestedData)
	authData = append(authData, make([]byte, 16)...)                      // AAGUID
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(a.id))) //nolint:gosec // G115: 32 bytes
	authData = slices.Concat(authData, a.id, coseKey)
	object, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData})
	if err != nil {
		t.Fatal(err)
	}
	return a.credential(t, map[string]any{
		"clientDataJSON":    b64(a.clientData(t, "webauthn.create", o.Challenge)),
		"attestationObject": b64(object),
		"transports":        []string{"usb", "made-up", "usb"},
	})
}

func (a *authenticator) credential(t *testing.T, response map[string]any) []byte {
	t.Helper()
	return marshal(t, map[string]any{"id": b64(a.id), "rawId": b64(a.id), "type": "public-key", "response": response})
}

func marshal(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}
