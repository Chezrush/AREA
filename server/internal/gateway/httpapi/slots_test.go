package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Chezrush/AREA/server/api"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestLargeBodiesWaitForTheirTurn(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	slots := make(validationSlots, 1)
	held := 0
	reached := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		held = len(slots)
		w.WriteHeader(http.StatusNoContent)
	})
	handler := requestValidator(doc, slots, apperr.WriteProblem)(reached)
	send := func(textLength int) int {
		body := `{"name":"a","graph":{"nodes":[{"id":"trigger","kind":"trigger","params":{"t":"` + strings.Repeat("a", textLength) + `"}}],"edges":[]}}`
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/workflows", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Pattern = "POST /v1/workflows"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := send(1); got != http.StatusNoContent {
		t.Fatalf("a small body: status %d", got)
	}
	if held != 0 {
		t.Fatal("a small body took a slot")
	}
	if got := send(maxBodyBytes); held != 1 || len(slots) != 0 {
		t.Fatalf("a large body: status %d, %d slot held while handled, %d after", got, held, len(slots))
	}
	synctest.Test(t, func(t *testing.T) {
		slots := make(validationSlots, 1)
		if err := slots.acquire(t.Context()); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if err := slots.acquire(t.Context()); apperr.From(err).Code != apperr.ServerUnavailable || time.Since(start) != largeValidationWait {
			t.Fatalf("refused after %s with %v", time.Since(start), err)
		}
		slots.release()
	})
	slots <- struct{}{}
	go func() {
		time.Sleep(20 * time.Millisecond)
		slots.release()
	}()
	if got := send(maxBodyBytes); got != http.StatusNoContent {
		t.Fatalf("a slot freed in time: status %d", got)
	}
}
