package httpapi

import (
	"bytes"
	"context"

	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ShareImages draws the pictures of the links to AREA.
type ShareImages interface {
	// Site returns the picture of the product, in English when the language is unknown.
	Site(language string) shareimage.Image
}

// WithShareImages gives the server the pictures of the links to AREA.
func (s *Server) WithShareImages(images ShareImages) *Server {
	s.shareImages = images
	return s
}

// The address of a picture with its version always gives the same bytes. Without it, a new picture
// must reach the messengers in a reasonable time.
const (
	keepForever = "public, max-age=31536000, immutable"
	keepAnHour  = "public, max-age=3600"
)

// GetDefaultShareImage implements GET /og/default.png.
func (s *Server) GetDefaultShareImage(ctx context.Context, request GetDefaultShareImageRequestObject) (GetDefaultShareImageResponseObject, error) {
	var language string
	if request.Params.Lang != nil {
		language = *request.Params.Lang
	}
	picture := s.shareImages.Site(language)
	caching := keepAnHour
	if v := request.Params.V; v != nil && *v == picture.Version {
		caching = keepForever
	}
	id := requestid.FromContext(ctx)
	etag := `"` + picture.Version + `"`
	if known := request.Params.IfNoneMatch; known != nil && matches(*known, etag) {
		return GetDefaultShareImage304Response{Headers: ShareImageNotModifiedResponseHeaders{CacheControl: caching, ETag: etag, XRequestID: &id}}, nil
	}
	return GetDefaultShareImage200ImagepngResponse{ShareImageImagepngResponse{
		Body: bytes.NewReader(picture.PNG), ContentLength: int64(len(picture.PNG)),
		Headers: ShareImageResponseHeaders{CacheControl: caching, ETag: etag, XRequestID: &id},
	}}, nil
}
