// Package postgres implements storage on PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

const (
	uniqueViolation = "23505"
	emailIndex      = "uq_users_email"
)

// Store implements storage.Store.
type Store struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	outbox  *Outbox // nil: changes are not reported
}

var _ storage.Store = (*Store)(nil)

// New returns the store on pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, queries: db.New(pool)}
}

// WithOutbox returns the store that also writes an event when a second factor is enabled or
// removed, or a password is reset, in the transaction of the change.
func (s *Store) WithOutbox(outbox *Outbox) *Store {
	with := *s
	with.outbox = outbox
	return &with
}

// Account returns the account of email.
func (s *Store) Account(ctx context.Context, email string) (storage.Account, error) {
	row, err := s.queries.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.Account{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.Account{}, fmt.Errorf("read account: %w", err)
	}
	return storage.Account{
		User:             user(row),
		PasswordHash:     row.PasswordHash,
		RegistrationKey:  row.RegistrationKey.String,
		RegistrationDone: row.RegistrationCompletedAt.Valid,
	}, nil
}

// CreateAccount stores the account and its confirmation token in one transaction.
func (s *Store) CreateAccount(ctx context.Context, account storage.NewAccount) (storage.User, error) {
	var created db.User
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		var err error
		created, err = q.CreateUser(ctx, db.CreateUserParams{
			ID:              id(account.ID),
			Email:           account.Email,
			PasswordHash:    account.PasswordHash,
			RegistrationKey: pgtype.Text{String: account.RegistrationKey, Valid: account.RegistrationKey != ""},
			Locale:          pgtype.Text{String: account.Locale, Valid: account.Locale != ""},
			Now:             timestamp(account.CreatedAt),
		})
		if err != nil {
			return err
		}
		return q.CreateEmailConfirmation(ctx, db.CreateEmailConfirmationParams{
			ID:        id(account.ConfirmationID),
			UserID:    created.ID,
			TokenHash: account.TokenHash,
			ExpiresAt: timestamp(account.TokenExpiresAt),
		})
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == emailIndex {
		return storage.User{}, storage.ErrEmailTaken
	}
	if err != nil {
		return storage.User{}, fmt.Errorf("create account: %w", err)
	}
	return user(created), nil
}

// CompleteRegistration records that the confirmation email was sent.
func (s *Store) CompleteRegistration(ctx context.Context, userID uuid.UUID, now time.Time) error {
	if err := s.queries.CompleteRegistration(ctx, db.CompleteRegistrationParams{ID: id(userID), Now: timestamp(now)}); err != nil {
		return fmt.Errorf("complete registration: %w", err)
	}
	return nil
}

// RemoveUnconfirmed deletes an account that is not confirmed.
func (s *Store) RemoveUnconfirmed(ctx context.Context, userID uuid.UUID) error {
	if err := s.queries.DeleteUnconfirmedUser(ctx, id(userID)); err != nil {
		return fmt.Errorf("delete unconfirmed account: %w", err)
	}
	return nil
}

// ConfirmationPasswordHash returns the password hash behind a live token.
func (s *Store) ConfirmationPasswordHash(ctx context.Context, tokenHash []byte, now time.Time) (string, error) {
	hash, err := s.queries.GetConfirmationPasswordHash(ctx, db.GetConfirmationPasswordHashParams{TokenHash: tokenHash, Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read confirmation: %w", err)
	}
	return hash, nil
}

// ConfirmEmail uses up a live token and confirms its account.
func (s *Store) ConfirmEmail(ctx context.Context, tokenHash []byte, now time.Time) error {
	_, err := s.queries.ConfirmEmail(ctx, db.ConfirmEmailParams{TokenHash: tokenHash, Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("confirm email: %w", err)
	}
	return nil
}

func id(u uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: u, Valid: true} }

func timestamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func user(u db.User) storage.User {
	return storage.User{
		ID:        u.ID.Bytes,
		Email:     u.Email,
		Confirmed: u.EmailConfirmedAt.Valid,
		CreatedAt: u.CreatedAt.Time.UTC(),
		// The zero value when the password was never replaced.
		PasswordChangedAt: u.PasswordChangedAt.Time.UTC(),
	}
}
