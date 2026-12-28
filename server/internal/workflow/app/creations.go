package app

import (
	"context"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

// CreateOnce saves the workflow that draftOf makes, through the rules of Create. With
// a key that already created one from the same request, draftOf is not called: the
// answer is that workflow as it is now, or workflow.not_found when it was deleted.
// What draftOf reads may change before a repetition, so request must not depend on it.
func (s *Service) CreateOnce(ctx context.Context, userID uuid.UUID, key string, request []byte, draftOf func() (Draft, error)) (Workflow, error) {
	return s.createOnce(ctx, userID, key, request, draftOf, func(_ Creation, current *Workflow) (Workflow, error) {
		if current == nil {
			return Workflow{}, storeError(ErrNotFound)
		}
		return *current, nil
	})
}

// CheckDraft applies the rules of a save to a draft that carries its catalogue. A
// required parameter without a value is in empty when isOpen accepts it, and in
// broken like the other violations otherwise.
func CheckDraft(draft Draft, isOpen func(nodeID, param string) bool) (broken, empty []*workflowv1.Violation, err error) {
	broken = Change{Name: &draft.Name, Description: &draft.Description}.violations()
	found, empty, err := validation.Check(draft.Graph, draft.Catalogue, isOpen)
	return append(broken, found...), empty, err
}

// Refusal is the error of a draft with these violations, nil when there is none.
func Refusal(violations []*workflowv1.Violation) error {
	if len(violations) == 0 {
		return nil
	}
	return &InvalidGraphError{Violations: violations[:min(len(violations), validation.MaxViolations)]}
}

func (s *Service) checkDraft(ctx context.Context, draft Draft) error {
	if draft.Catalogue == nil {
		return s.check(ctx, Change{Name: &draft.Name, Description: &draft.Description}, draft.Graph)
	}
	broken, _, err := CheckDraft(draft, nil)
	if err != nil {
		return err
	}
	return Refusal(broken)
}
