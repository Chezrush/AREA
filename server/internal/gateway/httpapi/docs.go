package httpapi

import "net/http"

// docsPage est l'interface navigable du contrat, rendue par Scalar.
//
// Le script est chargé depuis jsDelivr en version figée, avec un hash d'intégrité (SRI) : si le
// fichier servi par le CDN change, le navigateur refuse de l'exécuter. Pour mettre Scalar à jour,
// changer la version et recalculer le hash :
//
//	curl -sL https://cdn.jsdelivr.net/npm/@scalar/api-reference@<version>/dist/browser/standalone.js \
//	  | openssl dgst -sha384 -binary | openssl base64 -A
//
// data-url est relatif : la page fonctionne derrière Traefik (/api/docs → /api/openapi.yaml)
// comme en accès direct (/docs → /openapi.yaml).
const docsPage = `<!doctype html>
<html lang="fr">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>AREA API · documentation</title>
  </head>
  <body>
    <script id="api-reference" data-url="openapi.yaml"></script>
    <script
      src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.87.0/dist/browser/standalone.js"
      integrity="sha384-+sgZYb2eSTs2GLw3iFI0qYbCoogQntMNTpDj7r+JdL53zyrzVGjlh2zhF9SPmc7M"
      crossorigin="anonymous"></script>
  </body>
</html>
`

func serveDocs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsPage))
}
