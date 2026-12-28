package httpapi

import (
	"math"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
)

// skippedSteps lists the nodes that a run will not reach. A reason that this
// version does not know leaves its node out.
func skippedSteps(steps []*enginev1.Step) []SkippedStep {
	skipped := make([]SkippedStep, 0, len(steps))
	for _, step := range steps {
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
	return skipped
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
