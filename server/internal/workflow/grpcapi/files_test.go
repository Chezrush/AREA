package grpcapi_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	"github.com/Chezrush/AREA/server/internal/workflow/services"
)

func (e *env) portable() *portable.Service {
	return portable.New(e.service, services.New(e.catalog, time.Second))
}

func (e *env) files() *grpcapi.FileServer { return grpcapi.NewFileServer(e.portable(), e.server) }

func TestExportIsForTheOwnerOnly(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	created := e.create(t, user, "Release notes", "")
	request := &workflowv1.ExportRequest{WorkflowId: created.GetId()}

	res, err := e.files().Export(as(user), request)
	if err != nil {
		t.Fatal(err)
	}
	if res.GetFileName() != "release-notes.area.json" || !strings.Contains(string(res.GetContent()), `"name": "Release notes"`) {
		t.Errorf("exported %q:\n%s", res.GetFileName(), res.GetContent())
	}

	_, err = e.files().Export(as(uuid.NewV7()), request)
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	_, err = e.files().Export(context.Background(), request)
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	_, err = e.files().Export(as(user), &workflowv1.ExportRequest{WorkflowId: "a"})
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	e.catalog.err = context.DeadlineExceeded
	_, err = e.files().Export(as(user), request)
	wantStatus(t, err, codes.Unavailable, "server.unavailable")
}
