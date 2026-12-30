package app_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/connector/providers/spotify"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestProviderFailure(t *testing.T) {
	quoted := func(err error) error {
		return apperr.Wrap(apperr.ProviderUnavailable, &url.Error{Op: "Post", URL: webhookURL, Err: err}, "Unreachable.")
	}
	refused := func(status int, reason string) error {
		return apperr.Wrap(apperr.ProviderRejected, fmt.Errorf("fake: %w", catalog.Refused(status, reason, "notFound")), "Refused.")
	}
	for name, tt := range map[string]struct {
		err    error
		status int
		reason string
	}{
		"known reason":   {refused(404, "notFound"), 404, "notFound"},
		"unknown reason": {refused(404, "access-1"), 404, ""},
		"no reason":      {refused(500, ""), 500, ""},
		"limit":          {catalog.RateLimitedError{RetryAfter: time.Minute, Status: 403}, 403, ""},
		"timeout":        {quoted(context.DeadlineExceeded), 0, "timeout"},
		"dns":            {quoted(&net.DNSError{Name: "hooks.example"}), 0, "dns"},
		"cut short":      {quoted(io.ErrUnexpectedEOF), 0, "answer_cut_short"},
		"unknown":        {quoted(errors.New("answered access-1")), 0, ""},
	} {
		if status, reason := app.ProviderFailure(tt.err); status != tt.status || reason != tt.reason {
			t.Errorf("%s: %d %q, want %d %q", name, status, reason, tt.status, tt.reason)
		}
	}
}

type answering struct {
	status int
	body   string
}

func (a answering) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: a.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(a.body))}, nil
}

// The answer of a provider quotes the credentials that it received. Nothing of
// it leaves connector, except a code of the closed list.
func TestNoCredentialLeavesInTheErrorOfAReaction(t *testing.T) {
	const bearer, webhook = "leaked-bearer", "https://discord.com/api/webhooks/1/leaked"
	for name, tt := range map[string]struct {
		handler catalog.Execute
		params  map[string]any
		answer  answering
		reason  string
	}{
		"google":              {google.CreateEvent, map[string]any{"title": "a", "start": "2026-12-27T10:00:00Z"}, answering{403, `{"error":{"message":"` + bearer + `","errors":[{"reason":"insufficientPermissions","message":"` + bearer + `"}]}}`}, "insufficientPermissions"},
		"token as the reason": {google.CreateEvent, map[string]any{"title": "a", "start": "2026-12-27T10:00:00Z"}, answering{400, `{"error":{"errors":[{"reason":"` + bearer + `"}]}}`}, ""},
		"discord":             {discord.SendMessage, map[string]any{"message": "a"}, answering{400, `{"code":50035,"message":"` + webhook + `"}`}, "invalid_form_body"},
		"spotify":             {spotify.AddToPlaylist, map[string]any{"playlist": "p1", "track_uri": "spotify:track:t1"}, answering{429, `{"error":{"reason":"QUOTA_EXCEEDED","message":"` + bearer + `"}}`}, "QUOTA_EXCEEDED"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRunning(t, limits)
			r.connect(t, "fake")
			r.execute = func(ctx context.Context, call catalog.Call, key string) (map[string]any, error) {
				return tt.handler(ctx, catalog.Call{
					Client: &http.Client{Transport: tt.answer}, AccessToken: bearer, Secret: webhook, Params: tt.params, Now: call.Now,
				}, key)
			}
			params, err := structpb.NewStruct(r.reaction().Params)
			if err != nil {
				t.Fatal(err)
			}
			server := grpcapi.New(&connectorv1.GetCatalogResponse{}, nil, r.runner, slog.New(slog.DiscardHandler))
			_, err = server.Execute(context.Background(), &connectorv1.ExecuteRequest{
				UserId: r.user.String(), ProviderId: "fake", ReactionId: "send", Params: params, IdempotencyKey: "run:" + name,
			})
			if err == nil {
				t.Fatal("no error")
			}
			sent := status.Convert(err)
			var failure *connectorv1.ProviderFailure
			for _, d := range sent.Details() {
				if f, ok := d.(*connectorv1.ProviderFailure); ok {
					failure = f
				}
			}
			if int(failure.GetHttpStatus()) != tt.answer.status || failure.GetReason() != tt.reason {
				t.Errorf("failure = %v, want %d %q", failure, tt.answer.status, tt.reason)
			}
			if text := sent.Proto().String() + r.logs.String(); strings.Contains(text, "leaked") {
				t.Errorf("a credential left connector: %s", text)
			}
		})
	}
}
