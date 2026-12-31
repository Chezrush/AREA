// Package mail writes and sends the emails of identity over SMTP.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"text/template"
	"time"

	"github.com/Chezrush/AREA/authkit/events"

	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

//go:embed templates
var files embed.FS

// Each template file holds one language of one message: the subject on its first line, then the body.
var templates = template.Must(template.ParseFS(files, "templates/*.txt"))

const (
	base64LineBytes = 76
)

// Config is what the sender needs. Username empty: no authentication.
type Config struct {
	Addr            string // host:port
	Username        string
	Password        string
	From            string
	ConfirmationURL string
	ConfirmationTTL time.Duration
	ResetURL        string
	ResetTTL        time.Duration
	// Clock dates the messages.
	Clock interface{ Now() time.Time }
}

// Sender sends the emails. It is safe for concurrent use.
type Sender struct {
	cfg  Config
	from *netmail.Address
	host string
}

// New returns a sender.
func New(cfg Config) (*Sender, error) {
	if cfg.Clock == nil {
		return nil, errors.New("mail: no clock")
	}
	from, err := netmail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("mail: sender address: %w", err)
	}
	host, _, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("mail: SMTP address: %w", err)
	}
	return &Sender{cfg: cfg, from: from, host: host}, nil
}

// SendConfirmation sends the confirmation link in the language of locale, a
// BCP 47 tag. An unknown language gives English. The context bounds the whole
// exchange. The error never names the recipient: it can be logged.
func (s *Sender) SendConfirmation(ctx context.Context, to, locale, token string) error {
	// In the fragment, the token never reaches an HTTP server or its access log.
	subject, body, err := render("confirm", locale, struct {
		Link  string
		Hours int
	}{s.cfg.ConfirmationURL + "#token=" + token, int(s.cfg.ConfirmationTTL.Hours())})
	if err != nil {
		return err
	}
	return s.send(ctx, to, s.message(to, subject, body, ""))
}

// SendEnrolmentCode sends the code of a first enrollment in the language of locale. The error
// never names the recipient.
func (s *Sender) SendEnrolmentCode(ctx context.Context, to, locale, code string) error {
	subject, body, err := render("enrolment_code", locale, struct{ Code string }{code})
	if err != nil {
		return err
	}
	return s.send(ctx, to, s.message(to, subject, body, ""))
}

// SendPasswordReset sends the link that replaces a forgotten password, as SendConfirmation sends
// its own.
func (s *Sender) SendPasswordReset(ctx context.Context, to, locale, token string) error {
	subject, body, err := render("password_reset", locale, struct {
		Link    string
		Minutes int
	}{s.cfg.ResetURL + "#token=" + token, int(s.cfg.ResetTTL.Minutes())})
	if err != nil {
		return err
	}
	return s.send(ctx, to, s.message(to, subject, body, ""))
}

// SendEvent sends the e-mail that tells a user about an event of their account, in the language of
// locale. Sending the same event again gives the same Message-ID.
func (s *Sender) SendEvent(ctx context.Context, to, locale string, e events.Event) error {
	subject, body, err := render(string(e.Kind), locale, struct {
		Added, Removed string
		FactorRemains  bool
	}{strings.Join(e.RolesAdded, ", "), strings.Join(e.RolesRemoved, ", "), e.FactorRemains})
	if err != nil {
		return err
	}
	_, domain, _ := strings.Cut(s.from.Address, "@")
	return s.send(ctx, to, s.message(to, subject, body, fmt.Sprintf("<event-%s@%s>", e.ID, domain)))
}

// render fills the template of a message in the language of locale.
func render(name, locale string, data any) (subject, body string, err error) {
	language, _, _ := strings.Cut(strings.ToLower(locale), "-")
	t := templates.Lookup(name + "." + language + ".txt")
	if t == nil {
		t = templates.Lookup(name + "." + lang.Default + ".txt")
	}
	var out bytes.Buffer
	if t == nil {
		return "", "", fmt.Errorf("mail: no template %q", name)
	}
	if err := t.Execute(&out, data); err != nil {
		return "", "", fmt.Errorf("mail: render: %w", err)
	}
	subject, body, _ = strings.Cut(out.String(), "\n")
	return subject, body, nil
}

// message writes a mail; an empty id leaves the Message-ID to the SMTP server.
func (s *Sender) message(to, subject, body, id string) []byte {
	var m bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&m, "%s: %s\r\n", name, value) }
	header("From", s.from.String())
	header("To", (&netmail.Address{Address: to}).String())
	header("Subject", mime.QEncoding.Encode("utf-8", subject))
	header("Date", s.cfg.Clock.Now().UTC().Format(time.RFC1123Z))
	if id != "" {
		header("Message-ID", id)
	}
	header("MIME-Version", "1.0")
	header("Content-Type", `text/plain; charset="utf-8"`)
	header("Content-Transfer-Encoding", "base64")
	m.WriteString("\r\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(strings.ReplaceAll(body, "\n", "\r\n")))
	for len(encoded) > base64LineBytes {
		m.WriteString(encoded[:base64LineBytes] + "\r\n")
		encoded = encoded[base64LineBytes:]
	}
	m.WriteString(encoded + "\r\n")
	return m.Bytes()
}

func (s *Sender) send(ctx context.Context, to string, message []byte) (err error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("mail: connect: %w", err)
	}
	// net/smtp takes no context: closing the connection ends a stuck exchange.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		_ = conn.Close()
		return step("greeting", err)
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return step("STARTTLS", err)
		}
	}
	if s.cfg.Username != "" {
		// PlainAuth refuses to send the password over an unencrypted connection.
		if err := client.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.host)); err != nil {
			return step("authentication", err)
		}
	}
	if err := client.Mail(s.from.Address); err != nil {
		return step("MAIL", err)
	}
	if err := client.Rcpt(to); err != nil {
		return step("RCPT", err)
	}
	data, err := client.Data()
	if err != nil {
		return step("DATA", err)
	}
	if _, err := data.Write(message); err != nil {
		return step("message", err)
	}
	if err := data.Close(); err != nil {
		return step("message", err)
	}
	// The server has accepted the message: a failed goodbye changes nothing.
	_ = client.Quit()
	return nil
}

// step names the failed step of an exchange. A server reply is reduced to its
// code, because its text can quote the recipient.
func step(name string, err error) error {
	if reply, ok := errors.AsType[*textproto.Error](err); ok {
		return fmt.Errorf("mail: %s: SMTP reply %d", name, reply.Code)
	}
	return fmt.Errorf("mail: %s: %w", name, err)
}
