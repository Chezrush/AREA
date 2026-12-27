# ADR 0012: HTTP API, net/http, OpenAPI written first and Scalar documentation

- **Status**: Proposed, to be validated by the group
- **Date**: 2026-12-05
- **Deciders**: val (Chezrush), to be confirmed in session (gab carries T018, raph and jerem call the API)
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

The subject requires an OpenAPI contract served by the server, with a browsable interface, that covers
every endpoint called by the clients, error responses included, and a test that fails when the
implementation and the description diverge. ADR 0001 named Fiber "as a starting point, not fixed". The
gateway (ADR 0011) is the only one to serve this API.

## Options considered

**HTTP framework**

| Option | Against, for this project |
|---|---|
| **net/http** (standard library, router with methods and parameters since Go 1.22) | A little more code for the middlewares |
| Fiber | Based on fasthttp, not compatible with net/http: oapi-codegen (strict mode), kin-openapi and the standard OpenTelemetry instrumentation do not plug into it directly |
| chi | A good choice, but one more dependency for what the standard library now does |
| Gin, Echo | Heavier than chi, with no benefit here |

**Link between the code and the contract**

| Option | Against, for this project |
|---|---|
| **Contract written first + oapi-codegen (strict server)** | Generated code to regenerate at each change of the contract |
| Handlers written by hand + conformance test alone | Divergence is detected only by the tests, and only on the cases tested |
| Contract generated from the code (swaggo) | Swagger 2.0, annotations that drift from the code: contrary to "the contract is authoritative" |

**Browsable interface**: Swagger UI (planned in `methode-et-outils.md`), Redoc (read-only, no way to try
a request) or Scalar (request trials, code examples, search).

## Decision

- **net/http** from the standard library for the gateway.
- **`server/api/openapi.yaml` written first** (OpenAPI 3.0.3, in English since #57). **oapi-codegen**
  generates the types and a "strict server" interface from it: an operation added to the contract
  without being implemented, or a response of an undeclared type, **prevents compilation**.
- **Conformance test** (`internal/gateway/httpapi/contract_test.go`): every real response is validated
  by kin-openapi (status, headers, Content-Type, body schema), and the contract itself, examples
  included, is validated. Verified by deliberately modifying the contract: the test fails.
- **Errors in RFC 9457 format** (`application/problem+json`), a single `Problem` schema, with an
  `errors[]` extension (field, stable code, message with a suggestion) for validation errors tied to
  fields, as form accessibility requires. The detail of a 500 error is never returned to the client.
- **Versioning by `/v1` prefix** for the business routes. `/health`, `/openapi.yaml` and `/docs` stay
  outside the prefix.
- **`X-Request-ID`** on every response, taken from the request if it is valid, propagated to the
  services over gRPC and present in every log line.
- **Scalar** on `GET /docs`, loaded from jsDelivr **in a pinned version with an integrity hash (SRI)**:
  a script modified on the CDN side is refused by the browser. The raw contract is served on
  `GET /openapi.yaml`, embedded in the binary.

## Consequences

**Positive**

- The contract cannot drift from the code without breaking compilation or CI (the "Generated code up to
  date" job).
- No HTTP framework dependency; compatibility with the whole net/http ecosystem.

**Negative, accepted trade-offs**

- `/docs` needs network access to jsDelivr. `/openapi.yaml` works without it.
- Production answers `404` on both: they are for developers, who have staging and their own machine. This
  hides nothing secret, since the contract is in the public repository; the routes stay protected by the
  session and the validation. The browsable interface that the subject asks for is shown on staging or on the
  local stack.
- OpenAPI 3.0 and not 3.1: oapi-codegen does not yet fully support 3.1.
- Every response must redeclare the `X-Request-ID` header and the `default` response in the contract:
  this is verbose, but exact.
- The move from Fiber to net/http does not contradict ADR 0001 ("framework not fixed") and cost no
  rewrite: no Fiber code existed.
