package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbe(t *testing.T) {
	for status, healthy := range map[int]bool{
		http.StatusOK:                  true,
		http.StatusServiceUnavailable:  true, // a dependency is down, the gateway is not
		http.StatusInternalServerError: false,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				t.Errorf("probed %s", r.URL.Path)
			}
			w.WriteHeader(status)
		}))
		err := probe(server.Listener.Addr().String())
		server.Close()
		if (err == nil) != healthy {
			t.Errorf("status %d: error %v", status, err)
		}
	}
}

func TestProbeWithoutGateway(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	addr := server.Listener.Addr().String()
	server.Close()
	if probe(addr) == nil {
		t.Error("a gateway that does not listen is healthy")
	}
}

func TestConfigRefusesAHealthTimeoutThatCannotWork(t *testing.T) {
	for timeout, valid := range map[time.Duration]bool{
		-time.Second: false, 0: false, time.Millisecond: true, time.Minute: true,
	} {
		err := Config{HealthTimeout: timeout}.validate()
		if (err == nil) != valid {
			t.Errorf("validate() with %s = %v, want valid %t", timeout, err, valid)
		}
	}
}

func TestOnlyProductionHidesTheDocs(t *testing.T) {
	for environment, want := range map[string]bool{"production": true, "staging": false, "development": false} {
		if got := (Config{Environment: environment}).hidesDocs(); got != want {
			t.Errorf("%s hides the docs: %t, want %t", environment, got, want)
		}
	}
}

func TestEveryLimitOfTheSecondFactorMustBeSet(t *testing.T) {
	valid := Config{
		LoginAccountLimit: 1, LoginIPLimit: 1, LoginEmailLimit: 1, LoginWindow: time.Minute, LoginEmailWindow: time.Minute,
		RegisterAccountLimit: 1, RegisterIPLimit: 1, RegisterWindow: time.Minute,
		ConfirmTokenLimit: 1, ConfirmIPLimit: 1, ConfirmWindow: time.Minute,
		SecondStepAccountLimit: 1, SecondStepIPLimit: 1, SecondStepEmailLimit: 1, SecondStepWindow: time.Minute, SecondStepEmailWindow: time.Minute,
		TOTPConfirmAccountLimit: 1, TOTPConfirmIPLimit: 1, TOTPConfirmWindow: time.Minute,
		PasswordResetAccountLimit: 1, PasswordResetIPLimit: 1, PasswordResetWindow: time.Minute,
		PasswordResetConfirmIPLimit: 1, PasswordResetConfirmWindow: time.Minute,
		RunUserLimit: 1, RunWindow: time.Minute,
		RedisTimeout: time.Second,
	}
	if err := valid.checkLimits(); err != nil {
		t.Fatal(err)
	}
	for name, unset := range map[string]func(*Config){
		"GATEWAY_PASSWORD_RESET_ACCOUNT_LIMIT":    func(c *Config) { c.PasswordResetAccountLimit = 0 },
		"GATEWAY_PASSWORD_RESET_IP_LIMIT":         func(c *Config) { c.PasswordResetIPLimit = 0 },
		"GATEWAY_PASSWORD_RESET_WINDOW":           func(c *Config) { c.PasswordResetWindow = 0 },
		"GATEWAY_PASSWORD_RESET_CONFIRM_IP_LIMIT": func(c *Config) { c.PasswordResetConfirmIPLimit = 0 },
		"GATEWAY_PASSWORD_RESET_CONFIRM_WINDOW":   func(c *Config) { c.PasswordResetConfirmWindow = 0 },
		"GATEWAY_SECOND_STEP_ACCOUNT_LIMIT":       func(c *Config) { c.SecondStepAccountLimit = 0 },
		"GATEWAY_SECOND_STEP_IP_LIMIT":            func(c *Config) { c.SecondStepIPLimit = 0 },
		"GATEWAY_SECOND_STEP_EMAIL_LIMIT":         func(c *Config) { c.SecondStepEmailLimit = 0 },
		"GATEWAY_SECOND_STEP_WINDOW":              func(c *Config) { c.SecondStepWindow = 0 },
		"GATEWAY_SECOND_STEP_EMAIL_WINDOW":        func(c *Config) { c.SecondStepEmailWindow = 0 },
		"GATEWAY_TOTP_CONFIRM_ACCOUNT_LIMIT":      func(c *Config) { c.TOTPConfirmAccountLimit = 0 },
		"GATEWAY_TOTP_CONFIRM_IP_LIMIT":           func(c *Config) { c.TOTPConfirmIPLimit = 0 },
		"GATEWAY_TOTP_CONFIRM_WINDOW":             func(c *Config) { c.TOTPConfirmWindow = 0 },
	} {
		c := valid
		unset(&c)
		if err := c.checkLimits(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s unset: %v", name, err)
		}
	}
}
