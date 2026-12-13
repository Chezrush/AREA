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

// PollArgs asks the connector for the new events of one hook. Jobs are unique
// by hook, so a slow poll is never doubled.
type PollArgs struct {
	HookID string `json:"hook_id"`
}

// Kind names the handler.
func (PollArgs) Kind() string { return "engine.poll" }
