package passkey

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Chezrush/AREA/authkit/storage"
)

// The kinds of the ceremonies of assertions.
const (
	secondStep       = "second_step"
	reauthentication = "reauthentication"
)

// Errors of the assertions.
var (
	// ErrCloned refuses a passkey whose counter did not go up: it may have been copied. It is also
	// an ErrRejected.
	ErrCloned = fmt.Errorf("%w: the signature counter did not go up", ErrRejected)
	// ErrNoPasskey means that the account has no passkey on this host.
	ErrNoPasskey = errors.New("passkey: the account has none")
)

// BeginSecondStep returns the options of navigator.credentials.get for the second step of a
// sign-in, bound to its challenge. userID is that of the challenge. It returns ErrNoPasskey.
func (p *Passkeys) BeginSecondStep(ctx context.Context, userID uuid.UUID, challenge string) (Ceremony, error) {
	return p.begin(ctx, userID, secondStep, challenge)
}

// VerifySecondStep checks the answer to BeginSecondStep, the JSON of the PublicKeyCredential.
func (p *Passkeys) VerifySecondStep(ctx context.Context, userID uuid.UUID, challenge string, response []byte) error {
	return p.verify(ctx, userID, secondStep, challenge, response)
}

// BeginReauthentication returns the options of navigator.credentials.get to prove again who the
// user of a session is. It returns ErrNoPasskey.
func (p *Passkeys) BeginReauthentication(ctx context.Context, userID uuid.UUID, token string) (Ceremony, error) {
	return p.begin(ctx, userID, reauthentication, token)
}

// Reauthentication is the answer to BeginReauthentication as a session.Proof, for
// session.Reauthentication.Reauthenticate with the same token.
func (p *Passkeys) Reauthentication(token string, response []byte) Proof {
	return Proof{passkeys: p, token: token, response: response}
}

// Proof is an assertion that waits to be checked against the user of a session.
type Proof struct {
	passkeys *Passkeys
	token    string
	response []byte
}

// Verify returns nil when the assertion is that of a passkey of user.
func (proof Proof) Verify(ctx context.Context, user storage.User) error {
	return proof.passkeys.verify(ctx, user.ID, reauthentication, proof.token, proof.response)
}

func (p *Passkeys) begin(ctx context.Context, userID uuid.UUID, kind, binding string) (Ceremony, error) {
	staff, err := p.requireTOTP(ctx, userID)
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey assertion: %w", err)
	}
	owner, err := p.account(ctx, userID, "")
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey assertion: %w", err)
	}
	if len(owner.credentials) == 0 {
		return Ceremony{}, ErrNoPasskey
	}
	verified := mustVerify(kind, staff)
	assertion, data, err := p.webauthn.BeginLogin(owner,
		webauthn.WithChallenge(p.secrets.RandomBytes(challengeBytes)),
		webauthn.WithUserVerification(verification(verified)))
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey assertion: %w", err)
	}
	ceremony, err := p.save(ctx, userID, kind, binding, assertion.Response, data)
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey assertion: %w", err)
	}
	return ceremony, nil
}

// mustVerify says whether the authenticator has to verify the user (PIN, biometry): always for a
// re-authentication, where the passkey stands in for the password, and always for the staff.
func mustVerify(kind string, staff bool) bool { return staff || kind == reauthentication }

// verify checks an assertion and records its counter and time.
func (p *Passkeys) verify(ctx context.Context, userID uuid.UUID, kind, binding string, response []byte) error {
	data, err := p.take(ctx, userID, kind, binding)
	if err != nil {
		return fmt.Errorf("verify passkey: %w", err)
	}
	if len(response) > maxResponse {
		return p.rejected(ctx, userID, errors.New("the answer is too large"))
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return p.rejected(ctx, userID, err)
	}
	staff, err := p.requireTOTP(ctx, userID)
	if err != nil {
		return fmt.Errorf("verify passkey: %w", err)
	}
	owner, err := p.account(ctx, userID, "")
	if err != nil {
		return fmt.Errorf("verify passkey: %w", err)
	}
	stored := owner.stored
	// One removed since the ceremony began must not stop the others from answering it.
	data.AllowedCredentialIDs = slices.DeleteFunc(data.AllowedCredentialIDs, func(allowed []byte) bool {
		return !slices.ContainsFunc(stored, func(s storage.Passkey) bool { return bytes.Equal(s.CredentialID, allowed) })
	})
	index := slices.IndexFunc(stored, func(s storage.Passkey) bool { return bytes.Equal(s.CredentialID, parsed.RawID) })
	if index < 0 {
		return p.rejected(ctx, userID, errors.New("not a passkey of the account"))
	}
	credential, err := p.webauthn.ValidateLogin(owner, data, parsed)
	if err != nil {
		return p.rejected(ctx, userID, err)
	}
	if mustVerify(kind, staff) && !parsed.Response.AuthenticatorData.Flags.HasUserVerified() {
		return p.rejected(ctx, userID, errors.New("the user was not verified"))
	}
	if credential.Authenticator.CloneWarning {
		return p.cloned(ctx, userID, stored[index].ID)
	}
	// The store compares the counters again: two copies answering at once cannot both pass.
	err = p.store.UsePasskey(ctx, stored[index].ID, credential.Authenticator.SignCount, credential.Flags.BackupState, p.clock.Now())
	if errors.Is(err, storage.ErrStaleCounter) {
		return p.cloned(ctx, userID, stored[index].ID)
	}
	if errors.Is(err, storage.ErrNotFound) {
		return p.rejected(ctx, userID, errors.New("the passkey was removed meanwhile"))
	}
	if err != nil {
		return fmt.Errorf("verify passkey: %w", err)
	}
	return nil
}

func (p *Passkeys) cloned(ctx context.Context, userID, passkeyID uuid.UUID) error {
	p.logger.WarnContext(ctx, "passkey.possible_clone",
		slog.String("user_id", userID.String()), slog.String("passkey_id", passkeyID.String()))
	return ErrCloned
}
