package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/store/db"
)

var _ app.Executions = (*Store)(nil)

// Claim tries to take the key of execution and returns what holds it afterwards:
// execution itself when it got the key. It first removes the expired keys.
func (s *Store) Claim(ctx context.Context, execution app.Execution, now time.Time) (app.Execution, error) {
	// Its error is ignored: a later call removes them, and a database that is
	// down fails just after.
	_ = s.queries.DeleteExpiredExecutions(ctx, timestamp(now))
	err := s.queries.ClaimExecution(ctx, db.ClaimExecutionParams{
		ID:             id(execution.ID),
		IdempotencyKey: execution.Key,
		UserID:         id(execution.UserID),
		RequestHash:    execution.RequestHash,
		LeaseID:        id(execution.LeaseID),
		LeaseUntil:     timestamp(execution.LeaseUntil),
		ExpiresAt:      timestamp(execution.ExpiresAt),
		Now:            timestamp(now),
	})
	if err != nil {
		return app.Execution{}, fmt.Errorf("claim execution: %w", err)
	}
	row, err := s.queries.GetExecution(ctx, execution.Key)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Execution{}, app.ErrNotFound
	}
	if err != nil {
		return app.Execution{}, fmt.Errorf("read execution: %w", err)
	}
	return app.Execution{
		ID:          row.ID.Bytes,
		Key:         row.IdempotencyKey,
		UserID:      row.UserID.Bytes,
		RequestHash: row.RequestHash,
		Outputs:     row.Outputs,
		LeaseID:     row.LeaseID.Bytes,
		LeaseUntil:  row.LeaseUntil.Time.UTC(),
		ExpiresAt:   row.ExpiresAt.Time.UTC(),
	}, nil
}

// Complete stores the outputs of execution under its key.
func (s *Store) Complete(ctx context.Context, execution app.Execution) error {
	err := s.queries.CompleteExecution(ctx, db.CompleteExecutionParams{
		Outputs:        execution.Outputs,
		ExpiresAt:      timestamp(execution.ExpiresAt),
		IdempotencyKey: execution.Key,
		UserID:         id(execution.UserID),
		RequestHash:    execution.RequestHash,
	})
	if err != nil {
		return fmt.Errorf("complete execution: %w", err)
	}
	return nil
}

// Release frees the key that execution holds.
func (s *Store) Release(ctx context.Context, execution app.Execution) error {
	err := s.queries.ReleaseExecution(ctx, db.ReleaseExecutionParams{IdempotencyKey: execution.Key, LeaseID: id(execution.LeaseID)})
	if err != nil {
		return fmt.Errorf("release execution: %w", err)
	}
	return nil
}
