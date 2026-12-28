package github

import (
	"context"
	"strconv"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// NewPullRequest returns the pull requests opened since the cursor, drafts
// included. Without a readable cursor it only notes where the repository stands.
func NewPullRequest(ctx context.Context, call catalog.Call, raw []byte) (catalog.Batch, error) {
	name, path, err := repository(call.Params)
	if err != nil {
		return catalog.Batch{}, err
	}
	fresh, batch, err := opened(ctx, call, path+"/pulls", raw)
	if err != nil {
		return catalog.Batch{}, err
	}
	for _, pull := range fresh {
		outputs := pull.outputs(name)
		outputs["pull_request_number"] = strconv.FormatInt(pull.Number, 10)
		outputs["base"], outputs["head"] = pull.Base.Ref, pull.Head.Ref
		batch.Events = append(batch.Events, pull.event(outputs))
	}
	return batch, nil
}
