package httpapi

import (
	"math"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// skippedSteps lists the nodes that a run will not reach. A reason that this
// version does not know leaves its node out.
func skippedSteps(run *enginev1.Run, nodes []*workflowv1.NodeDescription) []SkippedStep {
	skipped := make([]SkippedStep, 0, len(nodes))
	for _, step := range run.GetSteps() {
		var reason SkippedStepReason
		switch step.GetSkippedReason() {
		case enginev1.SkippedReason_SKIPPED_REASON_PREVIOUS_FAILED:
			reason = SkippedStepReasonPreviousFailed
		case enginev1.SkippedReason_SKIPPED_REASON_BRANCH_NOT_TAKEN:
			reason = SkippedStepReasonBranchNotTaken
		default:
			continue
		}
		skipped = append(skipped, SkippedStep{NodeId: step.GetNodeId(), Reason: reason})
	}
	// Engine ends a rejected or expired run without reading its graph.
	ended := map[enginev1.RunStatus]SkippedStepReason{
		enginev1.RunStatus_RUN_STATUS_FAILED:   SkippedStepReasonPreviousFailed,
		enginev1.RunStatus_RUN_STATUS_REJECTED: SkippedStepReasonNotApproved,
		enginev1.RunStatus_RUN_STATUS_EXPIRED:  SkippedStepReasonNotApproved,
	}
	if reason, stopped := ended[run.GetStatus()]; stopped {
		skipped = append(skipped, unrecordedSteps(run.GetSteps(), nodes, reason)...)
	}
	return skipped
}

// unrecordedSteps lists the nodes of a run without any step, skipped as the run ended:
// engine did not read the graph to record them, or was too old to do it.
func unrecordedSteps(steps []*enginev1.Step, nodes []*workflowv1.NodeDescription, ended SkippedStepReason) []SkippedStep {
	done := make(map[string]*enginev1.Step, len(steps))
	for _, step := range steps {
		done[step.GetNodeId()] = step
	}
	// The branch that the condition ruled out, unspecified until it has a result.
	var ruledOut workflowv1.Branch
	for _, n := range nodes {
		if n.GetKind() != workflowv1.NodeKind_NODE_KIND_CONDITION || n.GetBranch() != workflowv1.Branch_BRANCH_UNSPECIFIED {
			continue
		}
		if taken := branchTaken(done[n.GetId()].GetOutputs()); taken != nil {
			ruledOut = workflowv1.Branch_BRANCH_TRUE
			if *taken == RunStepBranchTrue {
				ruledOut = workflowv1.Branch_BRANCH_FALSE
			}
		}
	}
	var missing []SkippedStep
	for _, n := range nodes {
		if done[n.GetId()] != nil {
			continue
		}
		reason := ended
		if branch := n.GetBranch(); branch != workflowv1.Branch_BRANCH_UNSPECIFIED && branch == ruledOut {
			reason = SkippedStepReasonBranchNotTaken
		}
		missing = append(missing, SkippedStep{NodeId: n.GetId(), Reason: reason})
	}
	return missing
}

func attemptLog(attempts []*enginev1.StepAttempt) *[]StepAttempt {
	if len(attempts) == 0 {
		return nil
	}
	log := make([]StepAttempt, len(attempts))
	for i, a := range attempts {
		log[i] = StepAttempt{Attempt: int(a.GetAttempt()), At: a.GetStartedAt().AsTime(), ErrorCode: optionalString(a.GetErrorCode())}
	}
	return &log
}

func errorDetail(failure *enginev1.StepFailure) *StepErrorDetail {
	if failure == nil {
		return nil
	}
	detail := &StepErrorDetail{Reason: optionalString(failure.GetReason())}
	if status := int(failure.GetProviderStatus()); status != 0 {
		detail.ProviderStatus = &status
	}
	if wait := failure.GetRetryAfter().AsDuration(); wait > 0 {
		seconds := int(math.Ceil(wait.Seconds()))
		detail.RetryAfterSeconds = &seconds
	}
	return detail
}
