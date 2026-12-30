package e2e

import (
	"net/http"
	"strings"
	"testing"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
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
