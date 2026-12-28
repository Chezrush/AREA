package postgres

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/authkit/audit"
	"github.com/Chezrush/AREA/authkit/storage/postgres/db"
)

var _ audit.Store = (*Store)(nil)

// AppendAuditTx writes e in tx, so that it exists only if the change it reports commits, and
// returns its identifier. The caller gives the time and rolls tx back on error.
func AppendAuditTx(ctx context.Context, tx pgx.Tx, e audit.Entry) (uuid.UUID, error) {
	e.ID = uuid.NewV7()
	if err := e.Validate(); err != nil {
		return uuid.Nil(), err
	}
	if err := appendAudit(ctx, db.New(tx), e); err != nil {
		return uuid.Nil(), err
	}
	return e.ID, nil
}

// AppendAudit writes an entry. audit.Log calls it, after checking the entry.
func (s *Store) AppendAudit(ctx context.Context, e audit.Entry) error {
	return appendAudit(ctx, s.queries, e)
}

func appendAudit(ctx context.Context, q *db.Queries, e audit.Entry) error {
	err := q.CreateAuditEvent(ctx, db.CreateAuditEventParams{
		ID:                id(e.ID),
		OccurredAt:        timestamp(e.OccurredAt.Truncate(time.Microsecond)),
		ActorID:           optionalID(e.Actor),
		SubjectID:         optionalID(e.Subject),
		AssistedSessionID: optionalID(e.AssistedSession),
		Operation:         e.Operation,
		Target:            optionalText(e.Target),
		Outcome:           string(e.Outcome),
		RequestID:         optionalText(e.RequestID),
		ApproverID:        optionalID(e.Approver),
		Reason:            optionalText(e.Reason),
	})
	if err != nil {
		return fmt.Errorf("write audit event: %w", err)
	}
	return nil
}

// AuditEntries returns the entries of q, the most recent first.
func (s *Store) AuditEntries(ctx context.Context, q audit.Query) ([]audit.Entry, error) {
	rows, err := s.queries.ListAuditEvents(ctx, db.ListAuditEventsParams{
		Since:             timestamp(q.Since),
		BeforeTime:        timestamp(q.BeforeTime),
		BeforeID:          id(q.BeforeID),
		ActorID:           optionalID(q.Actor),
		SubjectID:         optionalID(q.Subject),
		AssistedSessionID: optionalID(q.AssistedSession),
		Operation:         optionalText(q.Operation),
		Target:            optionalText(q.Target),
		RowLimit:          int32(q.Limit), //nolint:gosec // audit.Log bounds it
	})
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	entries := make([]audit.Entry, len(rows))
	for i, row := range rows {
		// A null column reads as the zero value, which is what an entry holds then.
		entries[i] = audit.Entry{
			ID:              row.ID.Bytes,
			OccurredAt:      row.OccurredAt.Time.UTC(),
			Actor:           row.ActorID.Bytes,
			NoActor:         !row.ActorID.Valid,
			Subject:         row.SubjectID.Bytes,
			AssistedSession: row.AssistedSessionID.Bytes,
			Operation:       row.Operation,
			Target:          row.Target.String,
			Outcome:         audit.Outcome(row.Outcome),
			RequestID:       row.RequestID.String,
			Approver:        row.ApproverID.Bytes,
			Reason:          row.Reason.String,
		}
	}
	return entries, nil
}

func optionalID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: u != uuid.Nil()}
}

func optionalText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
