package httpapi

import "net/http"

// docsPage is the browsable view of the contract, rendered by Scalar.
//
// The script is loaded from jsDelivr at a pinned version, with an integrity hash (SRI): when the file
// served by the CDN changes, the browser refuses to run it. To update Scalar, change the version and
// compute the hash again:
//
//	curl -sL https://cdn.jsdelivr.net/npm/@scalar/api-reference@<version>/dist/browser/standalone.js \
//	  | openssl dgst -sha384 -binary | openssl base64 -A
//
// data-url is relative: the page works behind Traefik (/api/docs → /api/openapi.yaml) as well as
// directly (/docs → /openapi.yaml).
const docsPage = `<!doctype html>
<html lang="en">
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
