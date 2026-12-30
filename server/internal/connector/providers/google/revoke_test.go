package google_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
)

func TestRevoke(t *testing.T) {
	f := &fake{status: http.StatusOK}
	client := f.client(t)
	for _, access := range []catalog.Revocation{
		{Client: client, AccessToken: "access", RefreshToken: "refresh"},
		{Client: client, AccessToken: "access"},
	} {
		if err := google.Revoke(t.Context(), access); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []string{"token=refresh", "token=access"} {
		if got := f.received()[i]; got.method != http.MethodPost || got.path != "/revoke" || got.query != "" || got.body != want {
			t.Errorf("request %d = %+v", i, got)
		}
	}

	f.status = http.StatusBadRequest
	var status catalog.StatusError
	if err := google.Revoke(t.Context(), catalog.Revocation{Client: client}); !errors.As(err, &status) || status != http.StatusBadRequest {
		t.Errorf("refused: %v", err)
	}
}
