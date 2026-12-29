// Package passkey is the second factor of a passkey or security key (WebAuthn, ADR 0027): its
// registration, its list, and the assertions that prove it at sign-in or re-authentication.
//
// go-webauthn/webauthn parses the answers of the browser and checks their signatures with the Go
// standard library, as pquerna/otp does for TOTP: this package does no cryptography itself. The
// challenges and user handles come from the injected randomness, and the library is only given
// bytes, never a request. Attestation is not asked for and no metadata service is configured, so
// nothing is called over the network.
//
// Every ceremony is bound to an account, a kind and a value that the answer must come with (the
// session or the sign-in challenge), lasts five minutes and is used once, whatever the outcome.
package passkey

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/storage"
)

const (
	// ceremonyTTL is how long an authenticator has to answer.
	ceremonyTTL = 5 * time.Minute
	// maxResponse bounds an answer before it is parsed; a real one is a few kilobytes.
	maxResponse    = 64 << 10
	maxName        = 64
	challengeBytes = 32
	handleBytes    = 64
)

const registration = "registration" // the other kinds of ceremonies are those of the assertions

// Errors of the use cases.
var (
	// ErrNoCeremony means that there is no live ceremony: never begun, older than five minutes,
	// already answered or bound to something else. The client begins again.
	ErrNoCeremony = errors.New("passkey: no ceremony is pending")
	// ErrRejected refuses an answer: wrong origin, host, challenge or signature, a credential of
	// another account, or a user that was not verified when that is required.
	ErrRejected = errors.New("passkey: the answer was rejected")
	// ErrAlreadyRegistered refuses a passkey that is registered already.
	ErrAlreadyRegistered = errors.New("passkey: already registered")
	// ErrNotFound means that the account has no passkey with this identifier.
	ErrNotFound = errors.New("passkey: not found")
	// ErrName refuses a name that is empty, too long or has control characters.
	ErrName = errors.New("passkey: the name is not valid")
	// ErrStaffNeedsTOTP refuses a staff member who has no TOTP: for them a passkey is an
	// addition, never the only factor. They cannot add, use or remove one until TOTP is enabled.
	ErrStaffNeedsTOTP = errors.New("passkey: a staff member enables TOTP first")
)

// Store is what passkeys use.
type Store interface {
	storage.Passkeys
	storage.PasskeyAssertions
	// TOTPCredential returns storage.ErrNotFound when the account has no TOTP secret.
	TOTPCredential(ctx context.Context, userID uuid.UUID) (storage.TOTPCredential, error)
	// Roles returns the platform roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Passkeys runs the use cases of one relying party. The caller re-authenticates the user before a
// registration or a removal, and limits the attempts.
type Passkeys struct {
	webauthn *webauthn.WebAuthn
	rpID     string
	store    Store
	secrets  recovery.Secrets
	clock    Clock
	logger   *slog.Logger
}

// New returns the use cases for a relying party that Validate accepts.
func New(rp RelyingParty, store Store, secrets recovery.Secrets, clock Clock, logger *slog.Logger) (*Passkeys, error) {
	if err := rp.Validate(); err != nil {
		return nil, fmt.Errorf("passkey: %w", err)
	}
	web, android := rp.split()
	engine, err := webauthn.New(&webauthn.Config{
		RPID:                  rp.ID,
		RPDisplayName:         rp.Name,
		RPOrigins:             web,
		RPOpaqueOrigins:       android,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("passkey: %w", err)
	}
	return &Passkeys{webauthn: engine, rpID: rp.ID, store: store, secrets: secrets, clock: clock, logger: logger}, nil
}

// Passkey is a registered passkey, as its owner sees it: neither its key nor its identifier.
type Passkey struct {
	ID         uuid.UUID
	Name       string
	CreatedAt  time.Time
	LastUsedAt time.Time // zero when never used
	Synced     bool      // it is copied to other devices
}

// HasSecondFactor reports whether signing in to the account takes a second step: it has TOTP
// enabled or a passkey on any host. This is the rule to apply, never List or totp.Status alone:
// after a change of relying party, the former passkeys no longer show and must not be forgotten.
func (p *Passkeys) HasSecondFactor(ctx context.Context, userID uuid.UUID) (bool, error) {
	enabled, err := p.store.HasSecondFactor(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("second factor: %w", err)
	}
	return enabled, nil
}

// List returns the passkeys of an account on this host, oldest first.
func (p *Passkeys) List(ctx context.Context, userID uuid.UUID) ([]Passkey, error) {
	stored, err := p.store.Passkeys(ctx, userID, p.rpID)
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	list := make([]Passkey, len(stored))
	for i := range stored {
		list[i] = view(&stored[i])
	}
	return list, nil
}

// Usable reports whether the account can answer with a passkey on this host: it has one, and a
// member of the staff also has TOTP.
func (p *Passkeys) Usable(ctx context.Context, userID uuid.UUID) (bool, error) {
	list, err := p.List(ctx, userID)
	if err != nil || len(list) == 0 {
		return false, err
	}
	_, err = p.requireTOTP(ctx, userID)
	if errors.Is(err, ErrStaffNeedsTOTP) {
		return false, nil
	}
	return err == nil, err
}

// Rename changes the name of a passkey of the account.
func (p *Passkeys) Rename(ctx context.Context, userID, passkeyID uuid.UUID, name string) error {
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	return notFound("rename passkey", p.store.RenamePasskey(ctx, userID, p.rpID, passkeyID, name))
}

// Delete removes a passkey of the account. TOTP is not touched, and a staff member without it
// removes nothing (ErrStaffNeedsTOTP). The recovery codes go with the last factor.
func (p *Passkeys) Delete(ctx context.Context, userID, passkeyID uuid.UUID) error {
	staff, err := p.staff(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete passkey: %w", err)
	}
	err = p.store.DeletePasskey(ctx, userID, p.rpID, passkeyID, staff, p.clock.Now())
	if errors.Is(err, storage.ErrTOTPRequired) {
		return ErrStaffNeedsTOTP
	}
	if err := notFound("delete passkey", err); err != nil {
		return err
	}
	p.logger.InfoContext(ctx, "passkey.deleted", slog.String("user_id", userID.String()))
	return nil
}

func (p *Passkeys) staff(ctx context.Context, userID uuid.UUID) (bool, error) {
	roles, err := p.store.Roles(ctx, userID)
	if err != nil {
		return false, err
	}
	return principal.Principal{UserID: userID, Roles: roles}.Staff(), nil
}

// requireTOTP refuses a staff member without a confirmed TOTP, and says whether the account is one
// of the staff.
func (p *Passkeys) requireTOTP(ctx context.Context, userID uuid.UUID) (bool, error) {
	staff, err := p.staff(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("passkey: %w", err)
	}
	if !staff {
		return false, nil
	}
	credential, err := p.store.TOTPCredential(ctx, userID)
	if errors.Is(err, storage.ErrNotFound) || (err == nil && credential.ConfirmedAt.IsZero()) {
		return true, ErrStaffNeedsTOTP
	}
	if err != nil {
		return true, fmt.Errorf("passkey: %w", err)
	}
	return true, nil
}

func view(stored *storage.Passkey) Passkey {
	return Passkey{ID: stored.ID, Name: stored.Name, CreatedAt: stored.CreatedAt, LastUsedAt: stored.LastUsedAt, Synced: stored.BackupState}
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > maxName || strings.ContainsFunc(name, unicode.IsControl) {
		return "", ErrName
	}
	return name, nil
}

func notFound(what string, err error) error {
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
