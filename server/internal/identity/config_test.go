package identity_test

import (
	"encoding/base64"
	"strings"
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
	for name, value := range map[string]string{ //nolint:gosec // G101: made-up values, not credentials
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
		"IDENTITY_PASSWORD_RESET_TTL":          "30s",
		"IDENTITY_PASSWORD_RESET_URL":          "http://localhost:8080/reset#here",
		"IDENTITY_WEBAUTHN_RP_ID":              "127.0.0.1",
		"IDENTITY_WEBAUTHN_RP_NAME":            " ",
		"IDENTITY_WEBAUTHN_ORIGINS":            "http://localhost:8080,https://evil.example",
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

func TestTOTPKey(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	example := base64.StdEncoding.EncodeToString([]byte("area-dev-only-totp-key-32-bytes!"))
	for name, test := range map[string]struct {
		key, environment string
		accepted         bool
	}{
		"a key":                      {key, "production", true},
		"the example in development": {example, "development", true},
		"the example in production":  {example, "production", false},
		"missing":                    {"", "development", false},
		"not base64":                 {"not a key!", "development", false},
		"too short":                  {base64.StdEncoding.EncodeToString([]byte("short")), "development", false},
		"too long":                   {base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 33))), "development", false},
	} {
		t.Run(name, func(t *testing.T) {
			envelope, err := identity.Config{TOTPKey: test.key, Environment: test.environment}.TOTPEnvelope()
			if (err == nil) != test.accepted || (envelope != nil) != test.accepted {
				t.Fatalf("TOTPEnvelope() = %v, %v, want accepted %v", envelope, err, test.accepted)
			}
			if err != nil && test.key != "" && strings.Contains(err.Error(), test.key) {
				t.Fatalf("the error quotes the key: %v", err)
			}
		})
	}
}
