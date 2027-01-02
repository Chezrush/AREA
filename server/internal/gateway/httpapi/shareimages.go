package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/errortracking"
	"github.com/Chezrush/AREA/server/internal/platform/lang"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ShareImages draws the pictures of the links to AREA. An unknown language gives English.
type ShareImages interface {
	// Site returns the picture of the product. It never fails: it stands in for the others.
	Site(language string) shareimage.Image
	Template(ctx context.Context, t shareimage.Template, language string) (shareimage.Image, error)
}

// WithShareImages gives the server the pictures of the links to AREA. timeout bounds the search of what a
// picture shows and the wait before drawing it: messengers do not wait for long. logger gets the
// failures, which no client sees.
func (s *Server) WithShareImages(images ShareImages, timeout time.Duration, logger *slog.Logger) *Server {
	s.shareImages, s.shareImageTimeout, s.shareImagesLogger = images, timeout, logger
	return s
}

// The address of a picture with its version always gives the same bytes. Without it, a new picture
// must reach the messengers in a reasonable time, and even more so after a failure.
const (
	keepForever = "public, max-age=31536000, immutable"
	keepAnHour  = "public, max-age=3600"
	keepAMinute = "public, max-age=60"
)

// shareImageRequest is what every picture route takes.
type shareImageRequest struct {
	language, version, known *string
}

// found is a picture and how long to keep it.
type found struct {
	shareimage.Image

	caching string
	// standIn tells that another picture may take this address later, whatever version it has.
	standIn bool
}

// answer returns the response with the picture, or the one that says it has not changed.
func (r shareImageRequest) answer(ctx context.Context, picture found) (*ShareImageImagepngResponse, ShareImageNotModifiedResponse) {
	caching := picture.caching
	if r.version != nil && *r.version == picture.Version && !picture.standIn {
		caching = keepForever
	}
	id := requestid.FromContext(ctx)
	etag := `"` + picture.Version + `"`
	if r.known != nil && matches(*r.known, etag) {
		return nil, ShareImageNotModifiedResponse{Headers: ShareImageNotModifiedResponseHeaders{CacheControl: caching, ETag: etag, XRequestID: &id}}
	}
	return &ShareImageImagepngResponse{
		Body: bytes.NewReader(picture.PNG), ContentLength: int64(len(picture.PNG)),
		Headers: ShareImageResponseHeaders{CacheControl: caching, ETag: etag, XRequestID: &id},
	}, ShareImageNotModifiedResponse{}
}

// GetDefaultShareImage implements GET /og/default.png.
func (s *Server) GetDefaultShareImage(ctx context.Context, request GetDefaultShareImageRequestObject) (GetDefaultShareImageResponseObject, error) {
	asked := shareImageRequest{request.Params.Lang, request.Params.V, request.Params.IfNoneMatch}
	picture, unchanged := asked.answer(ctx, found{Image: s.shareImages.Site(valueOf(asked.language)), caching: keepAnHour})
	if picture == nil {
		return unchanged, nil
	}
	return GetDefaultShareImage200ImagepngResponse{*picture}, nil
}

// GetTemplateShareImage implements GET /og/templates/{slug}.png.
func (s *Server) GetTemplateShareImage(ctx context.Context, request GetTemplateShareImageRequestObject) (GetTemplateShareImageResponseObject, error) {
	asked := shareImageRequest{request.Params.Lang, request.Params.V, request.Params.IfNoneMatch}
	language := valueOf(asked.language)
	drawn := s.orSite(ctx, language, func(ctx context.Context) (shareimage.Image, error) {
		return s.templatePicture(ctx, strings.TrimSuffix(request.File, ".png"), language)
	})
	picture, unchanged := asked.answer(ctx, drawn)
	if picture == nil {
		return unchanged, nil
	}
	return GetTemplateShareImage200ImagepngResponse{*picture}, nil
}

// orSite draws a picture, or returns the one of the site when there is nothing to show or the drawing
// fails.
func (s *Server) orSite(ctx context.Context, language string, draw func(context.Context) (shareimage.Image, error)) found {
	limited, cancel := context.WithTimeout(ctx, s.shareImageTimeout)
	defer cancel()
	picture, err := draw(limited)
	if err == nil {
		return found{Image: picture, caching: keepAnHour}
	}
	site := found{Image: s.shareImages.Site(language), caching: keepAMinute, standIn: true}
	switch code := apperr.From(err).Code; {
	case code == apperr.StoreNotFound, errors.Is(err, shareimage.ErrNoTitle):
		site.caching = keepAnHour
	case errors.Is(ctx.Err(), context.Canceled): // the client left
	case code == apperr.ServerUnavailable, errors.Is(err, context.DeadlineExceeded):
		// Known elsewhere, and repeated by every request while it lasts.
		s.shareImagesLogger.WarnContext(ctx, "share image not drawn, the one of the site is served", slog.Any("error", err))
	default:
		s.shareImagesLogger.ErrorContext(ctx, "share image not drawn, the one of the site is served", slog.Any("error", err))
		errortracking.Capture(ctx, err)
	}
	return site
}

func (s *Server) templatePicture(ctx context.Context, slug, language string) (shareimage.Image, error) {
	card, err := s.templates.GetTemplateCard(ctx, &workflowv1.GetTemplateCardRequest{Slug: slug})
	if err != nil {
		return shareimage.Image{}, fmt.Errorf("share image of a template: %w", err)
	}
	catalog, err := s.connector.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return shareimage.Image{}, fmt.Errorf("share image of a template: %w", err)
	}
	template := card.GetTemplate()
	title, summary := template.GetName().GetEn(), template.GetSummary().GetEn()
	if lang.Normalize(language) == "fr" {
		title, summary = template.GetName().GetFr(), template.GetSummary().GetFr()
	}
	return s.shareImages.Template(ctx, shareimage.Template{
		Title: title, Summary: summary, Color: template.GetColor(), Services: drawnServices(catalog, template.GetProviderIds()),
	}, language)
}

// drawnServices gives each service the mark and the color of the catalogue.
func drawnServices(catalog *connectorv1.GetCatalogResponse, ids []string) []shareimage.Service {
	services := make([]shareimage.Service, len(ids))
	for i, id := range ids {
		services[i] = shareimage.Service{ID: id}
		for _, provider := range catalog.GetProviders() {
			if provider.GetId() == id {
				services[i].Mark, services[i].Color = provider.GetDisplay().GetMark(), provider.GetDisplay().GetColor()
			}
		}
	}
	return services
}
