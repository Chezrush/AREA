// Package errortracking sends unexpected errors to GlitchTip, which is Sentry-compatible.
//
// Tracking is on only when a DSN is set. Automatic collection is cut to the minimum: no user
// information, no cookie, no request body, no query parameter (an OAuth code can travel in the URL),
// and sensitive headers are filtered out.
package errortracking

import (
	"context"
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"
)

// Init sets up the Sentry client. It returns a function to call when the service stops, which sends
// the events still queued.
func Init(dsn, environment, release string) (flush func(), err error) {
	if dsn == "" {
		return func() {}, nil
	}
	err = sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		Environment:      environment,
		Release:          release,
		AttachStacktrace: true,
		DataCollection: &sentry.DataCollection{
			UserInfo:    sentry.Set(false),
			Cookies:     &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
			QueryParams: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
			HTTPBodies:  []sentry.BodyType{},
			HTTPHeaders: &sentry.HeaderCollectionConfig{
				Request:  &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionDenyList},
				Response: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionDenyList},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("error tracking: %w", err)
	}
	return func() { sentry.Flush(2 * time.Second) }, nil
}

// Capture reports an error that the caller hides from its client, and that nobody would otherwise see.
func Capture(ctx context.Context, err error) {
	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		hub = sentry.CurrentHub()
	}
	hub.CaptureException(err)
}
