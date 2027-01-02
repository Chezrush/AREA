package errortracking_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/getsentry/sentry-go"

	"github.com/Chezrush/AREA/server/internal/platform/errortracking"
)

func TestInitWithoutADSNDoesNothing(t *testing.T) {
	flush, err := errortracking.Init("", "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	flush()
}

func TestInitRefusesAnInvalidDSN(t *testing.T) {
	if _, err := errortracking.Init("not a dsn", "test", "dev"); err == nil {
		t.Fatal("Init() = nil error")
	}
}

func TestReportLeavesSecretsOut(t *testing.T) {
	var mu sync.Mutex
	var received strings.Builder
	tracker := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		received.Write(body)
	}))
	defer tracker.Close()

	flush, err := errortracking.Init(strings.Replace(tracker.URL, "http://", "http://key@", 1)+"/1", "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/callback?code=query-secret", strings.NewReader(`{"comment":"body-secret"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer header-secret")
	req.Header.Set("Cookie", "session=cookie-secret")
	hub := sentry.CurrentHub().Clone()
	hub.Scope().SetRequest(req)
	// The SDK only sees the part of a body that the handler has read.
	if _, err := io.ReadAll(req.Body); err != nil {
		t.Fatal(err)
	}
	hub.CaptureMessage("reported")
	errortracking.Capture(sentry.SetHubOnContext(t.Context(), hub), errors.New("hidden from the client"))
	flush()

	mu.Lock()
	defer mu.Unlock()
	got := received.String()
	if !strings.Contains(got, "reported") || !strings.Contains(got, "hidden from the client") {
		t.Fatalf("event not sent, received %q", got)
	}
	for _, secret := range []string{"query-secret", "body-secret", "header-secret", "cookie-secret"} {
		if strings.Contains(got, secret) {
			t.Errorf("the event carries %s", secret)
		}
	}
}
