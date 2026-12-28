package identity_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/identity"
	"github.com/Chezrush/AREA/server/internal/platform/config"
)

func load(t *testing.T, env map[string]string) identity.Config {
	t.Helper()
	for name, value := range env {
		t.Setenv("IDENTITY_"+name, value)
	}
	cfg, err := config.Load[identity.Config]("IDENTITY_")
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestOnlyTheConfiguredProvidersAreOffered(t *testing.T) {
	for name, tc := range map[string]struct {
		env  map[string]string
		want []string
	}{
		"none":   {want: []string{}},
		"empty":  {env: map[string]string{"GOOGLE_CLIENT_ID": "", "GOOGLE_CLIENT_SECRET": ""}, want: []string{}},
		"google": {env: map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s3cr3t"}, want: []string{"google"}},
		"both": {
			env: map[string]string{
				"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s3cr3t",
				"MICROSOFT_CLIENT_ID": "id", "MICROSOFT_CLIENT_SECRET": "s3cr3t",
			},
			want: []string{"google", "microsoft"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := load(t, tc.env)
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			library, err := cfg.NewLibrary()
			if err != nil {
				t.Fatal(err)
			}
			if got := library.Federation.IDs(); !slices.Equal(got, tc.want) {
				t.Fatalf("IDs() = %v, want %v", got, tc.want)
			}
			if written := fmt.Sprintf("%v %+v %#v", cfg, cfg.SignInConfig, library.Federation); strings.Contains(written, "s3cr3t") {
				t.Fatalf("the secret is written: %s", written)
			}
		})
	}
}

func TestSignInConfigurationIsRefused(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"google ID alone":        {"GOOGLE_CLIENT_ID": "id"},
		"google secret alone":    {"GOOGLE_CLIENT_SECRET": "s3cr3t"},
		"microsoft ID alone":     {"MICROSOFT_CLIENT_ID": "id"},
		"microsoft secret alone": {"MICROSOFT_CLIENT_SECRET": "s3cr3t"},
		"no timeout":             {"PROVIDER_TIMEOUT": "0s"},
		"no response size":       {"PROVIDER_MAX_RESPONSE_BYTES": "0"},
	} {
		t.Run(name, func(t *testing.T) {
			err := load(t, env).Validate()
			if err == nil || strings.Contains(err.Error(), "s3cr3t") {
				t.Fatalf("Validate() = %v", err)
			}
		})
	}
	t.Run("unusable tenant", func(t *testing.T) {
		cfg := load(t, map[string]string{"MICROSOFT_CLIENT_ID": "id", "MICROSOFT_CLIENT_SECRET": "s3cr3t", "MICROSOFT_TENANT": "a/b"})
		if _, err := cfg.NewLibrary(); err == nil || strings.Contains(err.Error(), "s3cr3t") {
			t.Fatalf("NewLibrary() = %v", err)
		}
	})
}
