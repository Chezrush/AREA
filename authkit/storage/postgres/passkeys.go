package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

const credentialIndex = "uq_webauthn_credentials_credential_id" //nolint:gosec // G101: a constraint name

var _ storage.Passkeys = (*Store)(nil)

// WebAuthnHandle returns the user handle of an account, set to candidate the first time.
func (s *Store) WebAuthnHandle(ctx context.Context, userID uuid.UUID, candidate []byte) ([]byte, error) {
	handle, err := s.queries.SetWebAuthnHandle(ctx, db.SetWebAuthnHandleParams{ID: id(userID), Handle: candidate})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("set webauthn handle: %w", err)
	}
	return handle, nil
}

// SaveCeremony stores a pending ceremony and drops the expired ones.
func (s *Store) SaveCeremony(ctx context.Context, ceremony storage.Ceremony, now time.Time) error {
	if err := s.queries.DeleteExpiredWebAuthnCeremonies(ctx, timestamp(now)); err != nil {
		return fmt.Errorf("delete expired ceremonies: %w", err)
	}
	err := s.queries.SaveWebAuthnCeremony(ctx, db.SaveWebAuthnCeremonyParams{
		UserID:      id(ceremony.UserID),
		RpID:        ceremony.RPID,
		Kind:        ceremony.Kind,
		BindingHash: ceremony.BindingHash,
		SessionData: ceremony.SessionData,
		ExpiresAt:   timestamp(ceremony.ExpiresAt),
	})
	if err != nil {
		return fmt.Errorf("save ceremony: %w", err)
	}
	return nil
}

// TakeCeremony removes a live ceremony and returns its session data.
func (s *Store) TakeCeremony(ctx context.Context, userID uuid.UUID, rpID, kind string, bindingHash []byte, now time.Time) ([]byte, error) {
	data, err := s.queries.TakeWebAuthnCeremony(ctx, db.TakeWebAuthnCeremonyParams{
		UserID: id(userID), RpID: rpID, Kind: kind, BindingHash: bindingHash, Now: timestamp(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("take ceremony: %w", err)
	}
	return data, nil
}

// CreatePasskey stores a passkey, with the recovery codes of an account that gets its first factor.
func (s *Store) CreatePasskey(ctx context.Context, passkey storage.Passkey, codeHashes [][]byte) (bool, error) {
	first := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, passkey.UserID); err != nil {
			return err
		}
		// The first role may have been given since the ceremony began: it trusts no such passkey.
		roles, err := q.ListStaffRoles(ctx, id(passkey.UserID))
		if err != nil {
			return err
		}
		if len(roles) > 0 {
			if err := requireTOTP(ctx, q, passkey.UserID); err != nil {
				return err
			}
		}
		enabled, err := q.HasSecondFactor(ctx, id(passkey.UserID))
		if err != nil {
			return err
		}
		first = !enabled.Bool
		err = q.CreatePasskey(ctx, db.CreatePasskeyParams{
			ID:              id(passkey.ID),
			UserID:          id(passkey.UserID),
			RpID:            passkey.RPID,
			CredentialID:    passkey.CredentialID,
			PublicKey:       passkey.PublicKey,
			SignCount:       int64(passkey.SignCount),
			Transports:      append([]string{}, passkey.Transports...), // never NULL
			Aaguid:          id(passkey.AAGUID),
			AttestationType: passkey.AttestationType,
			BackupEligible:  passkey.BackupEligible,
			BackupState:     passkey.BackupState,
			Name:            passkey.Name,
			Now:             timestamp(passkey.CreatedAt),
		})
		if err != nil {
			return err
		}
		if first {
			if err := replaceCodes(ctx, q, passkey.UserID, codeHashes, passkey.CreatedAt); err != nil {
				return err
			}
		}
		return s.reportPasskey(ctx, tx, passkey.ID, events.Event{Kind: events.PasskeyAdded, UserID: passkey.UserID, OccurredAt: passkey.CreatedAt})
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == credentialIndex {
		return false, storage.ErrPasskeyExists
	}
	if err != nil {
		return false, fmt.Errorf("create passkey: %w", err)
	}
	return first, nil
}

// Passkeys returns the passkeys of an account on one host.
func (s *Store) Passkeys(ctx context.Context, userID uuid.UUID, rpID string) ([]storage.Passkey, error) {
	rows, err := s.queries.ListPasskeys(ctx, db.ListPasskeysParams{UserID: id(userID), RpID: rpID})
	if err != nil {
		return nil, fmt.Errorf("list passkeys: %w", err)
	}
	passkeys := make([]storage.Passkey, len(rows))
	for i := range rows {
		row := &rows[i]
		passkeys[i] = storage.Passkey{
			ID:              row.ID.Bytes,
			UserID:          row.UserID.Bytes,
			RPID:            row.RpID,
			CredentialID:    row.CredentialID,
			PublicKey:       row.PublicKey,
			SignCount:       uint32(row.SignCount), //nolint:gosec // G115: only a uint32 is ever stored
			Transports:      row.Transports,
			AAGUID:          row.Aaguid.Bytes,
			AttestationType: row.AttestationType,
			BackupEligible:  row.BackupEligible,
			BackupState:     row.BackupState,
			Name:            row.Name,
			CreatedAt:       row.CreatedAt.Time.UTC(),
		}
		if row.LastUsedAt.Valid {
			passkeys[i].LastUsedAt = row.LastUsedAt.Time.UTC()
		}
	}
	return passkeys, nil
}

// RenamePasskey renames a passkey of the account.
func (s *Store) RenamePasskey(ctx context.Context, userID uuid.UUID, rpID string, passkeyID uuid.UUID, name string) error {
	renamed, err := s.queries.RenamePasskey(ctx, db.RenamePasskeyParams{ID: id(passkeyID), UserID: id(userID), RpID: rpID, Name: name})
	if err != nil {
		return fmt.Errorf("rename passkey: %w", err)
	}
	if renamed == 0 {
		return storage.ErrNotFound
	}
	return nil
}

// DeletePasskey removes a passkey of the account, in one transaction with the recovery codes that
// no factor needs any more.
func (s *Store) DeletePasskey(ctx context.Context, userID uuid.UUID, rpID string, passkeyID uuid.UUID, staff bool, now time.Time) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := lockFactors(ctx, q, userID); err != nil {
			return err
		}
		if staff {
			if err := requireTOTP(ctx, q, userID); err != nil {
				return err
			}
		}
		deleted, err := q.DeletePasskey(ctx, db.DeletePasskeyParams{ID: id(passkeyID), UserID: id(userID), RpID: rpID})
		if err != nil {
			return err
		}
		if deleted == 0 {
			return storage.ErrNotFound
		}
		if err := q.DeleteOrphanRecoveryCodes(ctx, id(userID)); err != nil {
			return err
		}
		remains, err := q.HasSecondFactor(ctx, id(userID))
		if err != nil {
			return err
		}
		return s.reportPasskey(ctx, tx, passkeyID, events.Event{Kind: events.PasskeyRemoved, UserID: userID, FactorRemains: remains.Bool, OccurredAt: now})
	})
	if err != nil {
		return fmt.Errorf("delete passkey: %w", err)
	}
	return nil
}

// requireTOTP returns storage.ErrTOTPRequired for an account without a confirmed TOTP secret.
func requireTOTP(ctx context.Context, q *db.Queries, userID uuid.UUID) error {
	totp, err := q.GetTOTPCredential(ctx, id(userID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !totp.ConfirmedAt.Valid) {
		return storage.ErrTOTPRequired
	}
	return err
}

// reportPasskey writes the event of a passkey in the transaction of its change.
func (s *Store) reportPasskey(ctx context.Context, tx pgx.Tx, passkeyID uuid.UUID, e events.Event) error {
	if s.outbox == nil {
		return nil
	}
	// A passkey is added once and removed once.
	e.Key = passkeyID.String()
	return s.outbox.Emit(ctx, tx, e)
}

// HasSecondFactor reports a confirmed TOTP secret or a passkey of the account, on any host.
func (s *Store) HasSecondFactor(ctx context.Context, userID uuid.UUID) (bool, error) {
	enabled, err := s.queries.HasSecondFactor(ctx, id(userID))
	if err != nil {
		return false, fmt.Errorf("read second factors: %w", err)
	}
	return enabled.Bool, nil
}
