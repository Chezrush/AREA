package microsoft_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func sendEmail(client *http.Client, to string) (map[string]any, error) {
	return microsoft.SendEmail(context.Background(), catalog.Call{
		Client: client, AccessToken: "secret-token", Now: now,
		Params: map[string]any{"to": to, "subject": "Hello\r\nAda", "body": "First line\nSecond line"},
	}, "key")
}

func TestSendEmail(t *testing.T) {
	f := &fake{}
	outputs, err := sendEmail(f.client(t), "ada@example.com , grace@example.com")
	if err != nil || len(outputs) != 0 {
		t.Fatalf("SendEmail() = %v, %v", outputs, err)
	}
	want := []request{{
		method: http.MethodPost, path: "/v1.0/me/sendMail", authorization: "Bearer secret-token", contentType: "application/json",
		body: `{"message":{"subject":"Hello  Ada","body":{"contentType":"Text","content":"First line\nSecond line"},` +
			`"toRecipients":[{"emailAddress":{"address":"ada@example.com"}},{"emailAddress":{"address":"grace@example.com"}}]}}`,
	}}
	if diff := cmp.Diff(want, f.received(), cmp.AllowUnexported(request{})); diff != "" {
		t.Errorf("requests (-want +got):\n%s", diff)
	}
}

func TestSendEmailRefusesAnInvalidRecipient(t *testing.T) {
	f := &fake{}
	client := f.client(t)
	for _, to := range []string{"", "ada", "ada@example.com,", "ada@example.com;grace@example.com", "Ada <ada@example.com>"} {
		if _, err := sendEmail(client, to); apperr.From(err).Code != apperr.WorkflowInvalidParam {
			t.Errorf("%q: error = %v", to, err)
		}
	}
	if got := f.received(); len(got) != 0 {
		t.Errorf("requests = %+v", got)
	}
}
