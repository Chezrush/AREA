package microsoft_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

func TestManifest(t *testing.T) {
	built, err := catalog.Build([]catalog.Module{{Manifest: microsoft.Manifest}})
	if err != nil {
		t.Fatal(err)
	}
	p := built.GetProviders()[0]
	if p.GetId() != "microsoft" || p.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Fatalf("provider = %v", p)
	}
	var got []string
	for _, a := range p.GetActions() {
		got = append(got, a.GetId())
	}
	for _, r := range p.GetReactions() {
		got = append(got, r.GetId()+" "+r.GetEffect().String())
	}
	if diff := cmp.Diff([]string{"new_email", "event_starting", "send_email EFFECT_NOT_IDEMPOTENT", "create_event EFFECT_IDEMPOTENT", "save_file EFFECT_NOT_IDEMPOTENT"}, got); diff != "" {
		t.Errorf("components (-want +got):\n%s", diff)
	}
}

func TestAccount(t *testing.T) {
	f := &fake{}
	account, err := microsoft.Account(context.Background(), f.client(t), "access")
	if err != nil || account != (catalog.Account{ID: "42", Label: "ada@example.com"}) {
		t.Fatalf("account = %+v, %v", account, err)
	}
	if got := f.received()[0]; got.path != "/v1.0/me" || got.authorization != "Bearer access" {
		t.Errorf("request = %+v", got)
	}
	_, err = microsoft.Account(context.Background(), (&fake{status: http.StatusUnauthorized}).client(t), "access")
	if !errors.Is(err, catalog.ErrTokenRejected) {
		t.Errorf("revoked token: %v", err)
	}
	_, err = microsoft.Account(context.Background(), (&fake{status: http.StatusOK, answer: `{}`}).client(t), "access")
	if !errors.Is(err, catalog.ErrUnreadable) {
		t.Errorf("no id: %v", err)
	}
}

// calls runs every component of the provider against client.
func calls(client *http.Client) map[string]error {
	call := catalog.Call{Client: client, AccessToken: "secret-token", Now: now}
	_, email := microsoft.NewEmail(context.Background(), call, nil)
	_, starting := microsoft.EventStarting(context.Background(), call, nil)
	_, sent := sendEmail(client, "ada@example.com")
	_, event := createEvent(client, map[string]any{"title": "Review", "start": "2026-12-31T09:00:00Z"}, "key")
	_, saved := saveFile(client, "AREA", "note.txt")
	return map[string]error{"new_email": email, "event_starting": starting, "send_email": sent, "create_event": event, "save_file": saved}
}

func TestFailures(t *testing.T) {
	code := func(want apperr.Code) func(error) bool {
		return func(err error) bool { return apperr.From(err).Code == want }
	}
	waits := func(want time.Duration) func(error) bool {
		return func(err error) bool {
			limited, ok := errors.AsType[catalog.RateLimitedError](err)
			return ok && limited.RetryAfter == want
		}
	}
	limit := func(retryAfter string) *fake {
		return &fake{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": retryAfter}}
	}
	for name, test := range map[string]struct {
		fake *fake
		want func(error) bool
	}{
		"revoked token":   {&fake{status: http.StatusUnauthorized}, func(err error) bool { return errors.Is(err, catalog.ErrTokenRejected) }},
		"limit":           {limit("12"), waits(12 * time.Second)},
		"distant limit":   {limit("99999999"), waits(24 * time.Hour)},
		"limit, no delay": {limit(""), waits(30 * time.Second)},
		"busy":            {&fake{status: http.StatusServiceUnavailable, header: map[string]string{"Retry-After": "7"}}, waits(7 * time.Second)},
		"not allowed":     {&fake{status: http.StatusForbidden, answer: `{"error":{"code":"accessDenied"}}`}, code(apperr.ProviderRejected)},
		"bad request":     {&fake{status: http.StatusBadRequest, answer: "<html>"}, code(apperr.ProviderRejected)},
		"outage":          {&fake{status: http.StatusServiceUnavailable}, code(apperr.ProviderUnavailable)},
	} {
		t.Run(name, func(t *testing.T) {
			for component, err := range calls(test.fake.client(t)) {
				if err == nil || !test.want(err) || strings.Contains(fmt.Sprint(err), "secret-token") {
					t.Errorf("%s error = %v", component, err)
				}
			}
		})
	}
}

type transport func() (*http.Response, error)

func (t transport) RoundTrip(*http.Request) (*http.Response, error) { return t() }

func TestUnreachable(t *testing.T) {
	client := &http.Client{Transport: transport(func() (*http.Response, error) { return nil, errors.New("connection reset") })}
	for component, err := range calls(client) {
		if apperr.From(err).Code != apperr.ProviderUnavailable {
			t.Errorf("%s error = %v", component, err)
		}
	}
}

type tooLarge struct{}

func (tooLarge) Read([]byte) (int, error) { return 0, egress.ErrResponseTooLarge }

// answers returns a client that gets this answer to every request.
func answers(body io.Reader) *http.Client {
	return &http.Client{Transport: transport(func() (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(body)}, nil
	})}
}

func TestUnreadableAnswerToAPoll(t *testing.T) {
	for name, poll := range map[string]catalog.Poll{"new_email": microsoft.NewEmail, "event_starting": microsoft.EventStarting} {
		_, err := poll(context.Background(), catalog.Call{Client: answers(strings.NewReader("<html>")), Now: now}, nil)
		if apperr.From(err).Code != apperr.ProviderUnavailable {
			t.Errorf("malformed: %s error = %v", name, err)
		}
		_, err = poll(context.Background(), catalog.Call{Client: answers(strings.NewReader("{}")), Now: now}, nil)
		if apperr.From(err).Code != apperr.ProviderUnavailable {
			t.Errorf("without a list: %s error = %v", name, err)
		}
		_, err = poll(context.Background(), catalog.Call{Client: answers(tooLarge{}), Now: now}, nil)
		if apperr.From(err).Code != apperr.ProviderRejected {
			t.Errorf("oversized: %s error = %v", name, err)
		}
	}
}

// workflow applies the same rules when a workflow is saved.
func TestParametersRefusedOnSave(t *testing.T) {
	providers, err := catalog.Registry([]catalog.Module{{
		Manifest: microsoft.Manifest, Account: microsoft.Account,
		Actions:   map[string]catalog.Poll{"new_email": microsoft.NewEmail, "event_starting": microsoft.EventStarting},
		Reactions: map[string]catalog.Execute{"send_email": microsoft.SendEmail, "create_event": microsoft.CreateEvent, "save_file": microsoft.SaveFile},
	}})
	if err != nil {
		t.Fatal(err)
	}
	p := providers["microsoft"]
	mail := func(to, subject, body string) map[string]any {
		return map[string]any{"to": to, "subject": subject, "body": body}
	}
	file := func(folder, name, content string) map[string]any {
		return map[string]any{"folder": folder, "name": name, "content": content}
	}
	for _, test := range []struct {
		check  func(map[string]any) []apperr.Field
		params map[string]any
		want   []string
	}{
		{p.Actions["event_starting"].Params.Check, map[string]any{}, nil},
		{p.Actions["event_starting"].Params.Check, map[string]any{"lead_minutes": float64(1440)}, nil},
		{p.Actions["event_starting"].Params.Check, map[string]any{"lead_minutes": float64(4)}, []string{"/params/lead_minutes"}},
		{p.Actions["event_starting"].Params.Check, map[string]any{"lead_minutes": float64(1441)}, []string{"/params/lead_minutes"}},
		{p.Reactions["send_email"].Params.Check, mail(strings.Repeat("ada@example.com, ", 9)+"grace@example.com", strings.Repeat("é", 255), strings.Repeat("é", 20000)), nil},
		{p.Reactions["send_email"].Params.Check, mail(strings.Repeat("ada@example.com,", 10)+"grace@example.com", "Hello", "Hello"), []string{"/params/to"}},
		{p.Reactions["send_email"].Params.Check, mail("Ada <ada@example.com>", "Hello", "Hello"), []string{"/params/to"}},
		{p.Reactions["send_email"].Params.Check, mail("ada", strings.Repeat("é", 256), strings.Repeat("é", 20001)), []string{"/params/body", "/params/subject", "/params/to"}},
		{p.Reactions["send_email"].Params.Check, mail("ada@example.com,", "", ""), []string{"/params/body", "/params/subject", "/params/to"}},
		{p.Reactions["create_event"].Params.Check, map[string]any{"title": "Review", "start": "2026-12-31T09:00:00+01:00", "duration_minutes": float64(1440), "time_zone": "Europe/Paris"}, nil},
		{p.Reactions["create_event"].Params.Check, map[string]any{"title": "Review"}, []string{"/params/start"}},
		{p.Reactions["create_event"].Params.Check, map[string]any{"title": "", "start": "tomorrow", "duration_minutes": float64(1441), "time_zone": "Paris"}, []string{"/params/duration_minutes", "/params/start", "/params/time_zone", "/params/title"}},
		{p.Reactions["save_file"].Params.Check, file("AREA/My notes", "..a", "x"), []string{"/params/name"}},
		{p.Reactions["save_file"].Params.Check, file("AREA/My notes", "v1.2 note.txt", strings.Repeat("é", 100_000)), nil},
		{p.Reactions["save_file"].Params.Check, file("AREA/..", "../note.txt", strings.Repeat("é", 100_001)), []string{"/params/content", "/params/folder", "/params/name"}},
		{p.Reactions["save_file"].Params.Check, file("../Private", "..", ""), []string{"/params/content", "/params/folder", "/params/name"}},
	} {
		var got []string
		for _, field := range test.check(test.params) {
			got = append(got, field.Pointer)
		}
		if diff := cmp.Diff(test.want, got); diff != "" {
			t.Errorf("%v (-want +got):\n%s", test.params, diff)
		}
	}
}
