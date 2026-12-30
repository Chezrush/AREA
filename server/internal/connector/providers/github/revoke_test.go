package github_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
)

func TestRevoke(t *testing.T) {
	f := &fake{status: http.StatusNoContent}
	access := catalog.Revocation{Client: f.client(t), ClientID: "id", ClientSecret: "client-secret", AccessToken: "access"}
	if err := github.Revoke(t.Context(), access); err != nil {
		t.Fatal(err)
	}
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("id:client-secret"))
	if got := f.received()[0]; got.method != http.MethodDelete || got.path != "/applications/id/token" || got.authorization != basic || got.body != `{"access_token":"access"}` {
		t.Errorf("request = %+v", got)
	}

	f.status = http.StatusUnprocessableEntity
	var status catalog.StatusError
	if err := github.Revoke(t.Context(), access); !errors.As(err, &status) || status != http.StatusUnprocessableEntity {
		t.Errorf("refused: %v", err)
	}
}
