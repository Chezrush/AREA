// Package step runs the engine.step job: it executes one node of a run, stores
// its result and queues the node that follows, or finishes the run.
package step

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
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
	// CodeUnsupportedNode means a kind of node the engine does not know, or a
	// review without its settings.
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

// Retry is the policy for transient failures: how many attempts a step gets
// and how long it waits between two of them.
type Retry struct {
	MaxAttempts int           // at least 1
	Delay       time.Duration // before the second attempt
	Factor      float64       // growth of each next delay, at least 1
	MaxDelay    time.Duration // cap on a computed delay
}

// delay is the wait after attempt n failed. A provider that asks for a longer
// wait (rate limit) gets it.
func (r Retry) delay(n int, asked time.Duration) time.Duration {
	d := min(float64(r.Delay)*math.Pow(r.Factor, float64(n-1)), float64(r.MaxDelay))
	return max(time.Duration(d), asked)
}

// Worker handles engine.step jobs.
type Worker struct {
	db        TxBeginner
	q         queue.Enqueuer
	connector remote.Connector
	workflows remote.Workflows
	retry     Retry
	clock     Clock
	logger    *slog.Logger
}

// New returns the step worker. q only enqueues the next steps and retries.
func New(database TxBeginner, q queue.Enqueuer, c remote.Connector, w remote.Workflows, retry Retry, clk Clock, logger *slog.Logger) *Worker {
	return &Worker{db: database, q: q, connector: c, workflows: w, retry: retry, clock: clk, logger: logger}
}

// result is what one node produced, or why it failed for good.
type result struct {
	inputs   map[string]any
	outputs  map[string]any
	failCode string
	// providerID is that of the reaction, empty for another kind of node.
	providerID string
	// failure is what the provider answered, when it is the cause of failCode.
	failure remote.Failure
	// branch is the edge to follow: Next, or True or False after a condition.
	branch remote.Branch
	// review is set when the node waits for an answer instead of ending.
	review *review
}

// Work executes one attempt of a step. A finished step or run, or an attempt
// already recorded, makes it a no-op, so a job delivered twice changes nothing.
func (w *Worker) Work(ctx context.Context, job *queue.Job[jobs.StepArgs]) error {
	runID, err := uuid.Parse(job.Args.RunID)
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: run id: %w", err))
	}
	nodeID, attempt := job.Args.NodeID, max(job.Args.Attempt, 1)
	q := db.New(w.db)
	run, err := q.GetRunForStep(ctx, pgUUID(runID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && finished(run.Status)) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("step: load run: %w", err)
	}
	if done, err := recorded(ctx, q, runID, nodeID, attempt); err != nil || done {
		return err
	}

	started := w.clock.Now()
	version, err := w.workflows.GetVersion(ctx, uuid.UUID(run.UserID.Bytes), uuid.UUID(run.WorkflowVersionID.Bytes))
	if err != nil {
		return w.failed(ctx, runID, nodeID, attempt, started, result{}, remote.Version{}, err)
	}
	res, err := w.run(ctx, q, runID, run, version, nodeID)
	if rerr, ok := errors.AsType[*remoteError](err); ok {
		return w.failed(ctx, runID, nodeID, attempt, started, res, version, rerr.err)
	}
	if err != nil {
		return err
	}
	if res.review != nil {
		return w.suspend(ctx, runID, nodeID, attempt, started, res, version)
	}
	if res.failCode != "" {
		w.logger.WarnContext(ctx, "step failed", slog.String("run_id", runID.String()),
			slog.String("node_id", nodeID), slog.String("code", res.failCode))
	}
	return w.save(ctx, runID, nodeID, attempt, started, res, version)
}

// recorded tells whether the step is finished, or already has this attempt.
func recorded(ctx context.Context, q *db.Queries, runID uuid.UUID, nodeID string, attempt int) (bool, error) {
	st, err := q.GetStep(ctx, db.GetStepParams{RunID: pgUUID(runID), NodeID: nodeID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("step: load step: %w", err)
	}
	return st.Status != "retrying" || int(st.Attempt) >= attempt, nil
}

// failed handles an error of connector or workflow: on shutdown the job runs
// again later; a transient error with attempts left schedules the next
// attempt; anything else fails the step and the run with its code.
func (w *Worker) failed(ctx context.Context, runID uuid.UUID, nodeID string, attempt int, started time.Time, res result, v remote.Version, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("step: %w", err)
	}
	res = result{inputs: res.inputs, providerID: res.providerID, failCode: codeOf(err), failure: remote.FailureOf(err)}
	transient, asked := remote.Transient(err)
	if !transient || attempt >= w.retry.MaxAttempts {
		w.logger.WarnContext(ctx, "step failed", slog.String("run_id", runID.String()), slog.String("node_id", nodeID),
			slog.Int("attempt", attempt), slog.String("code", res.failCode))
		return w.save(ctx, runID, nodeID, attempt, started, res, v)
	}
	wait := w.retry.delay(attempt, asked)
	w.logger.InfoContext(ctx, "step will be retried", slog.String("run_id", runID.String()), slog.String("node_id", nodeID),
		slog.Int("attempt", attempt), slog.String("code", res.failCode), slog.Duration("in", wait))
	return w.inRunTx(ctx, runID, nodeID, attempt, func(tx pgx.Tx, q *db.Queries, now pgtype.Timestamptz) error {
		if err := w.saveStep(ctx, q, runID, nodeID, attempt, "retrying", started, now, res); err != nil {
			return err
		}
		at := now.Time.Add(wait)
		if err := q.MarkRunRetrying(ctx, db.MarkRunRetryingParams{
			Now: now, NextRetryAt: pgtype.Timestamptz{Time: at, Valid: true}, ID: pgUUID(runID),
		}); err != nil {
			return fmt.Errorf("step: mark run retrying: %w", err)
		}
		next := jobs.StepArgs{RunID: runID.String(), NodeID: nodeID, Attempt: attempt + 1}
		return w.q.EnqueueTx(ctx, tx, next, queue.InsertOpts{Unique: true, ScheduledAt: at})
	})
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
			if terr, ok := errors.AsType[*template.Error](err); ok {
				return result{inputs: map[string]any{}, failCode: terr.Code, providerID: node.ProviderID}, nil
			}
			return result{}, err
		}
		outputs, err := w.connector.Execute(ctx, remote.ExecuteRequest{
			UserID:         uuid.UUID(run.UserID.Bytes),
			ProviderID:     node.ProviderID,
			ReactionID:     node.ComponentID,
			Params:         params,
			IdempotencyKey: uuid.UUID(run.KeyRunID.Bytes).String() + ":" + node.ID,
		})
		if err != nil {
			return result{inputs: params, providerID: node.ProviderID}, &remoteError{err: err}
		}
		return result{inputs: params, outputs: outputs, providerID: node.ProviderID}, nil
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
		if cerr, ok := errors.AsType[*condition.Error](err); ok {
			return result{inputs: inputs, failCode: cerr.Code}, nil
		}
		branch := remote.False
		if holds {
			branch = remote.True
		}
		return result{inputs: inputs, outputs: map[string]any{"result": holds}, branch: branch}, nil
	case remote.Review:
		if node.Review == nil {
			return result{failCode: CodeUnsupportedNode}, nil
		}
		scope, err := w.scope(ctx, q, runID, trigger)
		if err != nil {
			return result{}, err
		}
		value, err := template.Render(node.Review.Value, scope)
		if terr, ok := errors.AsType[*template.Error](err); ok {
			return result{failCode: terr.Code}, nil
		}
		if err != nil {
			return result{}, err
		}
		return result{inputs: map[string]any{"value": value}, review: &review{value: value, settings: *node.Review}}, nil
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

// save stores the step and moves the run on in one transaction: the next
// step is queued only if this one is recorded, and no run fails without its
// dead letter.
func (w *Worker) save(ctx context.Context, runID uuid.UUID, nodeID string, attempt int, started time.Time, res result, v remote.Version) error {
	status := "succeeded"
	if res.failCode != "" {
		status = "failed"
	}
	// Set only when this execution finishes the run, and logged once that is committed.
	var done *db.FinishRunRow
	var finishedAt time.Time
	err := w.inRunTx(ctx, runID, nodeID, attempt, func(tx pgx.Tx, q *db.Queries, now pgtype.Timestamptz) error {
		if err := w.saveStep(ctx, q, runID, nodeID, attempt, status, started, now, res); err != nil {
			return err
		}
		nodes, reason := skipped(v, nodeID, res)
		if err := skip(ctx, q, runID, nodes, reason); err != nil {
			return err
		}
		next, ok := nextNode(v, nodeID, res.branch)
		if ok && res.failCode == "" {
			err := q.StartRun(ctx, db.StartRunParams{Now: now, ID: pgUUID(runID)})
			if err == nil {
				err = w.q.EnqueueTx(ctx, tx, jobs.StepArgs{RunID: runID.String(), NodeID: next}, queue.InsertOpts{Unique: true})
			}
			if err != nil {
				return fmt.Errorf("step: move run on: %w", err)
			}
			return nil
		}
		row, err := q.FinishRun(ctx, db.FinishRunParams{
			Status:    status,
			ErrorCode: pgtype.Text{String: res.failCode, Valid: res.failCode != ""},
			Now:       now,
			ID:        pgUUID(runID),
		})
		// No row: the run had already finished.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("step: finish run: %w", err)
		}
		if res.failCode != "" {
			err := q.KeepDeadLetter(ctx, db.KeepDeadLetterParams{
				ID: pgUUID(uuid.NewV7()), RunID: pgUUID(runID), NodeID: nodeID, CreatedAt: now,
			})
			if err != nil {
				return fmt.Errorf("step: keep dead letter: %w", err)
			}
		}
		done, finishedAt = &row, now.Time
		return nil
	})
	if err == nil && done != nil {
		logFinished(ctx, w.logger, runID, status, finishedAt.Sub(done.CreatedAt.Time), done.TraceID)
	}
	return err
}

// logFinished writes the one line that says how a run ended.
func logFinished(ctx context.Context, logger *slog.Logger, runID uuid.UUID, status string, d time.Duration, traceID pgtype.Text) {
	attrs := []slog.Attr{
		slog.String("run_id", runID.String()),
		slog.String("status", status),
		slog.Duration("duration", max(d, 0)),
	}
	if traceID.Valid {
		attrs = append(attrs, slog.String("trace_id", traceID.String))
	}
	logger.LogAttrs(ctx, slog.LevelInfo, "run finished", attrs...)
}

func (w *Worker) saveStep(ctx context.Context, q *db.Queries, runID uuid.UUID, nodeID string, attempt int, status string, started time.Time, now pgtype.Timestamptz, res result) error {
	inputs, err := json.Marshal(nonNil(res.inputs))
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: inputs: %w", err))
	}
	outputs, err := json.Marshal(nonNil(res.outputs))
	if err != nil {
		return queue.Cancel(fmt.Errorf("step: outputs: %w", err))
	}
	finishedAt := now
	if status == "running" {
		finishedAt = pgtype.Timestamptz{}
	}
	err = q.SaveStep(ctx, db.SaveStepParams{
		ID:         pgUUID(uuid.NewV7()),
		RunID:      pgUUID(runID),
		NodeID:     nodeID,
		Status:     status,
		Attempt:    int32(attempt), //nolint:gosec // bounded by Retry.MaxAttempts
		Inputs:     inputs,
		Outputs:    outputs,
		ErrorCode:  pgtype.Text{String: res.failCode, Valid: res.failCode != ""},
		ProviderID: pgtype.Text{String: res.providerID, Valid: res.providerID != ""},
		StartedAt:  pgtype.Timestamptz{Time: started, Valid: true},
		FinishedAt: finishedAt,

		ProviderStatus:    optionalInt(res.failure.Status),
		ProviderReason:    pgtype.Text{String: res.failure.Reason, Valid: res.failure.Reason != ""},
		RetryAfterSeconds: optionalInt(int(math.Ceil(res.failure.RetryAfter.Seconds()))),
	})
	if err != nil {
		return fmt.Errorf("step: save step: %w", err)
	}
	if attempt == 1 && status != "retrying" {
		return nil // the only attempt: the step says it all
	}
	err = q.SaveStepAttempt(ctx, db.SaveStepAttemptParams{
		ID:        pgUUID(uuid.NewV7()),
		RunID:     pgUUID(runID),
		NodeID:    nodeID,
		Attempt:   int32(attempt), //nolint:gosec // bounded by Retry.MaxAttempts
		ErrorCode: pgtype.Text{String: res.failCode, Valid: res.failCode != ""},
		StartedAt: pgtype.Timestamptz{Time: started, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("step: save attempt: %w", err)
	}
	return nil
}

// optionalInt is null for zero, and for a value that no column could hold.
func optionalInt(n int) pgtype.Int4 {
	if n <= 0 || n > math.MaxInt32 {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(n), Valid: true}
}

// inRunTx runs fn in one transaction holding the run, unless the run finished or
// the attempt was recorded meanwhile, by another execution of the same step. The
// outcome of this one is then dropped: the run already goes on from the other.
func (w *Worker) inRunTx(ctx context.Context, runID uuid.UUID, nodeID string, attempt int, fn func(pgx.Tx, *db.Queries, pgtype.Timestamptz) error) error {
	return w.inTx(ctx, func(tx pgx.Tx, q *db.Queries, now pgtype.Timestamptz) error {
		status, err := q.LockRun(ctx, pgUUID(runID))
		if err != nil {
			return fmt.Errorf("step: lock run: %w", err)
		}
		if finished(status) {
			return nil
		}
		if done, err := recorded(ctx, q, runID, nodeID, attempt); err != nil || done {
			return err
		}
		return fn(tx, q, now)
	})
}

// inTx runs fn in one transaction and commits it.
func (w *Worker) inTx(ctx context.Context, fn func(pgx.Tx, *db.Queries, pgtype.Timestamptz) error) (err error) {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("step: begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreClosed(tx.Rollback(ctx)))
		}
	}()
	if err = fn(tx, db.New(tx), pgtype.Timestamptz{Time: w.clock.Now(), Valid: true}); err != nil { //nolint:gocritic // the deferred rollback reads err
		return err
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
