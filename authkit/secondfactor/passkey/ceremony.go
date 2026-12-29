package passkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Chezrush/AREA/authkit/storage"
)

// Ceremony is what the client needs to call its authenticator.
type Ceremony struct {
	// Options is the publicKey object of navigator.credentials.create or get, in its JSON form
	// (PublicKeyCredential.parseCreationOptionsFromJSON and parseRequestOptionsFromJSON).
	Options   json.RawMessage
	ExpiresAt time.Time
}

// account is what the library asks about the user of a ceremony.
type account struct {
	handle      []byte
	name        string
	credentials []webauthn.Credential
	stored      []storage.Passkey // the same ones, in the same order
}

func (a account) WebAuthnID() []byte                         { return a.handle }
func (a account) WebAuthnName() string                       { return a.name }
func (a account) WebAuthnDisplayName() string                { return a.name }
func (a account) WebAuthnCredentials() []webauthn.Credential { return a.credentials }

// account returns the user of a ceremony, with their passkeys on this host.
func (p *Passkeys) account(ctx context.Context, userID uuid.UUID, name string) (account, error) {
	handle, err := p.store.WebAuthnHandle(ctx, userID, p.secrets.RandomBytes(handleBytes))
	if err != nil {
		return account{}, err
	}
	stored, err := p.store.Passkeys(ctx, userID, p.rpID)
	if err != nil {
		return account{}, err
	}
	user := account{handle: handle, name: name, credentials: make([]webauthn.Credential, len(stored)), stored: stored}
	for i := range stored {
		transports := make([]protocol.AuthenticatorTransport, len(stored[i].Transports))
		for j, transport := range stored[i].Transports {
			transports[j] = protocol.AuthenticatorTransport(transport)
		}
		user.credentials[i] = webauthn.Credential{
			ID:        stored[i].CredentialID,
			PublicKey: stored[i].PublicKey,
			Transport: transports,
			// The library refuses an assertion whose backup eligibility changed.
			Flags:         webauthn.CredentialFlags{BackupEligible: stored[i].BackupEligible},
			Authenticator: webauthn.Authenticator{SignCount: stored[i].SignCount},
		}
	}
	return user, nil
}

// verification asks the authenticator to verify the user (PIN, biometry), or only prefers it.
func verification(required bool) protocol.UserVerificationRequirement {
	if required {
		return protocol.VerificationRequired
	}
	return protocol.VerificationPreferred
}

// save keeps what the answer will be checked against and returns what the client needs.
func (p *Passkeys) save(ctx context.Context, userID uuid.UUID, kind, binding string, options any, data *webauthn.SessionData) (Ceremony, error) {
	if binding == "" {
		return Ceremony{}, errors.New("a ceremony needs a binding")
	}
	encodedOptions, err := json.Marshal(options)
	if err != nil {
		return Ceremony{}, fmt.Errorf("encode options: %w", err)
	}
	encodedData, err := json.Marshal(data)
	if err != nil {
		return Ceremony{}, fmt.Errorf("encode session data: %w", err)
	}
	now := p.clock.Now()
	ceremony := storage.Ceremony{
		UserID: userID, RPID: p.rpID, Kind: kind,
		BindingHash: p.secrets.HashToken(binding),
		SessionData: encodedData,
		ExpiresAt:   now.Add(ceremonyTTL),
	}
	if err := p.store.SaveCeremony(ctx, ceremony, now); err != nil {
		return Ceremony{}, err
	}
	return Ceremony{Options: encodedOptions, ExpiresAt: ceremony.ExpiresAt}, nil
}

// take uses up the pending ceremony and returns its session data.
func (p *Passkeys) take(ctx context.Context, userID uuid.UUID, kind, binding string) (webauthn.SessionData, error) {
	var data webauthn.SessionData
	encoded, err := p.store.TakeCeremony(ctx, userID, p.rpID, kind, p.secrets.HashToken(binding), p.clock.Now())
	if errors.Is(err, storage.ErrNotFound) {
		return data, ErrNoCeremony
	}
	if err != nil {
		return data, err
	}
	if err := json.Unmarshal(encoded, &data); err != nil {
		return data, fmt.Errorf("decode session data: %w", err)
	}
	return data, nil
}

// rejected logs why an answer is refused, which its sender is not told, and returns ErrRejected.
func (p *Passkeys) rejected(ctx context.Context, userID uuid.UUID, cause error) error {
	reason := cause.Error()
	if detailed, ok := errors.AsType[*protocol.Error](cause); ok {
		reason = detailed.Details + ": " + detailed.DevInfo
	}
	p.logger.InfoContext(ctx, "passkey.rejected", slog.String("user_id", userID.String()), slog.String("reason", reason))
	return fmt.Errorf("%w: %w", ErrRejected, cause)
}
