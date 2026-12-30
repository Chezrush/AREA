package e2e

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"uuid"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

// The user has connected GitHub and Discord: nothing of these connections, nor of
// the account that owns the workflow, may leave in the file.
func TestAnExportedFileHoldsNoCredential(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	res := s.call(t, http.MethodGet, "/v1/workflows/"+s.workflowID+"/export", nil)
	if res.Code != http.StatusOK || res.Header().Get("Content-Disposition") != "attachment; filename=under-test.area.json" {
		t.Fatalf("status %d, headers %v: %s", res.Code, res.Header(), res.Body)
	}
	file := res.Body.String()

	user, _ := authtoken.User(s.ctx)
	secrets := []string{user, s.workflowID, "octo/repo", "github-token", "discord-token", "discord-refresh", "webhook-token", "https://", "ada", "@"}
	list, err := s.connector.ListConnections(s.ctx, &connectorv1.ListConnectionsRequest{})
	if err != nil || len(list.GetConnections()) != 2 {
		t.Fatalf("connections = %v, %v", list, err)
	}
	for _, c := range list.GetConnections() {
		secrets = append(secrets, c.GetId(), c.GetAccountLabel())
	}
	for _, secret := range secrets {
		if strings.Contains(file, secret) {
			t.Errorf("the file holds %q:\n%s", secret, file)
		}
	}
	if again := s.call(t, http.MethodGet, "/v1/workflows/"+s.workflowID+"/export", nil); again.Body.String() != file {
		t.Error("exporting twice gives two different files")
	}
}

// Another user takes the file: it asks for their own accounts and repository, and
// names the services that they have not connected yet.
func TestAnotherUserImportsTheFileWithTheirOwnConnections(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	file := s.call(t, http.MethodGet, "/v1/workflows/"+s.workflowID+"/export", nil).Body.String()
	other := uuid.NewV7().String()
	otherCtx := authtoken.WithUser(t.Context(), other)
	post := func(body string) (int, []byte) {
		rec := s.callAs(t, other, http.MethodPost, "/v1/workflows/import", []byte(body))
		return rec.Code, rec.Body.Bytes()
	}
	workflows := func() int {
		var page httpapi.WorkflowPage
		if err := json.Unmarshal(s.callAs(t, other, http.MethodGet, "/v1/workflows", nil).Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		return len(page.Items)
	}

	connect(otherCtx, t, s.connector, "github")
	var preview httpapi.ImportPreview
	status, body := post(`{"dryRun":true,"file":` + file + `}`)
	if err := json.Unmarshal(body, &preview); err != nil || status != http.StatusOK {
		t.Fatalf("dry run: status %d: %s", status, body)
	}
	if len(preview.RequiredServices) != 2 || preview.RequiredServices[0].State != httpapi.RequiredServiceStateConnected ||
		preview.RequiredServices[1] != (httpapi.RequiredService{ServiceId: "discord", State: httpapi.RequiredServiceStateMissing}) {
		t.Errorf("required services = %+v", preview.RequiredServices)
	}
	settings := map[string]map[string]string{}
	for _, setting := range preview.Settings {
		if settings[setting.NodeId] == nil {
			settings[setting.NodeId] = map[string]string{}
		}
		settings[setting.NodeId][setting.Param] = "octo/repo"
	}
	params, err := json.Marshal(settings)
	if err != nil || len(settings) == 0 {
		t.Fatalf("settings = %v, %v", settings, err)
	}
	request := `{"file":` + file + `,"params":` + string(params) + `}`

	var problem apperr.Problem
	status, body = post(request)
	if err := json.Unmarshal(body, &problem); err != nil || status != http.StatusUnprocessableEntity {
		t.Fatalf("without Discord: status %d: %s", status, body)
	}
	if problem.Code != apperr.ImportServiceMissing || len(problem.Errors) != 1 || problem.Errors[0].ServiceID != "discord" {
		t.Errorf("without Discord: %s", body)
	}
	if n := workflows(); n != 0 {
		t.Errorf("a refused import and a dry run left %d workflows", n)
	}

	connect(otherCtx, t, s.connector, "discord")
	var created httpapi.Workflow
	status, body = post(request)
	if err := json.Unmarshal(body, &created); err != nil || status != http.StatusCreated {
		t.Fatalf("import: status %d: %s", status, body)
	}
	if created.Enabled || workflows() != 1 || created.Id.String() == s.workflowID {
		t.Errorf("imported %+v", created)
	}
	if rec := s.call(t, http.MethodGet, "/v1/workflows/"+created.Id.String(), nil); rec.Code != http.StatusNotFound {
		t.Errorf("the author reads the workflow of the importer: status %d", rec.Code)
	}
}
