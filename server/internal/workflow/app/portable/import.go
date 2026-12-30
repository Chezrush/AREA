package portable

import (
	"context"
	"encoding/hex"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// Import creates a workflow of the user from a file. The file is only data: it goes
// through the rules of a save, and the workflow acts with the accounts of the user.
func (s *Service) Import(ctx context.Context, userID uuid.UUID, content []byte, order Order) (app.Workflow, error) {
	request, err := order.request("import", hex.EncodeToString(crypto.Digest(content)))
	if err != nil {
		return app.Workflow{}, err
	}
	return s.create(ctx, userID, request, order, func() (source, error) { return fileSource(content) })
}

// PreviewImport tells what Import would need, and creates nothing.
func (s *Service) PreviewImport(ctx context.Context, content []byte, order Order) (Preview, error) {
	from, err := fileSource(content)
	if err != nil {
		return Preview{}, err
	}
	return s.preview(ctx, from, order)
}

func fileSource(content []byte) (source, error) {
	doc, err := decode(content)
	if err != nil {
		return source{}, err
	}
	return source{
		name: doc.Name, description: doc.Description, graph: doc.Graph, settings: doc.Settings,
		path: "/file", missing: apperr.ImportServiceMissing,
	}, nil
}
