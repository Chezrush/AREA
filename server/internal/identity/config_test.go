package identity_test

import (
	"testing"

	"github.com/Chezrush/AREA/server/internal/identity"
	"github.com/Chezrush/AREA/server/internal/platform/config"
)

func TestDefaultsAreValid(t *testing.T) {
	cfg, err := config.Load[identity.Config]("IDENTITY_")
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("defaults: %v", err)
	}
}

func TestInvalidValuesAreRefused(t *testing.T) {
	for name, value := range map[string]string{
		"IDENTITY_SMTP_FROM":        "nobody",
		"IDENTITY_SMTP_TIMEOUT":     "0s",
		"IDENTITY_HASH_CONCURRENCY": "0",
		"IDENTITY_SESSION_IDLE_TTL": "0s",
		"IDENTITY_SESSION_MAX_TTL":  "1h", // shorter than the default idle lifetime

		"IDENTITY_BACKOFFICE_SESSION_IDLE_TTL": "0s",
		"IDENTITY_BACKOFFICE_SESSION_MAX_TTL":  "1m",
		"IDENTITY_REAUTH_WINDOW":               "0s",
		"IDENTITY_EVENT_MAX_ATTEMPTS":          "0",
		"IDENTITY_EVENT_CONCURRENCY":           "0",
		"IDENTITY_CONFIRMATION_TTL":            "23h",
		"IDENTITY_CONFIRMATION_URL":            "javascript:alert(1)",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, value)
			cfg, err := config.Load[identity.Config]("IDENTITY_")
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Validate() == nil {
				t.Fatalf("%s=%q was accepted", name, value)
			}
		})
	}
}
