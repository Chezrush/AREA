package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// fakeShareImages answers the language it is asked for as the picture.
type fakeShareImages struct{}

func (fakeShareImages) Site(language string) shareimage.Image {
	return shareimage.Image{PNG: []byte("site " + language), Version: "5174"}
}

// Template answers what it is asked to draw as the picture.
func (fakeShareImages) Template(_ context.Context, t shareimage.Template, language string) (shareimage.Image, error) {
	return shareimage.Image{PNG: fmt.Appendf(nil, "%s %+v", language, t), Version: "5174"}, nil
}

// brokenShareImages cannot draw the card of a template.
type brokenShareImages struct{ err error }

func (brokenShareImages) Site(language string) shareimage.Image {
	return fakeShareImages{}.Site(language)
}

func (b brokenShareImages) Template(context.Context, shareimage.Template, string) (shareimage.Image, error) {
	return shareimage.Image{}, b.err
}

func TestDefaultShareImage(t *testing.T) {
	const year, hour = "public, max-age=31536000, immutable", "public, max-age=3600"
	handler, err := httpapi.NewHandler(newServer(fakeChecker{}, &fakeIdentity{}), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		query, known, caching, body string
		status                      int
	}{
		"no parameter":        {status: 200, caching: hour, body: "site "},
		"current version":     {query: "?lang=fr&v=5174", status: 200, caching: year, body: "site fr"},
		"former version":      {query: "?v=dead", status: 200, caching: hour, body: "site "},
		"picture unchanged":   {query: "?v=5174", known: `"5174"`, status: 304, caching: year},
		"picture has changed": {known: `"dead"`, status: 200, caching: hour, body: "site "},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/og/default.png"+c.query, http.NoBody)
			if c.known != "" {
				req.Header.Set("If-None-Match", c.known)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != c.status || res.Body.String() != c.body {
				t.Errorf("status %d, body %q, want %d, %q", res.Code, res.Body, c.status, c.body)
			}
			if got := res.Header().Get("Cache-Control"); got != c.caching {
				t.Errorf("Cache-Control %q, want %q", got, c.caching)
			}
			if got := res.Header().Get("ETag"); got != `"5174"` {
				t.Errorf("ETag %q", got)
			}
		})
	}
}

func TestTemplateShareImage(t *testing.T) {
	down := status.Error(codes.Unavailable, "down")
	missing := apperr.ToGRPC("area.workflow", apperr.New(apperr.StoreNotFound, "The Store has no such template."))
	const (
		hour, minute = "public, max-age=3600", "public, max-age=60"
		services     = "Services:[{ID:github Mark:Gh Color:cassis} {ID:discord Mark: Color:}]"
	)
	for name, c := range map[string]struct {
		query, body, caching string
		workflow, connector  error
		images               httpapi.ShareImages
		// logged is the level of the only line of the log.
		logged string
		left   bool
	}{
		"English":            {body: " {Title:Tell everyone Summary:Issues Color:curacao " + services + "}", caching: hour},
		"French":             {query: "?lang=fr-CA", body: "fr-CA {Title:Préviens tout le monde Summary:Les issues Color:curacao " + services + "}", caching: hour},
		"current version":    {query: "?v=5174", body: " {Title:Tell everyone Summary:Issues Color:curacao " + services + "}", caching: "public, max-age=31536000, immutable"},
		"unknown":            {query: "?lang=fr&v=5174", workflow: missing, body: "site fr", caching: hour},
		"workflow is down":   {query: "?v=5174", workflow: down, body: "site ", caching: minute, logged: "WARN"},
		"connector is down":  {connector: down, body: "site ", caching: minute, logged: "WARN"},
		"the drawing failed": {images: brokenShareImages{errors.New("no font")}, body: "site ", caching: minute, logged: "ERROR"},
		"no title to draw":   {images: brokenShareImages{shareimage.ErrNoTitle}, body: "site ", caching: hour},
		"too slow":           {images: brokenShareImages{context.DeadlineExceeded}, body: "site ", caching: minute, logged: "WARN"},
		"the client left":    {images: brokenShareImages{context.Canceled}, body: "site ", caching: minute, left: true},
	} {
		t.Run(name, func(t *testing.T) {
			var logs strings.Builder
			if c.images == nil {
				c.images = fakeShareImages{}
			}
			workflows := &fakeWorkflows{err: c.workflow}
			server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{}, time.Second, fakeConnector{catalog: someCatalog(t), err: c.connector}, time.Second,
				workflows, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits()).
				WithTemplates(fakeTemplates{workflows}).WithShareImages(c.images, time.Second, slog.New(slog.NewTextHandler(&logs, nil)))
			handler, err := httpapi.NewHandler(server, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			res := httptest.NewRecorder()
			ctx, leave := context.WithCancel(t.Context())
			defer leave()
			if c.left {
				leave()
			}
			handler.ServeHTTP(res, httptest.NewRequestWithContext(ctx, http.MethodGet, "/og/templates/tell-everyone.png"+c.query, http.NoBody))
			if res.Code != http.StatusOK || res.Body.String() != c.body {
				t.Errorf("status %d, body %q, want %q", res.Code, res.Body, c.body)
			}
			if got := res.Header().Get("Cache-Control"); got != c.caching {
				t.Errorf("Cache-Control %q, want %q", got, c.caching)
			}
			if got := logs.String(); (got == "") != (c.logged == "") || !strings.Contains(got, c.logged) {
				t.Errorf("log %q, want level %q", got, c.logged)
			}
		})
	}
}
