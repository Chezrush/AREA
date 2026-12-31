package passkey

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/storage"
)

// Registered is the result of a registration.
type Registered struct {
	Passkey Passkey
	// RecoveryCodes are given once, when the passkey is the first second factor of the account.
	RecoveryCodes []string
}

// BeginRegistration returns the options of navigator.credentials.create, which exclude the
// passkeys of the account. binding is the session token. It returns ErrStaffNeedsTOTP for a staff
// member without TOTP.
func (p *Passkeys) BeginRegistration(ctx context.Context, user storage.User, binding string) (Ceremony, error) {
	staff, err := p.requireTOTP(ctx, user.ID)
	if err != nil {
		return Ceremony{}, err
	}
	owner, err := p.account(ctx, user.ID, user.Email)
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey registration: %w", err)
	}
	creation, data, err := p.webauthn.BeginRegistration(owner,
		webauthn.WithExclusions(webauthn.Credentials(owner.credentials).CredentialDescriptors()),
		func(options *protocol.PublicKeyCredentialCreationOptions) error {
			options.Challenge = p.secrets.RandomBytes(challengeBytes)
			options.AuthenticatorSelection.UserVerification = verification(staff)
			return nil
		})
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey registration: %w", err)
	}
	ceremony, err := p.save(ctx, user.ID, registration, binding, creation.Response, data)
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin passkey registration: %w", err)
	}
	return ceremony, nil
}

// FinishRegistration checks the answer of the authenticator, the JSON of the PublicKeyCredential,
// and stores the passkey under name. binding is that of BeginRegistration. A name that is not
// valid leaves the ceremony pending; any other refusal uses it up.
func (p *Passkeys) FinishRegistration(ctx context.Context, userID uuid.UUID, binding, name string, response []byte) (Registered, error) {
	name, err := cleanName(name)
	if err != nil {
		return Registered{}, err
	}
	staff, err := p.requireTOTP(ctx, userID)
	if err != nil {
		return Registered{}, err
	}
	data, err := p.take(ctx, userID, registration, binding)
	if err != nil {
		return Registered{}, fmt.Errorf("finish passkey registration: %w", err)
	}
	if len(response) > maxResponse {
		return Registered{}, p.rejected(ctx, userID, errors.New("the answer is too large"))
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return Registered{}, p.rejected(ctx, userID, err)
	}
	owner, err := p.account(ctx, userID, "")
	if err != nil {
		return Registered{}, fmt.Errorf("finish passkey registration: %w", err)
	}
	credential, err := p.webauthn.CreateCredential(owner, data, parsed)
	if err != nil {
		return Registered{}, p.rejected(ctx, userID, err)
	}
	// The account may have joined the staff since the ceremony began.
	if staff && !credential.Flags.UserVerified {
		return Registered{}, p.rejected(ctx, userID, errors.New("the user was not verified"))
	}
	stored := p.newPasskey(userID, name, credential)
	codes, hashes := recovery.Generate(p.secrets)
	first, err := p.store.CreatePasskey(ctx, stored, hashes)
	if errors.Is(err, storage.ErrPasskeyExists) {
		return Registered{}, ErrAlreadyRegistered
	}
	if errors.Is(err, storage.ErrTOTPRequired) {
		return Registered{}, ErrStaffNeedsTOTP
	}
	if err != nil {
		return Registered{}, fmt.Errorf("finish passkey registration: %w", err)
	}
	if !first {
		codes = nil
	}
	p.logger.InfoContext(ctx, "passkey.registered", slog.String("user_id", userID.String()))
	return Registered{Passkey: view(&stored), RecoveryCodes: codes}, nil
}

func (p *Passkeys) newPasskey(userID uuid.UUID, name string, credential *webauthn.Credential) storage.Passkey {
	// The transports come from the client: only the known ones are kept.
	known := []protocol.AuthenticatorTransport{protocol.USB, protocol.NFC, protocol.BLE, protocol.SmartCard, protocol.Hybrid, protocol.Internal}
	var transports []string
	for _, transport := range credential.Transport {
		if slices.Contains(known, transport) && !slices.Contains(transports, string(transport)) {
			transports = append(transports, string(transport))
		}
	}
	var aaguid uuid.UUID
	copy(aaguid[:], credential.Authenticator.AAGUID)
	return storage.Passkey{
		ID:              uuid.NewV7(),
		UserID:          userID,
		RPID:            p.rpID,
		CredentialID:    credential.ID,
		PublicKey:       credential.PublicKey,
		SignCount:       credential.Authenticator.SignCount,
		Transports:      transports,
		AAGUID:          aaguid,
		AttestationType: credential.AttestationType,
		BackupEligible:  credential.Flags.BackupEligible,
		BackupState:     credential.Flags.BackupState,
		Name:            name,
		CreatedAt:       p.clock.Now(),
	}
}
