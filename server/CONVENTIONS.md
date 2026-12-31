# Server conventions

Complements `docs/en/CODE_CONTRACT.md` (§ 1, 6 to 9, 13 to 19). If they disagree, the contract wins.

## Commands

| Command | Effect |
|---|---|
| `make dev` | starts the Compose stack from `compose.yaml` at the repository root (PostgreSQL, Redis, Traefik, Mailpit, all services) |
| `make gen` | runs `buf generate`, `sqlc generate` and `oapi-codegen` |
| `make check` | lint (golangci-lint), `go test -race ./...`, generated-code check |
| `make migrate SERVICE=identity` | applies that service's migrations |
| `make migration SERVICE=identity NAME=add_sessions` | creates a timestamped goose migration (up + down) |

The root `Makefile` delegates the server targets to `server/Makefile`. The Go targets, shared with `authkit/` in `go.mk`, run the tools through Docker by default (no local Go needed); add `LOCAL=1` to use local tools.

## Where things go

| You are adding… | Location |
|---|---|
| a public HTTP endpoint | `api/openapi.yaml` → `make gen` → handler in `internal/gateway/httpapi/` → conformance test |
| a gRPC method | `proto/area/<service>/v1/*.proto` → `make gen` → server in `internal/<service>/grpcapi/` |
| SQL | `internal/<service>/store/queries/*.sql` → `make gen` (sqlc) |
| a migration | `internal/<service>/store/migrations/` (timestamped, up + down) |
| SQL or a migration of identity | `authkit/storage/postgres/{queries,migrations}/`, then `make -C authkit generate`; the work queue tables: `internal/identity/store/migrations/` |
| shared code | `internal/platform/<package>/`, only if two or more services need it |
| an environment variable | `config.go` of the service + `server/cmd/<service>/.env.example` (root `.env.example` for Compose and shared variables), prefixed with the service name (contract § 15) |
| a provider | `internal/connector/providers/<name>/` + one line in `providers/all.go` (contract § 19) |
| a queue job | handler in `internal/engine/jobs/` or `internal/identity/eventjobs/`, enqueued through `platform/queue` only |
| an error code | one constant and one line of the table in `internal/platform/apperr/` |

## Service skeleton

```
internal/<service>/
  app/        use cases (business logic, no transport, no SQL)
  grpcapi/    gRPC server: decode → call app → map errors
  store/      sqlc queries, migrations, repository implementations
  config.go   env struct (caarlos0/env), validated at startup
cmd/<service>/main.go   wiring by hand: config → logger/OTel → DB → store → app → grpcapi → serve
```

`app/` depends on interfaces it declares; `store/` and `grpcapi/` implement or call them.

## Calling a third party

`platform/egress` builds the client, once per service, in `main.go`:

```go
client, err := egress.New(egress.Config{Timeout: timeout, MaxResponseBytes: maxBytes}) // both from the environment
```

- Code that calls a third party **receives** a `*http.Client`; it does not build one. A test passes the client of its `httptest` server: the egress client refuses loopback and private addresses, and no setting changes that.
- Give the client to a library rather than its transport: `context.WithValue(ctx, oauth2.HTTPClient, client)`, `oidc.ClientContext(ctx, client)`. A client built only from the transport loses the deadline and follows redirects.
- `oauth2` and `go-oidc` fall back to `http.DefaultClient`, **without an error**, when the context carries no client, and the linter cannot see it. Test the wiring: point the token or discovery URL at a loopback server and expect `egress.ErrForbiddenAddress`.
- The linter forbids the default client and the package helpers (`http.Get`…), not a client built by hand (`&http.Client{}`): that one is for review to catch.
- A redirect comes back as a `3xx` response, to be treated as an answer of the provider.
- `egress.ErrForbiddenAddress` and `egress.ErrResponseTooLarge` (tested with `errors.Is`) are not worth a retry. A library may turn the second one into text while it reads a body (`oauth2` does).
- An error of `Do` quotes the URL, and a refusal the resolved address. When the URL is a secret (a webhook), never log the error as it is. None of it goes to a user.
- `-healthcheck` calls its own process on loopback, so it keeps its own `http.Client` with a timeout.

## What lint refuses

`server/.golangci.yml` (contract § 6), run by `make check` and by CI.

| Refused | Instead |
|---|---|
| a service importing another one | its gRPC client (`gen/`) |
| `app` importing `store`, `grpcapi`, `pgx` or `grpc` | declare the interface in `app`; an exception is written on its line: the composition root `engine/app`, and the call options of the generated client in `workflow/app` |
| a provider importing `app`, `store` or `grpcapi` of `connector` | `catalog` |
| `authkit` outside `identity`, except `authkit/principal` and `authkit/access` | |
| `crypto/*` (except `crypto/tls`) and `golang.org/x/crypto`, outside tests | `platform/crypto` |
| `time.Now`, `os.Getenv`, `fmt.Print`, the global `slog`, `panic` | the injected clock, `platform/config`, the injected logger, an error |
| an error of another module returned as it is | `fmt.Errorf("…: %w", err)` |

## Pitfalls

- Use `platform/clock`, `platform/egress` and `platform/crypto`, never their standard-library equivalents directly.
- Every gRPC client call carries a deadline from the context.
- The user of a call comes from `authtoken.User(ctx)`, never from a request field, except for the background methods that a contract names. A new method is refused without the gateway token until `main.go` lists it as anonymous.
- A handler that enqueues work does it **in the same transaction** as its data write, through `platform/queue`.
- Map domain errors with `apperr`; never return a raw `err.Error()` to a client.
- Every exported identifier and every package has a doc comment; inside a function, a comment gives a non-obvious reason, never a paraphrase of the code (contract §§ 4 and 6).
