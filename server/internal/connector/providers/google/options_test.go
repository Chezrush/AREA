package google_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestMailLabels(t *testing.T) {
	list := func(f *fake, cursor string) (catalog.OptionPage, error) {
		return google.MailLabels(t.Context(), catalog.Call{Client: f.client(t), AccessToken: "access"}, "", cursor)
	}
	f := &fake{status: http.StatusOK, answer: `{"labels":[{"id":"INBOX","name":"INBOX","type":"system"},{"id":"Label_7","name":"Invoices","type":"user"}]}`}
	page, err := list(f, "")
	if err != nil || fmt.Sprint(page.Options) != "[{INBOX INBOX} {Label_7 Invoices}]" || page.Next != "" {
		t.Fatalf("page %+v, %v", page, err)
	}
	if got := f.received()[0]; got.method != http.MethodGet || got.path != "/gmail/v1/users/me/labels" || got.authorization != "Bearer access" {
		t.Errorf("request = %+v", got)
	}
	if _, err := list(f, "2"); apperr.From(err).Code != apperr.RequestInvalid || len(f.received()) != 1 {
		t.Errorf("a cursor: %v", err)
	}
	if _, err := list(&fake{status: http.StatusUnauthorized}, ""); !errors.Is(err, catalog.ErrTokenRejected) {
		t.Errorf("401: %v", err)
	}
	_, err = list(&fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "7"}}, "")
	if wait, ok := errors.AsType[catalog.RateLimitedError](err); !ok || wait.RetryAfter != 7*time.Second {
		t.Errorf("429: %v", err)
	}
}
