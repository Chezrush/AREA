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
	"google.golang.org/protobuf/encoding/protojson"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/store/db"
)

// Store implements app.Store.
type Store struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

var _ app.Store = (*Store)(nil)

// New returns the store on pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, queries: db.New(pool)}
}

// Create saves a workflow, its first version and its key in one transaction,
// unless the user already has maxPerUser workflows.
func (s *Store) Create(ctx context.Context, w app.Workflow, key *app.Key, maxPerUser int) error {
	graph, err := encode(w.Graph)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if key != nil {
			if err := useKey(ctx, q, w, *key); err != nil {
				return err
			}
		}
		// Without the lock, parallel creations would all count the same workflows.
		if err := q.LockWorkflowCreation(ctx, w.UserID.String()); err != nil {
			return err
		}
		count, err := q.CountWorkflows(ctx, id(w.UserID))
		if err != nil {
			return err
		}
		if count >= int64(maxPerUser) {
			return app.ErrLimitReached
		}
		if _, err := q.CreateWorkflow(ctx, db.CreateWorkflowParams{
			ID: id(w.ID), UserID: id(w.UserID), Name: w.Name, Description: w.Description, Enabled: w.Enabled, Now: timestamp(w.CreatedAt),
		}); err != nil {
			return err
		}
		_, err = q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
			ID: id(w.VersionID), WorkflowID: id(w.ID), Version: w.Version, Graph: graph, Now: timestamp(w.CreatedAt),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("create workflow: %w", err)
	}
	return nil
}

func useKey(ctx context.Context, q *db.Queries, w app.Workflow, key app.Key) error {
	locked, err := q.LockIdempotencyKey(ctx, w.UserID.String()+key.Value)
	if err != nil {
		return err
	}
	if !locked {
		return app.ErrKeyBusy
	}
	rows, err := q.CreateIdempotencyKey(ctx, db.CreateIdempotencyKeyParams{
		ID: id(uuid.NewV7()), UserID: id(w.UserID), Key: key.Value, RequestDigest: key.Digest,
		WorkflowID: id(w.ID), VersionID: id(w.VersionID), Now: timestamp(w.CreatedAt),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return app.ErrKeyUsed
	}
	return nil
}

// Creation returns what a key of the user created.
func (s *Store) Creation(ctx context.Context, userID uuid.UUID, key string) (app.Creation, error) {
	row, err := s.queries.GetIdempotencyKey(ctx, db.GetIdempotencyKeyParams{UserID: id(userID), Key: key})
	if err != nil {
		return app.Creation{}, readError("read idempotency key", err)
	}
	return app.Creation{
		WorkflowID: row.WorkflowID.Bytes, VersionID: row.VersionID.Bytes,
		Digest: row.RequestDigest, CreatedAt: row.CreatedAt.Time.UTC(),
	}, nil
}

// Update saves the next version of a workflow of the user.
func (s *Store) Update(ctx context.Context, userID, workflowID uuid.UUID, change app.Change, graph *workflowv1.Graph, versionID uuid.UUID, now time.Time) (app.Workflow, error) {
	encoded, err := encode(graph)
	if err != nil {
		return app.Workflow{}, err
	}
	var row db.Workflow
	var version db.WorkflowVersion
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		var err error
		row, err = q.UpdateWorkflow(ctx, db.UpdateWorkflowParams(changeParams(userID, workflowID, change, now)))
		if err != nil {
			return err
		}
		version, err = q.CreateWorkflowVersion(ctx, db.CreateWorkflowVersionParams{
			ID: id(versionID), WorkflowID: row.ID, Version: row.Version, Graph: encoded, Now: timestamp(now),
		})
		return err
	})
	if err != nil {
		return app.Workflow{}, readError("update workflow", err)
	}
	return workflow(row, version)
}

// Patch changes a workflow of the user, without a version.
func (s *Store) Patch(ctx context.Context, userID, workflowID uuid.UUID, change app.Change, now time.Time) (app.Workflow, error) {
	var row db.GetWorkflowRow
	// The update locks the row, so the version read after it is the current one.
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.PatchWorkflow(ctx, changeParams(userID, workflowID, change, now)); err != nil {
			return err
		}
		var err error
		row, err = q.GetWorkflow(ctx, db.GetWorkflowParams{ID: id(workflowID), UserID: id(userID)})
		return err
	})
	if err != nil {
		return app.Workflow{}, readError("patch workflow", err)
	}
	return workflow(row.Workflow, row.WorkflowVersion)
}

// changeParams leaves null what change keeps.
func changeParams(userID, workflowID uuid.UUID, change app.Change, now time.Time) db.PatchWorkflowParams {
	params := db.PatchWorkflowParams{ID: id(workflowID), UserID: id(userID), Now: timestamp(now)}
	if change.Name != nil {
		params.Name = pgtype.Text{String: *change.Name, Valid: true}
	}
	if change.Description != nil {
		params.Description = pgtype.Text{String: *change.Description, Valid: true}
	}
	if change.Enabled != nil {
		params.Enabled = pgtype.Bool{Bool: *change.Enabled, Valid: true}
	}
	return params
}

// Delete removes a workflow of the user that is still at revision.
func (s *Store) Delete(ctx context.Context, userID, workflowID uuid.UUID, revision int64) (bool, error) {
	rows, err := s.queries.DeleteWorkflow(ctx, db.DeleteWorkflowParams{ID: id(workflowID), UserID: id(userID), Revision: revision})
	if err != nil {
		return false, fmt.Errorf("delete workflow: %w", err)
	}
	return rows == 1, nil
}

// Get returns a workflow of the user with its current version.
func (s *Store) Get(ctx context.Context, userID, workflowID uuid.UUID) (app.Workflow, error) {
	row, err := s.queries.GetWorkflow(ctx, db.GetWorkflowParams{ID: id(workflowID), UserID: id(userID)})
	if err != nil {
		return app.Workflow{}, readError("read workflow", err)
	}
	return workflow(row.Workflow, row.WorkflowVersion)
}

// Version returns one version of a workflow of the user.
func (s *Store) Version(ctx context.Context, userID, versionID uuid.UUID) (app.Version, error) {
	row, err := s.queries.GetWorkflowVersion(ctx, db.GetWorkflowVersionParams{ID: id(versionID), UserID: id(userID)})
	if err != nil {
		return app.Version{}, readError("read workflow version", err)
	}
	return version(row)
}

// VersionByNumber returns a version of a workflow of the user by its number.
func (s *Store) VersionByNumber(ctx context.Context, userID, workflowID uuid.UUID, number int32) (app.Version, error) {
	row, err := s.queries.GetWorkflowVersionByNumber(ctx, db.GetWorkflowVersionByNumberParams{
		WorkflowID: id(workflowID), UserID: id(userID), Version: number,
	})
	if err != nil {
		return app.Version{}, readError("read workflow version", err)
	}
	return version(row)
}

// ListVersions returns the versions of a workflow of the user, newest first.
func (s *Store) ListVersions(ctx context.Context, userID, workflowID uuid.UUID, before *int32, limit int) ([]app.VersionSummary, error) {
	params := db.ListWorkflowVersionsParams{WorkflowID: id(workflowID), UserID: id(userID), PageSize: int32(limit)} //nolint:gosec // G115: app bounds it
	if before != nil {
		params.Before = pgtype.Int4{Int32: *before, Valid: true}
	}
	rows, err := s.queries.ListWorkflowVersions(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list workflow versions: %w", err)
	}
	list := make([]app.VersionSummary, len(rows))
	for i, row := range rows {
		list[i] = app.VersionSummary{ID: row.ID.Bytes, Number: row.Version, Nodes: row.NodeCount, CreatedAt: row.CreatedAt.Time.UTC()}
	}
	return list, nil
}

// List returns the workflows of the user, newest first.
func (s *Store) List(ctx context.Context, userID uuid.UUID, before *app.Cursor, limit int) ([]app.Workflow, error) {
	params := db.ListWorkflowsParams{UserID: id(userID), PageSize: int32(limit)} //nolint:gosec // G115: app bounds it
	if before != nil {
		params.BeforeCreatedAt, params.BeforeID = timestamp(before.CreatedAt), id(before.ID)
	}
	rows, err := s.queries.ListWorkflows(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	list := make([]app.Workflow, len(rows))
	for i, row := range rows {
		if list[i], err = workflow(row.Workflow, row.WorkflowVersion); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// readError tells a missing row, or someone else's, from a failure.
func readError(doing string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return fmt.Errorf("%s: %w", doing, err)
}

func version(row db.WorkflowVersion) (app.Version, error) {
	graph, err := decode(row.Graph)
	if err != nil {
		return app.Version{}, err
	}
	return app.Version{
		ID: row.ID.Bytes, WorkflowID: row.WorkflowID.Bytes, Number: row.Version,
		Graph: graph, CreatedAt: row.CreatedAt.Time.UTC(),
	}, nil
}

func workflow(row db.Workflow, version db.WorkflowVersion) (app.Workflow, error) {
	graph, err := decode(version.Graph)
	if err != nil {
		return app.Workflow{}, err
	}
	return app.Workflow{
		ID: row.ID.Bytes, UserID: row.UserID.Bytes, Name: row.Name, Description: row.Description, Enabled: row.Enabled,
		Version: row.Version, VersionID: version.ID.Bytes, Revision: row.Revision, Graph: graph,
		CreatedAt: row.CreatedAt.Time.UTC(), UpdatedAt: row.UpdatedAt.Time.UTC(),
	}, nil
}

func encode(graph *workflowv1.Graph) ([]byte, error) {
	encoded, err := protojson.Marshal(graph)
	if err != nil {
		return nil, fmt.Errorf("encode graph: %w", err)
	}
	return encoded, nil
}

// decode fails with server.internal: reading a stored graph again cannot help.
func decode(stored []byte) (*workflowv1.Graph, error) {
	graph := &workflowv1.Graph{}
	if err := protojson.Unmarshal(stored, graph); err != nil {
		return nil, apperr.Wrap(apperr.ServerInternal, err, "A stored graph cannot be read.")
	}
	return graph, nil
}

func id(u uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: u, Valid: true} }

func timestamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
