package mail_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"io"
	"io/fs"
	"mime"
	"net"
	netmail "net/mail"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/events"

	"github.com/Chezrush/AREA/server/internal/identity/mail"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

// smtpServer accepts one connection and records the message. It answers RCPT
// with rcptReply, and says nothing at all when silent.
type smtpServer struct {
	rcptReply string
	silent    bool
	message   chan string
}

func start(t *testing.T, s *smtpServer) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	s.message = make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		s.serve(conn)
	}()
	return listener.Addr().String()
}

func (s *smtpServer) serve(conn net.Conn) {
	in := bufio.NewReader(conn)
	reply := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	if s.silent {
		_, _ = io.Copy(io.Discard, in)
		return
	}
	reply("220 test")
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		switch verb, _, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(line)), " "); verb {
		case "RCPT":
			reply(s.rcptReply)
		case "DATA":
			reply("354 go")
			var data strings.Builder
			for {
				line, err := in.ReadString('\n')
				if err != nil || line == ".\r\n" {
					break
				}
				data.WriteString(line)
			}
			s.message <- data.String()
			reply("250 ok")
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 ok")
		}
	}
}

func sender(t *testing.T, addr string) *mail.Sender {
	t.Helper()
	s, err := mail.New(mail.Config{
		Clock: clock.System{},
		Addr:  addr, From: "AREA <no-reply@area.localhost>",
		ConfirmationURL: "http://localhost:8080/confirm-email", ConfirmationTTL: 24 * time.Hour,
		ResetURL: "http://localhost:8080/reset-password", ResetTTL: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConfirmationEmailInBothLanguages(t *testing.T) {
	tests := []struct{ locale, subject, sentence string }{
		{"en", "Confirm your AREA account", "expires after 24 hours"},
		{"fr-FR", "Confirmez votre compte AREA", "expire au bout de 24 heures"},
		{"de", "Confirm your AREA account", "did not create this account"},
		{"", "Confirm your AREA account", "did not create this account"},
	}
	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			server := &smtpServer{rcptReply: "250 ok"}
			s := sender(t, start(t, server))
			if err := s.SendConfirmation(t.Context(), "ada@example.org", tt.locale, "tok-123"); err != nil {
				t.Fatalf("send: %v", err)
			}
			message, err := netmail.ReadMessage(strings.NewReader(<-server.message))
			if err != nil {
				t.Fatal(err)
			}
			subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
			if err != nil || subject != tt.subject {
				t.Fatalf("subject %q, %v, want %q", subject, err, tt.subject)
			}
			if got := message.Header.Get("To"); got != "<ada@example.org>" {
				t.Fatalf("To = %q", got)
			}
			body, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, message.Body))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"http://localhost:8080/confirm-email#token=tok-123", tt.sentence} {
				if !strings.Contains(string(body), want) {
					t.Errorf("body without %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestPasswordResetEmailInBothLanguages(t *testing.T) {
	for _, tt := range []struct{ locale, subject, sentence string }{
		{"en", "Reset your AREA password", "expires after 60 minutes"},
		{"fr-FR", "Réinitialisez votre mot de passe AREA", "expire au bout de 60 minutes"},
	} {
		server := &smtpServer{rcptReply: "250 ok"}
		if err := sender(t, start(t, server)).SendPasswordReset(t.Context(), "ada@example.org", tt.locale, "tok-123"); err != nil {
			t.Fatalf("send: %v", err)
		}
		message, err := netmail.ReadMessage(strings.NewReader(<-server.message))
		if err != nil {
			t.Fatal(err)
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
		if err != nil || subject != tt.subject {
			t.Fatalf("subject %q, %v, want %q", subject, err, tt.subject)
		}
		body, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, message.Body))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"http://localhost:8080/reset-password#token=tok-123", tt.sentence} {
			if !strings.Contains(string(body), want) {
				t.Errorf("body without %q:\n%s", want, body)
			}
		}
	}
}

func TestARefusalNeverNamesTheRecipient(t *testing.T) {
	server := &smtpServer{rcptReply: "550 <ada@example.org>: unknown user"}
	s := sender(t, start(t, server))
	err := s.SendConfirmation(t.Context(), "ada@example.org", "en", "tok")
	if err == nil || !strings.Contains(err.Error(), "550") {
		t.Fatalf("err = %v, want the SMTP code", err)
	}
	if strings.Contains(err.Error(), "ada@") {
		t.Fatalf("the error names the recipient: %v", err)
	}
}

func TestASilentServerIsGivenUp(t *testing.T) {
	s := sender(t, start(t, &smtpServer{silent: true}))
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.SendConfirmation(ctx, "ada@example.org", "en", "tok") }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a silent server accepted the message")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the context did not end the exchange")
	}
}

func TestNewRefusesABadConfiguration(t *testing.T) {
	for name, cfg := range map[string]mail.Config{
		"sender":  {Addr: "mailpit:1025", From: "nobody"},
		"address": {Addr: "mailpit", From: "a@example.org"},
	} {
		if _, err := mail.New(cfg); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestEventEmailsInBothLanguages(t *testing.T) {
	roles := events.Event{Kind: events.RoleChanged, RolesAdded: []string{"support", "ops"}}
	removed := events.Event{Kind: events.RoleChanged, RolesRemoved: []string{"support"}}
	tests := []struct {
		name, locale      string
		event             events.Event
		subject, has, not string
	}{
		{"reset en", "en", events.Event{Kind: events.FactorReset}, "The second factor of your AREA account was reset", "Set up a new one", ""},
		{"reset fr", "fr", events.Event{Kind: events.FactorReset}, "Le second facteur de votre compte AREA a été réinitialisé", "Configurez-en un nouveau", ""},
		{"enabled en", "en", events.Event{Kind: events.FactorEnabled}, "The second step of your AREA account is enabled", "10 recovery codes", ""},
		{"enabled fr", "fr", events.Event{Kind: events.FactorEnabled}, "La seconde étape de votre compte AREA est activée", "10 codes de secours", ""},
		{"disabled en", "en", events.Event{Kind: events.FactorDisabled}, "The second step of your AREA account is disabled", "was removed", ""},
		{"disabled fr", "fr", events.Event{Kind: events.FactorDisabled}, "La seconde étape de votre compte AREA est désactivée", "a été retirée", ""},
		{"disabled, passkey left en", "en", events.Event{Kind: events.FactorDisabled, FactorRemains: true}, "An authenticator application was removed from your AREA account", "recovery codes still work", "no longer work"},
		{"disabled, passkey left fr", "fr", events.Event{Kind: events.FactorDisabled, FactorRemains: true}, "Une application d'authentification a été retirée de votre compte AREA", "fonctionnent toujours", "ne fonctionnent plus"},
		{"passkey added en", "en", events.Event{Kind: events.PasskeyAdded}, "A passkey was added to your AREA account", "security key was added", ""},
		{"passkey added fr", "fr", events.Event{Kind: events.PasskeyAdded}, "Une clé d'accès a été ajoutée à votre compte AREA", "clé de sécurité a été ajoutée", ""},
		{"passkey removed, last factor en", "en", events.Event{Kind: events.PasskeyRemoved}, "A passkey was removed from your AREA account", "no longer work", "still work"},
		{"passkey removed, last factor fr", "fr", events.Event{Kind: events.PasskeyRemoved}, "Une clé d'accès a été retirée de votre compte AREA", "ne fonctionnent plus", "toujours"},
		{"passkey removed, another left en", "en", events.Event{Kind: events.PasskeyRemoved, FactorRemains: true}, "A passkey was removed from your AREA account", "recovery codes still work", "no longer work"},
		{"passkey removed, another left fr", "fr", events.Event{Kind: events.PasskeyRemoved, FactorRemains: true}, "Une clé d'accès a été retirée de votre compte AREA", "fonctionnent toujours", "ne fonctionnent plus"},
		{"password changed en", "en", events.Event{Kind: events.PasswordChanged}, "Your AREA password was changed", "second factors are unchanged", ""},
		{"password changed fr", "fr", events.Event{Kind: events.PasswordChanged}, "Votre mot de passe AREA a été modifié", "seconds facteurs sont inchangés", ""},
		{"roles en", "", roles, "The roles of your AREA account changed", "Roles added: support, ops", "Roles removed"},
		{"roles fr", "fr", removed, "Les rôles de votre compte AREA ont changé", "Rôles retirés : support", "Rôles ajoutés"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &smtpServer{rcptReply: "250 ok"}
			s := sender(t, start(t, server))
			if err := s.SendEvent(t.Context(), "ada@example.org", tt.locale, tt.event); err != nil {
				t.Fatalf("send: %v", err)
			}
			message, err := netmail.ReadMessage(strings.NewReader(<-server.message))
			if err != nil {
				t.Fatal(err)
			}
			subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
			if err != nil || subject != tt.subject {
				t.Fatalf("subject %q, %v, want %q", subject, err, tt.subject)
			}
			body, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, message.Body))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), tt.has) || (tt.not != "" && strings.Contains(string(body), tt.not)) {
				t.Fatalf("body = %q", body)
			}
		})
	}
}

func TestEventEmailWithoutTemplate(t *testing.T) {
	err := sender(t, "127.0.0.1:1").SendEvent(t.Context(), "ada@example.org", "en", events.Event{Kind: "other"})
	if err == nil || !strings.Contains(err.Error(), "no template") {
		t.Fatalf("err = %v", err)
	}
}

// Every supported language has every message: a new one cannot fall back to English unnoticed.
func TestEverySupportedLanguageHasEveryTemplate(t *testing.T) {
	for _, language := range lang.Supported() {
		for _, message := range []string{"confirm", string(events.FactorReset), string(events.RoleChanged), string(events.FactorEnabled), string(events.FactorDisabled), string(events.PasskeyAdded), string(events.PasskeyRemoved), "password_reset", string(events.PasswordChanged)} {
			if _, err := fs.Stat(os.DirFS("templates"), message+"."+language+".txt"); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestAnEventKeepsItsMessageID(t *testing.T) {
	event := events.Event{ID: uuid.NewV7(), Kind: events.FactorReset}
	server := &smtpServer{rcptReply: "250 ok"}
	if err := sender(t, start(t, server)).SendEvent(t.Context(), "ada@example.org", "en", event); err != nil {
		t.Fatal(err)
	}
	message, err := netmail.ReadMessage(strings.NewReader(<-server.message))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := message.Header.Get("Message-ID"), "<event-"+event.ID.String()+"@area.localhost>"; got != want {
		t.Fatalf("Message-ID = %q, want %q", got, want)
	}
}
