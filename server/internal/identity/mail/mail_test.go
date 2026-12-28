package mail_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"net"
	netmail "net/mail"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/identity/mail"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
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
