// Package store persists the connector data in PostgreSQL.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/store/db"
)

// spareConns are the database connections that no refresh can take.
const spareConns = 4

// OpenPool opens a pool that keeps spareConns connections when refreshes hold
// one each. A larger pool_max_conns in databaseURL is kept.
func OpenPool(ctx context.Context, databaseURL string, refreshes int) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("read the database URL: %w", err)
	}
	cfg.MaxConns = max(cfg.MaxConns, int32(min(refreshes, 1000))+spareConns) //nolint:gosec // G115: bounded just here
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open the database pool: %w", err)
	}
	return pool, nil
}

// Store implements app.Store.
type Store struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	// saveTimeout bounds the storing of a refresh, once the provider answered.
	saveTimeout time.Duration
}

var _ app.Store = (*Store)(nil)

// New returns the store on pool.
func New(pool *pgxpool.Pool, saveTimeout time.Duration) *Store {
	return &Store{pool: pool, queries: db.New(pool), saveTimeout: saveTimeout}
}

// CreateState stores a pending authorization.
func (s *Store) CreateState(ctx context.Context, state app.State) error {
	err := s.queries.CreateOAuthState(ctx, db.CreateOAuthStateParams{
		ID:           id(state.ID),
		StateHash:    state.Hash,
		UserID:       id(state.UserID),
		ProviderID:   state.ProviderID,
		KeyID:        text(state.KeyID),
		CodeVerifier: state.CodeVerifier,
		ExpiresAt:    timestamp(state.ExpiresAt),
		ReturnUrl:    text(state.ReturnURL),
		Code:         state.Code,
	})
	if err != nil {
		return fmt.Errorf("create OAuth state: %w", err)
	}
	return nil
}

// ConsumeState removes and returns a live pending authorization of userID.
func (s *Store) ConsumeState(ctx context.Context, hash []byte, userID uuid.UUID, now time.Time) (app.State, error) {
	row, err := s.queries.ConsumeOAuthState(ctx, db.ConsumeOAuthStateParams{StateHash: hash, UserID: id(userID), Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.State{}, app.ErrNotFound
	}
	if err != nil {
		return app.State{}, fmt.Errorf("consume OAuth state: %w", err)
	}
	return app.State{
		ID:           row.ID.Bytes,
		UserID:       row.UserID.Bytes,
		ProviderID:   row.ProviderID,
		KeyID:        row.KeyID.String,
		CodeVerifier: row.CodeVerifier,
	}, nil
}

// TakeAppState removes and returns a live authorization that the app started and
// that has not come back yet, whoever it belongs to.
func (s *Store) TakeAppState(ctx context.Context, hash []byte, now time.Time) (app.State, error) {
	row, err := s.queries.TakeAppState(ctx, db.TakeAppStateParams{StateHash: hash, Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.State{}, app.ErrNotFound
	}
	if err != nil {
		return app.State{}, fmt.Errorf("take OAuth state: %w", err)
	}
	return app.State{
		ID: row.ID.Bytes, UserID: row.UserID.Bytes, ProviderID: row.ProviderID,
		KeyID: row.KeyID.String, CodeVerifier: row.CodeVerifier, ReturnURL: row.ReturnUrl.String,
	}, nil
}

// ConsumeTicket removes and returns the authorization of userID that came back
// to the app with this ticket.
func (s *Store) ConsumeTicket(ctx context.Context, hash []byte, userID uuid.UUID, now time.Time) (app.State, error) {
	row, err := s.queries.ConsumeAppTicket(ctx, db.ConsumeAppTicketParams{StateHash: hash, UserID: id(userID), Now: timestamp(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.State{}, app.ErrNotFound
	}
	if err != nil {
		return app.State{}, fmt.Errorf("consume OAuth ticket: %w", err)
	}
	return app.State{
		ID: row.ID.Bytes, UserID: row.UserID.Bytes, ProviderID: row.ProviderID,
		KeyID: row.KeyID.String, CodeVerifier: row.CodeVerifier, Code: row.Code,
	}, nil
}

// DeleteExpiredStates removes the authorizations that were never finished.
func (s *Store) DeleteExpiredStates(ctx context.Context, now time.Time) error {
	if err := s.queries.DeleteExpiredOAuthStates(ctx, timestamp(now)); err != nil {
		return fmt.Errorf("delete expired OAuth states: %w", err)
	}
	return nil
}

// SaveConnection stores a connection and its tokens in one transaction.
func (s *Store) SaveConnection(ctx context.Context, connection app.Connection, now time.Time, seal func(uuid.UUID) app.Tokens) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		row, err := q.UpsertConnection(ctx, db.UpsertConnectionParams{
			ID:           id(connection.ID),
			UserID:       id(connection.UserID),
			ProviderID:   connection.ProviderID,
			AccountID:    text(connection.AccountID),
			AccountLabel: text(connection.AccountLabel),
			Scopes:       connection.Scopes,
			Now:          timestamp(now),
		})
		if err != nil {
			return err
		}
		tokens := seal(row.ID.Bytes)
		return q.SaveTokens(ctx, db.SaveTokensParams{
			ConnectionID: row.ID,
			KeyID:        tokens.KeyID,
			AccessToken:  tokens.Access,
			RefreshToken: tokens.Refresh,
			Secret:       tokens.Secret,
			ExpiresAt:    optionalTimestamp(tokens.ExpiresAt),
			Now:          timestamp(now),
		})
	})
	if err != nil {
		return fmt.Errorf("save connection: %w", err)
	}
	return nil
}

// Tokens returns the sealed tokens of a connection of userID.
func (s *Store) Tokens(ctx context.Context, userID uuid.UUID, providerID string) (app.Stored, error) {
	row, err := s.queries.GetTokens(ctx, db.GetTokensParams{UserID: id(userID), ProviderID: providerID})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Stored{}, app.ErrNotFound
	}
	if err != nil {
		return app.Stored{}, fmt.Errorf("read tokens: %w", err)
	}
	return stored(db.LockTokensRow(row)), nil
}

// Refresh locks the connection while update runs and stores what it returns.
// ctx bounds the wait for the lock only; what follows does not depend on it, as
// the provider may already have replaced the refresh token.
func (s *Store) Refresh(ctx context.Context, userID uuid.UUID, providerID string, now time.Time,
	update func(app.Stored) (app.Update, error),
) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin refresh: %w", err)
	}
	// Does nothing once committed.
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	q := s.queries.WithTx(tx)
	row, err := q.LockTokens(ctx, db.LockTokensParams{UserID: id(userID), ProviderID: providerID})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock tokens: %w", err)
	}
	change, err := update(stored(row))
	if err != nil {
		return err
	}

	saving, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.saveTimeout)
	defer cancel()
	if change.NeedsReauth != "" {
		if err := q.MarkNeedsReauth(saving, db.MarkNeedsReauthParams{ID: row.ID, Reason: string(change.NeedsReauth), Now: timestamp(now)}); err != nil {
			return fmt.Errorf("mark connection: %w", err)
		}
	}
	if change.Tokens != nil {
		err := q.SaveRefreshedTokens(saving, db.SaveRefreshedTokensParams{
			ConnectionID: row.ID,
			KeyID:        change.Tokens.KeyID,
			AccessToken:  change.Tokens.Access,
			RefreshToken: change.Tokens.Refresh,
			ExpiresAt:    optionalTimestamp(change.Tokens.ExpiresAt),
			Now:          timestamp(now),
		})
		if err != nil {
			return fmt.Errorf("save refreshed tokens: %w", err)
		}
	}
	if err := tx.Commit(saving); err != nil {
		return fmt.Errorf("commit refresh: %w", err)
	}
	return nil
}

// Connections returns the connections of userID, without any token.
func (s *Store) Connections(ctx context.Context, userID uuid.UUID, providerID string, after uuid.UUID, limit int) ([]app.Connection, error) {
	params := db.ListConnectionsParams{UserID: id(userID), ProviderID: text(providerID), PageSize: int32(min(limit, 1000))} //nolint:gosec // G115: bounded just above
	if after != (uuid.UUID{}) {
		params.After = id(after)
	}
	rows, err := s.queries.ListConnections(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	connections := make([]app.Connection, len(rows))
	for i, row := range rows {
		connections[i] = connection(row)
	}
	return connections, nil
}

// Connection returns one connection of userID, without any token.
func (s *Store) Connection(ctx context.Context, userID, connectionID uuid.UUID) (app.Connection, error) {
	row, err := s.queries.GetConnection(ctx, db.GetConnectionParams{ID: id(connectionID), UserID: id(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Connection{}, app.ErrNotFound
	}
	if err != nil {
		return app.Connection{}, fmt.Errorf("read connection: %w", err)
	}
	return connection(row), nil
}

// DeleteConnection removes a connection of userID with its tokens, in one
// transaction, and returns its provider and its sealed tokens.
func (s *Store) DeleteConnection(ctx context.Context, userID, connectionID uuid.UUID) (string, app.Stored, error) {
	var row db.LockConnectionRow
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		var err error
		if row, err = q.LockConnection(ctx, db.LockConnectionParams{ID: id(connectionID), UserID: id(userID)}); err != nil {
			return err
		}
		return q.DeleteConnection(ctx, db.DeleteConnectionParams{ID: id(connectionID), UserID: id(userID)})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", app.Stored{}, app.ErrNotFound
	}
	if err != nil {
		return "", app.Stored{}, fmt.Errorf("delete connection: %w", err)
	}
	return row.ProviderID, stored(db.LockTokensRow{
		ID: row.ID, Status: row.Status, AccountID: row.AccountID, KeyID: row.KeyID, AccessToken: row.AccessToken,
		RefreshToken: row.RefreshToken, ExpiresAt: row.ExpiresAt, Secret: row.Secret,
	}), nil
}

func connection(row db.Connection) app.Connection {
	c := app.Connection{
		ID:              row.ID.Bytes,
		UserID:          row.UserID.Bytes,
		ProviderID:      row.ProviderID,
		Status:          app.Status(row.Status),
		StatusChangedAt: row.StatusChangedAt.Time.UTC(),
		AccountID:       row.AccountID.String,
		AccountLabel:    row.AccountLabel.String,
		Scopes:          row.Scopes,
		CreatedAt:       row.CreatedAt.Time.UTC(),
	}
	if c.Status == app.StatusNeedsReauth {
		c.StatusReason = app.Reason(row.StatusReason.String)
		if c.StatusReason == "" {
			// Lost while a version older than the reasons was still running.
			c.StatusReason = app.ReasonRevoked
		}
	}
	return c
}

func id(u uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: u, Valid: true} }

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func timestamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// optionalTimestamp is null for the zero time.
func optionalTimestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

func stored(row db.LockTokensRow) app.Stored {
	s := app.Stored{
		ConnectionID: row.ID.Bytes,
		Status:       app.Status(row.Status),
		AccountID:    row.AccountID.String,
		Tokens:       app.Tokens{KeyID: row.KeyID, Access: row.AccessToken, Refresh: row.RefreshToken, Secret: row.Secret},
	}
	if row.ExpiresAt.Valid {
		s.Tokens.ExpiresAt = row.ExpiresAt.Time.UTC()
	}
	return s
}
