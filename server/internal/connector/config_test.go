package connector_test

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector"
)

func encoded(key string) string { return base64.StdEncoding.EncodeToString([]byte(key)) }

func TestEnvelopeNeedsAKeyOf32Bytes(t *testing.T) {
	for name, key := range map[string]string{
		"empty":      "",
		"not base64": "not base64 !",
		"too short":  encoded("short"),
		"too long":   encoded(strings.Repeat("k", 33)),
	} {
		_, err := connector.Config{TokenKey: key, Environment: "development"}.Envelope()
		if err == nil {
			t.Fatalf("%s: the key was accepted", name)
		}
		if key != "" && strings.Contains(err.Error(), key) {
			t.Fatalf("%s: the error quotes the key: %v", name, err)
		}
	}
	if _, err := (connector.Config{TokenKey: encoded(strings.Repeat("k", 32)), Environment: "production"}).Envelope(); err != nil {
		t.Fatalf("a private key: %v", err)
	}
}

// The key of .env.example is public: it must work in development and nowhere else.
func TestExampleKeyIsOnlyForDevelopment(t *testing.T) {
	// As written in .env.example at the repository root.
	const key = "YXJlYS1kZXYtb25seS10b2tlbi1rZXktMzItYnl0ZXM="
	if _, err := (connector.Config{TokenKey: key, Environment: "development"}).Envelope(); err != nil {
		t.Fatalf("development: %v", err)
	}
	for _, environment := range []string{"staging", "production"} {
		if _, err := (connector.Config{TokenKey: key, Environment: environment}).Envelope(); err == nil {
			t.Fatalf("%s: the public key was accepted", environment)
		}
	}
}

func TestTheLimitsOfPollsAndReactions(t *testing.T) {
	valid := connector.Config{
		OAuthRedirectURL: "http://localhost:8080/api/v1/oauth/callback", OAuthStateTTL: time.Minute,
		MobileReturnURLs: []string{"area://services", "https://app.example/services"},
		ProviderTimeout:  8 * time.Second, ProviderMaxResponseBytes: 1, PollBatchEvents: 100, PollBatchBytes: 1 << 20,
		ExecutionLease: time.Minute, ExecutionRetention: time.Hour,
		RevokeTimeout: time.Second, OptionsTimeout: time.Second, OptionsCacheTTL: time.Minute, OptionsCacheSize: 1,
	}
	// compose.yaml and .env.example count these 10 s in the stop of the service.
	if got := valid.CloseTimeout(); got != 10*time.Second {
		t.Errorf("CloseTimeout() = %v", got)
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate(): %v", err)
	}
	for variable, change := range map[string]func(*connector.Config){
		"CONNECTOR_POLL_BATCH_EVENTS":   func(c *connector.Config) { c.PollBatchEvents = 1001 },
		"CONNECTOR_REVOKE_TIMEOUT":      func(c *connector.Config) { c.RevokeTimeout = 0 },
		"CONNECTOR_OPTIONS_TIMEOUT":     func(c *connector.Config) { c.OptionsTimeout = 0 },
		"CONNECTOR_OPTIONS_CACHE_TTL":   func(c *connector.Config) { c.OptionsCacheTTL = 0 },
		"CONNECTOR_OPTIONS_CACHE_SIZE":  func(c *connector.Config) { c.OptionsCacheSize = 0 },
		"CONNECTOR_POLL_BATCH_BYTES":    func(c *connector.Config) { c.PollBatchBytes = 4 << 20 },
		"CONNECTOR_EXECUTION_LEASE":     func(c *connector.Config) { c.ExecutionLease = 31 * time.Second },
		"CONNECTOR_EXECUTION_RETENTION": func(c *connector.Config) { c.ExecutionRetention = time.Minute },
	} {
		config := valid
		change(&config)
		if err := config.Validate(); err == nil || !strings.HasPrefix(err.Error(), variable) {
			t.Errorf("Validate() = %v, want an error about %s", err, variable)
		}
	}
}

func TestTheLinksOfTheAppAreExact(t *testing.T) {
	for name, links := range map[string][]string{
		"none":            nil,
		"empty":           {""},
		"one of two":      {"area://services", "area:services"},
		"script":          {"javascript:alert(1)"},
		"http":            {"http://app.example/services"},
		"query":           {"area://services?next=a"},
		"fragment":        {"area://services#a"},
		"user in the URL": {"https://area@evil.example/services"},
	} {
		err := connector.Config{MobileReturnURLs: links}.Validate()
		if err == nil || !strings.Contains(err.Error(), "CONNECTOR_MOBILE_RETURN_URLS") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
