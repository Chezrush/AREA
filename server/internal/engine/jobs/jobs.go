// Package jobs declares the engine's job kinds.
package jobs

// PollQueue is the queue of polls; steps use the default one, so a slow provider cannot hold their workers.
const PollQueue = "poll"

// StepArgs executes one attempt of one node of a run. Jobs are unique by
// (run, node, attempt).
type StepArgs struct {
	RunID  string `json:"run_id"`
	NodeID string `json:"node_id"`
	// Attempt is the step's attempt, from 1; zero is the first. Each retry is
	// a new job, so it is part of the uniqueness key.
	Attempt int `json:"attempt,omitempty"`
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
