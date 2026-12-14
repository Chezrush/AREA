// Package step runs the engine.step job: it executes one node of a run, stores
// its result and queues the node that follows, or finishes the run.
package step

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/condition"
	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

// Error codes a step can end with, besides those of connector and workflow.
const (
	// CodeNodeNotFound means the run's version has no such node.
	CodeNodeNotFound = "step.node_not_found"
	// CodeUnsupportedNode means a kind of node the engine does not know.
	CodeUnsupportedNode = "step.unsupported_node"
)

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// TxBeginner opens transactions and runs queries (a *pgxpool.Pool).
type TxBeginner interface {
	db.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Worker handles engine.step jobs.
type Worker struct {
	db        TxBeginner
	q         queue.Enqueuer
	connector remote.Connector
	workflows remote.Workflows
	clock     Clock
	logger    *slog.Logger
}

// New returns the step worker. q only enqueues the next steps.
func New(database TxBeginner, q queue.Enqueuer, c remote.Connector, w remote.Workflows, clk Clock, logger *slog.Logger) *Worker {
	return &Worker{db: database, q: q, connector: c, workflows: w, clock: clk, logger: logger}
}

// result is what one node produced, or why it failed for good.
type result struct {
	inputs   map[string]any
	outputs  map[string]any
	failCode string
	// branch is the edge to follow: Next, or True or False after a condition.
	branch remote.Branch
}

// Work executes one step. A finished step or run makes it a no-op, so a job
// delivered twice changes nothing.
func (w *Worker) Work(ctx context.Context, job *queue.Job[jobs.StepArgs]) error {
	runID, err := uuid.Parse(job.Args.RunID)
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: run id: %w", err))
	}
	q := db.New(w.db)
	run, err := q.GetRunForStep(ctx, pgUUID(runID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && finished(run.Status)) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("step: load run: %w", err)
	}
	status, err := q.GetStepStatus(ctx, db.GetStepStatusParams{RunID: pgUUID(runID), NodeID: job.Args.NodeID})
	if err == nil && status != "running" && status != "retrying" {
		return nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("step: load step: %w", err)
	}

	started := w.clock.Now()
	version, err := w.workflows.GetVersion(ctx, uuid.UUID(run.UserID.Bytes), uuid.UUID(run.WorkflowVersionID.Bytes))
	if err != nil {
		if retry := w.retry(ctx, job, err); retry != nil {
			return retry
		}
		return w.save(ctx, runID, job, started, result{failCode: codeOf(err)}, remote.Version{})
	}

	res, err := w.run(ctx, q, runID, run, version, job.Args.NodeID)
	var rerr *remoteError
	if errors.As(err, &rerr) {
		if retry := w.retry(ctx, job, rerr.err); retry != nil {
			return retry
		}
		res = result{inputs: res.inputs, failCode: codeOf(rerr.err)}
	} else if err != nil {
		return err
	}
	if res.failCode != "" {
		w.logger.WarnContext(ctx, "step failed", slog.String("run_id", runID.String()),
			slog.String("node_id", job.Args.NodeID), slog.String("code", res.failCode))
	}
	return w.save(ctx, runID, job, started, res, version)
}

// remoteError is a connector error, to classify; any other error is retried.
type remoteError struct{ err error }

func (e *remoteError) Error() string { return e.err.Error() }

// run executes the node. A failure decided here is in result.failCode.
func (w *Worker) run(ctx context.Context, q *db.Queries, runID uuid.UUID, run db.GetRunForStepRow, v remote.Version, nodeID string) (result, error) {
	node, ok := findNode(v, nodeID)
	if !ok {
		return result{failCode: CodeNodeNotFound}, nil
	}
	var trigger map[string]any
	if err := json.Unmarshal(run.TriggerOutputs, &trigger); err != nil {
		return result{}, fmt.Errorf("step: trigger outputs: %w", err)
	}

	switch node.Kind {
	case remote.Trigger:
		return result{inputs: map[string]any{}, outputs: trigger}, nil
	case remote.Reaction:
		scope, err := w.scope(ctx, q, runID, trigger)
		if err != nil {
			return result{}, err
		}
		params, err := render(node.Params, scope)
		if err != nil {
			var terr *template.Error
			if errors.As(err, &terr) {
				return result{inputs: map[string]any{}, failCode: terr.Code}, nil
			}
			return result{}, err
		}
		outputs, err := w.connector.Execute(ctx, remote.ExecuteRequest{
			UserID:         uuid.UUID(run.UserID.Bytes),
			ProviderID:     node.ProviderID,
			ReactionID:     node.ComponentID,
			Params:         params,
			IdempotencyKey: runID.String() + ":" + node.ID,
		})
		if err != nil {
			return result{inputs: params}, &remoteError{err: err}
		}
		return result{inputs: params, outputs: outputs}, nil
	case remote.Condition:
		if node.Test == nil {
			return result{inputs: map[string]any{}, failCode: condition.CodeInvalid}, nil
		}
		scope, err := w.scope(ctx, q, runID, trigger)
		if err != nil {
			return result{}, err
		}
		holds, in, err := condition.Evaluate(*node.Test, scope)
		inputs := map[string]any{"compare_to": in.CompareTo}
		if in.Present {
			inputs["value"] = in.Value
		}
		var cerr *condition.Error
		if errors.As(err, &cerr) {
			return result{inputs: inputs, failCode: cerr.Code}, nil
		}
		branch := remote.False
		if holds {
			branch = remote.True
		}
		return result{inputs: inputs, outputs: map[string]any{"result": holds}, branch: branch}, nil
	default:
		return result{inputs: map[string]any{}, failCode: CodeUnsupportedNode}, nil
	}
}

// scope gives the trigger's outputs and those of the steps already done.
func (w *Worker) scope(ctx context.Context, q *db.Queries, runID uuid.UUID, trigger map[string]any) (template.Outputs, error) {
	rows, err := q.ListStepOutputs(ctx, pgUUID(runID))
	if err != nil {
		return nil, fmt.Errorf("step: load outputs: %w", err)
	}
	scope := template.Outputs{template.TriggerNode: trigger}
	for _, r := range rows {
		var out map[string]any
		if err := json.Unmarshal(r.Outputs, &out); err != nil {
			return nil, fmt.Errorf("step: outputs of %s: %w", r.NodeID, err)
		}
		scope[r.NodeID] = out
	}
	return scope, nil
}

// retry returns the error that makes River try the job again, or nil when
// the failure is final: a permanent error, or the last attempt.
func (w *Worker) retry(ctx context.Context, job *queue.Job[jobs.StepArgs], err error) error {
	if ctx.Err() != nil {
		// Shutting down: the job runs again later, nothing failed.
		return fmt.Errorf("step: %w", err)
	}
	if transient, _ := remote.Transient(err); transient && job.Attempt < job.MaxAttempts {
		return fmt.Errorf("step: %w", err)
	}
	return nil
}

// save stores the step and moves the run on in one transaction: the next
// step is queued only if this one is recorded.
func (w *Worker) save(ctx context.Context, runID uuid.UUID, job *queue.Job[jobs.StepArgs], started time.Time, res result, v remote.Version) (err error) {
	inputs, err := json.Marshal(nonNil(res.inputs))
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: inputs: %w", err))
	}
	outputs, err := json.Marshal(nonNil(res.outputs))
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: outputs: %w", err))
	}
	now := pgtype.Timestamptz{Time: w.clock.Now(), Valid: true}
	stepStatus := "succeeded"
	if res.failCode != "" {
		stepStatus = "failed"
	}

	tx, err := w.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("step: begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreClosed(tx.Rollback(ctx)))
		}
	}()
	q := db.New(tx)
	err = q.SaveStep(ctx, db.SaveStepParams{
		ID:         pgUUID(uuid.NewV7()),
		RunID:      pgUUID(runID),
		NodeID:     job.Args.NodeID,
		Status:     stepStatus,
		Attempt:    int32(max(job.Attempt, 1)), //nolint:gosec // bounded by MaxAttempts
		Inputs:     inputs,
		Outputs:    outputs,
		ErrorCode:  pgtype.Text{String: res.failCode, Valid: res.failCode != ""},
		StartedAt:  pgtype.Timestamptz{Time: started, Valid: true},
		FinishedAt: now,
	})
	if err != nil {
		return fmt.Errorf("step: save step: %w", err)
	}

	switch next, ok := nextNode(v, job.Args.NodeID, res.branch); {
	case res.failCode != "":
		err = q.FinishRun(ctx, db.FinishRunParams{Status: "failed", ErrorCode: pgtype.Text{String: res.failCode, Valid: true}, Now: now, ID: pgUUID(runID)})
	case ok:
		if err = q.StartRun(ctx, db.StartRunParams{Now: now, ID: pgUUID(runID)}); err == nil {
			err = w.q.EnqueueTx(ctx, tx, jobs.StepArgs{RunID: runID.String(), NodeID: next}, queue.InsertOpts{Unique: true})
		}
	default:
		err = q.FinishRun(ctx, db.FinishRunParams{Status: "succeeded", Now: now, ID: pgUUID(runID)})
	}
	if err != nil {
		return fmt.Errorf("step: move run on: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("step: commit: %w", err)
	}
	return nil
}

func findNode(v remote.Version, id string) (remote.Node, bool) {
	for _, n := range v.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return remote.Node{}, false
}

// nextNode follows the edge leaving id on branch; none ends the run, as an
// empty condition branch does.
func nextNode(v remote.Version, id string, branch remote.Branch) (string, bool) {
	if branch == 0 {
		branch = remote.Next
	}
	for _, e := range v.Edges {
		if e.From == id && e.Branch == branch {
			return e.To, true
		}
	}
	return "", false
}

// render substitutes the references of every text value of params, at any
// depth. Other values are kept as they are.
func render(params map[string]any, scope template.Scope) (map[string]any, error) {
	out := make(map[string]any, len(params))
	for k, v := range params {
		r, err := renderValue(v, scope)
		if err != nil {
			return nil, err
		}
		out[k] = r
	}
	return out, nil
}

func renderValue(v any, scope template.Scope) (any, error) {
	switch v := v.(type) {
	case string:
		return template.Render(v, scope)
	case map[string]any:
		return render(v, scope)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			r, err := renderValue(item, scope)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	default:
		return v, nil
	}
}

// codeOf is the stable code a failed step records.
func codeOf(err error) string {
	return string(apperr.From(err).Code)
}

func finished(status string) bool {
	switch status {
	case "succeeded", "failed", "rejected", "expired":
		return true
	}
	return false
}

func nonNil(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func ignoreClosed(err error) error {
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}
