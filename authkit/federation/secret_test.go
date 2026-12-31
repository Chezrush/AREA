package federation_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/authkit/federation"
	"github.com/Chezrush/AREA/authkit/providers/google"
	"github.com/Chezrush/AREA/authkit/providers/microsoft"
)

const value = "s3cr3t-value"

func TestASecretIsNeverWritten(t *testing.T) {
	secret := federation.NewSecret(value)
	type hidden struct{ secret federation.Secret }
	written := map[string]any{
		"secret":             secret,
		"client":             federation.Client{ID: "id", Secret: secret},
		"unexported field":   hidden{secret},
		"google provider":    google.New("id", secret),
		"google value":       *google.New("id", secret),
		"microsoft provider": *microsoft.New("id", secret, microsoft.Common),
	}
	for name, v := range written {
		var logs bytes.Buffer
		slog.New(slog.NewJSONHandler(&logs, nil)).Info("x", slog.Any("v", v))
		slog.New(slog.NewTextHandler(&logs, nil)).Info("x", slog.Any("v", v))
		encoded, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		all := logs.String() + string(encoded)
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			all += fmt.Sprintf(verb, v)
		}
		for _, leak := range []string{value, fmt.Sprintf("%x", value)} {
			if strings.Contains(all, leak) {
				t.Errorf("%s: the secret is written: %s", name, all)
			}
		}
	}
}

func TestSecret(t *testing.T) {
	var secret federation.Secret
	if !secret.IsZero() || secret.Reveal() != "" {
		t.Fatal("the zero Secret holds something")
	}
	if err := secret.UnmarshalText([]byte(value)); err != nil {
		t.Fatal(err)
	}
	if secret.IsZero() || secret.Reveal() != value {
		t.Fatal("the secret is lost")
	}
	if !federation.NewSecret("").IsZero() {
		t.Fatal("an empty value is a secret")
	}
}
