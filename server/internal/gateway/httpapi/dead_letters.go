package httpapi

import (
	"context"
	"fmt"
	"unicode/utf8"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ListDeadLetters implements GET /v1/dead-letters.
func (s *Server) ListDeadLetters(ctx context.Context, request ListDeadLettersRequestObject) (ListDeadLettersResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	ask := &enginev1.ListDeadLettersRequest{Replayed: request.Params.Replayed}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		if !utf8.ValidString(*cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *cursor
	}
	res, err := s.runs.ListDeadLetters(ctx, ask)
	if err != nil {
		return nil, err
	}
	described, err := describe(ctx, s, res.GetDeadLetters())
	if err != nil {
		return nil, err
	}
	page := DeadLetterPage{Items: make([]DeadLetter, len(res.GetDeadLetters())), NextCursor: optionalString(res.GetNextCursor())}
	for i, letter := range res.GetDeadLetters() {
		if page.Items[i], err = deadLetterBody(letter, described[letter.GetWorkflowVersionId()]); err != nil {
			return nil, err
		}
	}
	id := requestid.FromContext(ctx)
	return ListDeadLetters200JSONResponse{Body: page, Headers: ListDeadLetters200ResponseHeaders{XRequestID: &id}}, nil
}

// GetDeadLetter implements GET /v1/dead-letters/{deadLetterId}.
func (s *Server) GetDeadLetter(ctx context.Context, request GetDeadLetterRequestObject) (GetDeadLetterResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.GetDeadLetter(ctx, &enginev1.GetDeadLetterRequest{DeadLetterId: uuid.UUID(request.DeadLetterId).String()})
	if err != nil {
		return nil, err
	}
	letter := res.GetDeadLetter()
	described, err := describe(ctx, s, []*enginev1.DeadLetter{letter})
	if err != nil {
		return nil, err
	}
	body, err := deadLetterBody(letter, described[letter.GetWorkflowVersionId()])
	if err != nil {
		return nil, err
	}
	inputs := letter.GetInputs().AsMap()
	body.Inputs = &inputs
	id := requestid.FromContext(ctx)
	return GetDeadLetter200JSONResponse{Body: body, Headers: GetDeadLetter200ResponseHeaders{XRequestID: &id}}, nil
}

// deadLetterBody is a dead letter without its inputs. version is nil when its
// workflow was deleted.
func deadLetterBody(letter *enginev1.DeadLetter, version *workflowv1.VersionDescription) (DeadLetter, error) {
	ids := make([]uuid.UUID, 3)
	for i, sent := range []string{letter.GetId(), letter.GetRunId(), letter.GetWorkflowId()} {
		id, err := uuid.Parse(sent)
		if err != nil {
			return DeadLetter{}, fmt.Errorf("engine sent the dead letter %q with the id %q: %w", letter.GetId(), sent, err)
		}
		ids[i] = id
	}
	body := DeadLetter{
		Id: [16]byte(ids[0]), RunId: [16]byte(ids[1]), WorkflowId: [16]byte(ids[2]),
		NodeId: letter.GetNodeId(), Attempts: int(letter.GetAttempts()), ErrorCode: letter.GetErrorCode(),
		ErrorDetail: errorDetail(letter.GetFailure()), CreatedAt: letter.GetCreatedAt().AsTime(),
		ReplayedAt: optionalTime(letter.GetReplayedAt()),
	}
	var err error
	if body.ReplayRunId, err = optionalUUID(letter.GetReplayRunId()); err != nil {
		return DeadLetter{}, fmt.Errorf("dead letter %s replayed by %q: %w", letter.GetId(), letter.GetReplayRunId(), err)
	}
	if version == nil {
		return body, nil
	}
	name, number := version.GetWorkflowName(), int(version.GetVersion())
	body.WorkflowName, body.WorkflowVersion = &name, &number
	for _, n := range version.GetNodes() {
		if n.GetId() == letter.GetNodeId() {
			node, err := nodeBody(n)
			if err != nil {
				return DeadLetter{}, fmt.Errorf("dead letter %s: %w", letter.GetId(), err)
			}
			body.Node = &node
		}
	}
	return body, nil
}
