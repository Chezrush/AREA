// Package jobs declares the engine's job kinds.
package jobs

// StepArgs executes one node of a run. Jobs are unique by (run, node), the
// idempotency key of the step.
type StepArgs struct {
	RunID  string `json:"run_id"`
	NodeID string `json:"node_id"`
}

// Kind names the handler.
func (StepArgs) Kind() string { return "engine.step" }
