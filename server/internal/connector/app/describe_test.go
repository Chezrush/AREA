package app_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestAProviderFailureIsLoggedWithItsCause(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	quoted := func(err error) error {
		return apperr.Wrap(apperr.ProviderUnavailable, &url.Error{Op: "Post", URL: webhookURL, Err: err}, "Unreachable.")
	}
	for name, test := range map[string]struct {
		err  error
		want string
	}{
		"status":    {apperr.Wrap(apperr.ProviderRejected, fmt.Errorf("fake: %w", catalog.StatusError(404)), "Refused."), `"answer":{"status":404}`},
		"dns":       {quoted(&net.DNSError{Name: "hooks.example"}), `"cause":"dns"`},
		"forbidden": {quoted(fmt.Errorf("%w: 10.0.0.1", egress.ErrForbiddenAddress)), `"cause":"forbidden address"`},
		"timeout":   {quoted(context.DeadlineExceeded), `"cause":"timeout"`},
		"bare":      {context.DeadlineExceeded, `"cause":"timeout"`},
		"unknown":   {quoted(errors.New("answered access-1")), `"cause":"other"`},
		"limit":     {catalog.RateLimitedError{RetryAfter: time.Minute}, `"retry_after":60000000000`},
	} {
		t.Run(name, func(t *testing.T) {
			r.logs.Reset()
			r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) { return nil, test.err }
			if _, err := r.runner.Execute(context.Background(), r.reaction(), "run:"+name); err == nil {
				t.Fatal("no error")
			}
			logs := r.logs.String()
			if !strings.Contains(logs, test.want) {
				t.Errorf("logs %s, want %s", logs, test.want)
			}
			for _, secret := range []string{"hooks.example", "access-1", "10.0.0.1"} {
				if strings.Contains(logs, secret) {
					t.Errorf("the logs hold %q: %s", secret, logs)
				}
			}
		})
	}
}
