// Package errortracking envoie les erreurs inattendues (panics) à GlitchTip, compatible Sentry.
//
// Le suivi n'est actif que si un DSN est configuré. La collecte automatique est réduite au strict
// nécessaire : ni informations utilisateur, ni cookie, ni corps de requête, ni paramètre de requête
// (un code OAuth peut passer dans l'URL), et les en-têtes sensibles sont filtrés.
package errortracking

import (
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"
)

// Init configure le client Sentry. Il renvoie une fonction à appeler à l'arrêt du service pour
// envoyer les événements encore en file.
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
		return nil, fmt.Errorf("suivi des erreurs: %w", err)
	}
	return func() { sentry.Flush(2 * time.Second) }, nil
}
