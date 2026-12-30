package google_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// sent is an email as its recipients read it.
type sent struct {
	Headers       int
	To            []string
	Subject, Body string
}

// sendMail reads an email strictly: an email server refuses a longer line, and a
// header that is not ASCII.
func (f *fake) sendMail(w http.ResponseWriter, body []byte) {
	refuse := func() {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"code":400,"errors":[{"reason":"invalidArgument"}],"status":"INVALID_ARGUMENT"}}`)
	}
	var given struct {
		Raw string `json:"raw"`
	}
	if json.Unmarshal(body, &given) != nil {
		refuse()
		return
	}
	raw, err := base64.URLEncoding.DecodeString(given.Raw)
	if err != nil {
		refuse()
		return
	}
	for line := range strings.SplitSeq(string(raw), "\r\n") {
		if len(line) > 998 || strings.ContainsFunc(line, func(r rune) bool { return r < ' ' || r > '~' }) {
			refuse()
			return
		}
	}
	// Each encoded word stands on its own, even when a character has several bytes.
	for word := range strings.FieldsSeq(string(raw)) {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(strings.TrimPrefix(word, "=?UTF-8?B?"), "?="))
		if strings.HasPrefix(word, "=?") && (err != nil || !utf8.Valid(decoded) || len(word) > 75) {
			refuse()
			return
		}
	}
	message, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		refuse()
		return
	}
	addresses, err := message.Header.AddressList("To")
	if err != nil || message.Header.Get("Content-Transfer-Encoding") != "base64" || message.Header.Get("Content-Type") != "text/plain; charset=UTF-8" {
		refuse()
		return
	}
	text, bodyErr := io.ReadAll(base64.NewDecoder(base64.StdEncoding, message.Body))
	subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil || bodyErr != nil {
		refuse()
		return
	}
	email := sent{Headers: len(message.Header), Subject: subject, Body: string(text)}
	for _, address := range addresses {
		email.To = append(email.To, address.Address)
	}
	f.sent = append(f.sent, email)
	_, _ = io.WriteString(w, `{"id":"18c","threadId":"18c","labelIds":["SENT"]}`)
}

func sendEmail(client *http.Client, to, subject, body string) (map[string]any, error) {
	return google.SendEmail(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Params: map[string]any{"to": to, "subject": subject, "body": body},
	}, "key")
}

func TestSendEmail(t *testing.T) {
	f := &fake{scopes: []string{"gmail.send"}}
	client := f.client(t)
	long, text := strings.Repeat("été 🎉 ", 40), strings.Repeat("Un long paragraphe. ", 100)
	outputs, err := sendEmail(client, "ada@example.com , o'neil+area@mail.example.org", long, "Bonjour,\nà demain\r\n"+text)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"message_id": "18c"}, outputs); diff != "" {
		t.Errorf("outputs (-want +got):\n%s", diff)
	}
	if _, err := sendEmail(client, "ada@example.com", "=?UTF-8?Q?not_encoded?=", "."); err != nil {
		t.Fatal(err)
	}
	want := []sent{
		{Headers: 5, To: []string{"ada@example.com", "o'neil+area@mail.example.org"}, Subject: long, Body: "Bonjour,\r\nà demain\r\n" + text},
		{Headers: 5, To: []string{"ada@example.com"}, Subject: "=?UTF-8?Q?not_encoded?=", Body: "."},
	}
	if diff := cmp.Diff(want, f.sent); diff != "" {
		t.Errorf("emails (-want +got):\n%s", diff)
	}
	if got := f.received()[0]; got.method != http.MethodPost || got.path != "/gmail/v1/users/me/messages/send" || got.authorization != "Bearer secret-token" {
		t.Errorf("request = %+v", got)
	}
}

// The values of the references are only known here.
func TestSendEmailCannotGainAHeaderOrARecipient(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	if _, err := sendEmail(client, "ada@example.com", "Hello\r\nBcc: eve@example.com\r\n\r\nother", "text"); err != nil {
		t.Fatal(err)
	}
	want := []sent{{Headers: 5, To: []string{"ada@example.com"}, Subject: "Hello  Bcc: eve@example.com    other", Body: "text"}}
	if diff := cmp.Diff(want, f.sent); diff != "" {
		t.Errorf("emails (-want +got):\n%s", diff)
	}
	for _, to := range []string{
		"", "ada", "ada@example", "ada@example.com,", "ada@example.com;eve@example.com", "Ada <ada@example.com>", "ada@example.com\r\nBcc: eve@example.com",
		"ada@example.com\n", "ada@éxample.com", strings.Repeat("a", 65) + "@example.com", "a@" + strings.Repeat("example.", 32) + "com",
	} {
		if _, err := sendEmail(client, to, "Subject", "text"); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", to, err)
		}
	}
	if got := len(f.received()); got != 1 {
		t.Errorf("%d requests", got)
	}
}

func TestSendEmailAcceptedWithoutReadableAnswer(t *testing.T) {
	outputs, err := sendEmail((&fake{status: http.StatusOK, answer: "<html>"}).client(t), "ada@example.com", "Subject", "text")
	if err != nil || len(outputs) != 0 {
		t.Errorf("outputs = %v, error = %v", outputs, err)
	}
}
