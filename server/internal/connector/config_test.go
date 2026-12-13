package connector_test

import (
	"encoding/base64"
	"strings"
	"testing"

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
