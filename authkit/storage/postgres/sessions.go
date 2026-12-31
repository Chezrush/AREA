package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

// CreateSession stores a session and the last login of its user.
func (s *Store) CreateSession(ctx context.Context, session storage.NewSession) error {
	params := db.CreateSessionParams{
		ID:         id(session.ID),
		UserID:     id(session.UserID),
		TokenHash:  session.TokenHash,
		ExpiresAt:  timestamp(session.ExpiresAt),
		Now:        timestamp(session.CreatedAt),
		BackOffice: session.BackOffice,
		Aal:        1,
	}
	if second := session.SecondFactor; second != nil {
		params.Aal = 2
		params.SecondFactorAt = timestamp(second.At)
		params.SecondFactorMethod = pgtype.Text{String: second.Method, Valid: true}
	}
	if session.ChallengeID != uuid.Nil() {
		params.ChallengeID = id(session.ChallengeID)
	}
	created, err := s.queries.CreateSession(ctx, params)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if created == 0 {
		return s.notCreated(ctx, &session)
	}
	return nil
}

// notCreated says why CreateSession wrote nothing.
func (s *Store) notCreated(ctx context.Context, session *storage.NewSession) error {
	if !session.BackOffice {
		return storage.ErrChallengeSpent
	}
	roles, err := s.queries.ListStaffRoles(ctx, id(session.UserID))
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if session.SecondFactor == nil || len(roles) == 0 {
		return storage.ErrBackOfficeRefused
	}
	return storage.ErrChallengeSpent
}

// Session returns the unexpired session of a token hash, without its token.
func (s *Store) Session(ctx context.Context, tokenHash []byte, now time.Time) (storage.Session, error) {
	row, err := s.queries.GetSessionUser(ctx, db.GetSessionUserParams{TokenHash: tokenHash, Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.Session{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.Session{}, fmt.Errorf("read session: %w", err)
	}
	session := storage.Session{
		User: user(db.User{
			ID:               row.ID,
			Email:            row.Email,
			EmailConfirmedAt: row.EmailConfirmedAt,
			CreatedAt:        row.CreatedAt,
		}),
		CreatedAt:      row.OpenedAt.Time.UTC(),
		LastUsedAt:     row.LastUsedAt.Time.UTC(),
		ExpiresAt:      row.ExpiresAt.Time.UTC(),
		BackOffice:     row.BackOffice,
		AssuranceLevel: int(row.Aal),
	}
	for _, role := range row.Roles {
		session.Roles = append(session.Roles, principal.Role(role))
	}
	if row.SecondFactorAt.Valid {
		session.SecondFactor = &storage.SecondFactor{Method: row.SecondFactorMethod.String, At: row.SecondFactorAt.Time.UTC()}
	}
	return session, nil
}

// UseSession records a use of a session that is still there.
func (s *Store) UseSession(ctx context.Context, tokenHash []byte, now, expiresAt time.Time) error {
	used, err := s.queries.UseSession(ctx, db.UseSessionParams{TokenHash: tokenHash, Now: timestamp(now), ExpiresAt: timestamp(expiresAt)})
	if err != nil {
		return fmt.Errorf("use session: %w", err)
	}
	if used == 0 {
		return storage.ErrNotFound
	}
	return nil
}

// DeleteSession removes the session of a token hash, if there is one.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	if _, err := s.queries.DeleteSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
