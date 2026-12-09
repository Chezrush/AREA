# AREA — Code Contract

- **Version**: 1.0 — 2026-12-09
- **Status**: accepted by the team (decisions logged on 2026-12-09)
- **Source of truth**: this English file. `CODE_CONTRACT.fr.md` is a translation; if they differ, English wins.
- **Scope**: every line of code, configuration and documentation in this repository, whoever writes it (team member or automated coding agent).
- **Changing this contract**: a pull request approved by **two** members.

**Rule zero.** If a tool can check a rule, the tool checks it in CI and this file names the tool. A rule nobody can check is a guideline, and is written as one.

---

## 1. Architecture invariants

Breaking one of these requires an ADR in `doc/adr/`.

1. **Services.** `gateway`, `identity`, `connector`, `workflow`, `engine` (one binary, three modes: `api`, `scheduler`, `worker`). Clients: `web` (SPA) and `mobile` (Expo). Build helper: `mobile-builder`. Planned later: `ai` (Python) and `notifier`. Each new service needs an ADR that justifies the split.
2. **Exposure.** Only Traefik and `gateway` are reachable from outside. Clients never call a service directly.
3. **Contracts.** The public API is REST/JSON, described **first** in `server/api/openapi.yaml`. Internal calls use gRPC, with contracts in `server/proto/`.
4. **Data ownership.** Each service has its own PostgreSQL schema, role and `DATABASE_URL`. Joins and foreign keys across schemas are forbidden.
5. **Orchestration.** `engine` drives every run. `connector` is the only service that talks to third parties, and the only one that reads or decrypts third-party tokens.
6. **Providers.** A provider is a module of `connector`: `server/internal/connector/providers/<name>/`. There is no runtime plugin loading (ENG-EXT forbids dynamic loading of third-party code).
7. **Work queue.** The queue is reached only through the `internal/platform/queue` interface. The current implementation is River (PostgreSQL). Engine code never imports River directly.
8. **Scaling.** Services are stateless. They scale by adding replicas, and worker concurrency is set by configuration.
9. **Runtimes.** Docker Compose is the reference runtime: development, evaluation and APK build. Kubernetes manifests are an additional target, not a replacement.
10. **Redis** holds caches and rate-limit counters only. It is never a source of truth.

## 2. Repository layout

```
server/                       single Go module
  cmd/<service>/              one main package per service
  internal/<service>/         service code (never imported by another service)
  internal/platform/          shared code: apperr, config, crypto, egress, queue, clock, observability, authtoken
  internal/connector/providers/<name>/   one folder per provider
  proto/<service>/v1/         gRPC contracts
  api/openapi.yaml            public API contract
web/                          React SPA
mobile/                       Expo app
  modules/<name>/             native modules (Kotlin / Swift), rare and justified
packages/api-client/          TypeScript client generated from openapi.yaml
deploy/compose/  deploy/k8s/  deploy/observability/
doc/                          ADRs, architecture, this contract
```

## 3. Toolchain

| Tool | Version | Pinned in |
|---|---|---|
| Go | 1.27.x | `go.mod` (`toolchain`), `.mise.toml` |
| Node.js | 26 LTS | `.mise.toml`, `package.json` (`engines`) |
| pnpm | 11.x | `package.json` (`packageManager`) |
| TypeScript | 7.x (fallback to 6.x for `mobile/` only if Expo breaks; record it in an ADR) | lockfile |
| PostgreSQL | 18 | Compose / K8s manifests |
| buf, golangci-lint v2, Biome 2 | latest at init | `.mise.toml` / lockfile |
| Expo SDK | 58 (frozen except security fixes) | `mobile/package.json` |

- Exact versions live in lockfiles. Dependency updates arrive through grouped weekly Renovate pull requests.
- **One entry point**, the root `Makefile`:
  - `make dev` starts the stack;
  - `make check` runs lint, tests and the generated-code check;
  - `make test`, `make gen`, `make migrate`, `make apk` do what their names say.
- Editor settings come from `.editorconfig`: UTF-8, LF, final newline, 2 spaces (tabs in Go).

## 4. Language

- **English** for identifiers, file names, commits, pull requests, issues, log messages, code comments and documentation.
- French translations of documentation live next to the original as `*.fr.md`, marked "Traduction" at the top. English is the reference.
- **No user-facing text is hardcoded.** Every visible string goes through i18n keys, in English and French (§ 10).

## 5. Git workflow and environments

- **One long-lived branch: `main`**, protected: no direct push, squash merge only, linear history.
- **Branch names**: `<type>/<ticket>-<short-description>`, for example `feat/T26-local-login`.
- **Commits** follow Conventional Commits: `type(scope): summary`. Types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`, `perf`. Scopes: `gateway`, `identity`, `connector`, `workflow`, `engine`, `platform`, `proto`, `api`, `web`, `mobile`, `deploy`, `ci`, `doc`.
- **Pull requests**:
  - link their issue (`Closes #N`);
  - fill the template checklist, which is the Definition of Done;
  - aim for 400 changed lines or fewer, excluding generated code (a guideline);
  - need **one approval from the code owner** of each touched area (`.github/CODEOWNERS`).
- **Required checks before merge**: lint, tests (with `-race` for Go), build, generated code up to date, OpenAPI conformance test, dependency scan, secret scan.
- **No AI attribution** in commits, pull requests or issues: no tool-related `Co-Authored-By` trailers, no mention of automated agents.
- **Environments**:
  - every merge into `main` deploys automatically to **staging**;
  - pushing a tag `vX.Y.Z` (semantic versioning) deploys **the same images** to **production**;
  - each image is built **once per commit**, tagged with the commit SHA and published to GHCR;
  - nothing is ever built on a deployment target.

## 6. Go

### Approved libraries

| Need | Library |
|---|---|
| HTTP server (gateway) | `net/http` (standard library) |
| OpenAPI | `oapi-codegen` v2, strict server; `kin-openapi` for request validation and the conformance test. OpenAPI **3.0.3** until oapi-codegen fully supports 3.1 |
| gRPC | `google.golang.org/grpc`, `grpc.health.v1`, `otelgrpc` |
| Database | `pgx` v5 + `sqlc`; migrations with `goose` |
| Queue | River (`riverpgxv5`), only behind `platform/queue` |
| Configuration | `caarlos0/env`, validated at startup (fail fast) |
| Logs | `log/slog` (JSON) + `otelslog` bridge |
| Error tracking | `sentry-go` pointed at GlitchTip |
| OIDC / OAuth | `coreos/go-oidc/v3`, `golang.org/x/oauth2` |
| Crypto | standard library (`crypto/aes`, `crypto/cipher` GCM, `crypto/ed25519`, `crypto/rand`) + `golang.org/x/crypto/argon2`, only through `platform/crypto` |
| IDs | UUIDv7: standard `uuid` package if it generates v7, otherwise `google/uuid` |
| Tests | `testing`, `google/go-cmp`, `testcontainers-go` |

Any dependency outside this table needs a written justification in the pull request: purpose, maintenance, licence, known vulnerabilities.

### Rules

- `ctx context.Context` is always the first parameter, and `error` the last return value.
- Constructors are wired by hand in `main.go`; no dependency-injection framework.
- Interfaces are declared by the consumer and stay small (one to three methods). Test doubles are hand-written fakes.
- **Boundaries.** `internal/<service>` may import `internal/platform`, never another `internal/<service>`. Services talk to each other through gRPC clients. Enforced by `depguard`.
- **Errors.**
  - Wrap with `fmt.Errorf("...: %w", err)`.
  - Domain errors use `apperr.Error{Code, Message, Cause}`.
  - One mapping table turns an `apperr` code into a gRPC status, then into an HTTP `problem+json` response.
- **Time** comes from an injected `platform/clock`. Calling `time.Now()` directly in domain code is forbidden.
- **No `panic`** outside start-up. **No mutable global state**, except registries filled at start-up.
- **Outbound HTTP** goes only through `platform/egress`. `http.DefaultClient`, `http.Get` and similar calls are forbidden (`forbidigo`).
- Generated code (sqlc, oapi-codegen, buf) is committed. CI fails if it is stale.
- Every exported identifier of `internal/platform`, and every provider and node interface, has a doc comment.
- **Tooling.**
  - golangci-lint v2 (`.golangci.yml`) runs `govet`, `staticcheck`, `errcheck`, `gosec`, `errorlint`, `bodyclose`, `noctx`, `sqlclosecheck`, `contextcheck`, `gocritic`, `misspell`, `revive`, `depguard`, `forbidigo`.
  - Formatting uses `gofumpt` and `goimports`.
  - `go test -race` runs in CI.

## 7. Public API (OpenAPI)

- Every route lives under `/v1`, with plural, kebab-case resource names: `/v1/workflows/{workflowId}/runs`. `/health`, `/openapi.yaml`, `/docs` and `/about.json` stay outside the prefix.
- **Order of work**: change `openapi.yaml`, run `make gen`, implement the strict handler, then the conformance test passes.
- JSON fields are **camelCase**. Dates are RFC 3339 in UTC with `Z`. Identifiers are UUIDv7 strings.
- Enum values are lowercase snake_case strings (`succeeded`, `needs_reauth`).
- An optional field with no value is **omitted**. `null` is used only when "empty" carries business meaning.
- **Pagination** is cursor-based: `?limit=` (default 20, maximum 100) and `?cursor=`. Responses have the shape `{ "items": [...], "nextCursor": "..." }`.
- **Errors** follow RFC 9457 (`application/problem+json`) with:
  - a stable machine `code` (`workflow.invalid_reference`), which clients translate;
  - an `errors[]` array for field errors.

  The `detail` of a 500 response is never sent to clients.
- `POST` creation endpoints accept an `Idempotency-Key` header.
- Every response carries `X-Request-ID`.
- **`/about.json`**:
  - carries `schema_version` (integer) and `catalog_version` (a hash of the manifests), plus an `ETag`;
  - describes action and reaction parameters in **JSON Schema** (a subset: `type`, `enum`, `format`, `minLength`, `maxLength`, `minimum`, `maximum`, `pattern`), so clients can generate their forms.
- **Keys published by nodes** (`{{ trigger.subject }}`, `{{ node_2.file_id }}`) are **snake_case**.

## 8. Protobuf

- Managed with `buf`: `buf lint` (STANDARD rules), `buf breaking` against `main`, `buf generate`.
- Packages are named `area.<service>.v1`.
- Dates use `google.protobuf.Timestamp`; identifiers are `string`.
- Errors use standard gRPC codes, plus `google.rpc.ErrorInfo` carrying the same stable `code` as the HTTP API.
- A field number is never reused: mark removed fields `reserved`. A breaking change creates a new `v2` package next to `v1`.

## 9. Database

- **Naming**: snake_case, plural table names, `idx_<table>_<columns>`, constraints prefixed `uq_`, `fk_`, `ck_`.
- **Primary key**: `id uuid`, a UUIDv7 generated by the application.
- **Timestamps**: `created_at timestamptz NOT NULL DEFAULT now()`; `updated_at` is set by the application.
- **Hard deletes only**, no `deleted_at` (GDPR).
- **Enumerations**: `text` with a `CHECK` constraint, never a PostgreSQL `ENUM`.
- `jsonb` is allowed only for node configuration and step outputs.
- **Migrations**:
  - `goose` SQL files, named with a **timestamp**;
  - an `up` **and** a `down` are both mandatory;
  - a merged migration is **never edited**.
- Migrations run through `<service> migrate`: a one-shot Compose service, and an init container in Kubernetes. They never run when a replica starts.
- Finished runs are immutable. A trigger refuses any `UPDATE` or `DELETE` on a run in a terminal state. Only the dedicated retention role may purge.

## 10. TypeScript (web and mobile)

- **Package manager**: pnpm workspaces. The 24-hour minimum release age stays on (supply-chain protection).
- **Compiler**: `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`. `any` is forbidden.
- **Lint and format**: Biome 2, including its accessibility rules. No ESLint and no Prettier.
- **API client**: `openapi-typescript` + `openapi-fetch`, generated into `packages/api-client`. Nobody hand-writes API types.
- **Server state**: TanStack Query. **Local state**: React state and context; add Zustand only for a real, written need.
- **Forms**: React Hook Form + Zod for fixed forms. Action and reaction forms are **generated** from the JSON Schema in `/about.json`.
- **i18n**: i18next (react-i18next on web, i18next on Expo), with **the same keys** on both clients. Languages are EN and FR; the device or browser language is used, falling back to English. Keys follow `screen.element.state`.
- **Error display**: the client translates the API error `code`. It never shows a raw server message to the user.
- **Dates and numbers**: native `Intl`.
- **Imports**: `@/` alias; no default exports, except where a framework requires them.
- Any new dependency needs a written justification in the pull request.

## 11. Web

- React 19.2+, Vite 8, `@vitejs/plugin-react` v6, React Router 8 (library mode).
- **Components**: React Aria Components. **Styling**: CSS Modules or Tailwind v4, *decided by the web owner and recorded here*. Design tokens are CSS variables shared with mobile.
- **Builder**: a list of steps, where the condition shows two sub-lists. A read-only graph view (`@xyflow/react`) may come later.
- **Security**:
  - strict CSP served by the web container;
  - `dangerouslySetInnerHTML` forbidden (Biome);
  - no token in `localStorage`;
  - requests sent with `credentials: 'include'`.
- **Tests**: Vitest + Testing Library. End-to-end with Playwright + `@axe-core/playwright`; zero `serious` or `critical` axe violation is allowed in CI.
- Served by `nginx-unprivileged`, with security headers and an SPA fallback.

## 12. Mobile

- Expo SDK 58, Expo Router.
- Styling follows the web choice: `StyleSheet` with the shared tokens, or NativeWind if the web uses Tailwind.
- **Tokens** are stored only in `expo-secure-store`.
- **Login**: `expo-auth-session` with PKCE, returning through App Links (Android) and Universal Links (iOS).
- **Notifications and widgets**: `expo-notifications`, `expo-widgets`.
- **Native code**: only in `mobile/modules/<name>` (Expo Modules API, Kotlin and Swift), with a justification in the pull request.
- **Server address**: set on first launch, checked with `/health` and `/about.json`, editable in settings. HTTPS is required except for localhost and LAN in development.
- **Tests**: Jest (`jest-expo`) + React Native Testing Library; Maestro end-to-end tests after the MVP.
- The APK is built by the Compose service `mobile-builder` (`expo prebuild`, then Gradle) and served by the web container.

## 13. Tests

- New or changed business logic ships with tests. A change to `openapi.yaml` ships with the conformance test.
- No global coverage threshold. Coverage of **at least 80 %** is required on the critical packages: workflow validation, `{{ }}` substitution, event deduplication, `platform/crypto` and `platform/egress`.
- Repository tests use a real PostgreSQL (`testcontainers-go`).
- Every provider ships a **fake server** for tests. CI never calls a real third party.
- The end-to-end MVP workflow test runs in CI with Compose and the fake providers.
- Each test creates its own data; tests never share a database.

## 14. CI, images and supply chain

- Platform: GitHub Actions. Jobs are triggered by the paths they cover: `server`, `web`, `mobile`, `proto`, `api`, `deploy`.
- **Security scans**: `govulncheck`, `gosec` (inside golangci-lint), `pnpm audit`, Trivy (images), gitleaks (content and history). Findings of severity **High** or above block the merge.
- **Accepted findings** are recorded with their rationale and compensating measures in `doc/security/accepted-findings.md`.
- **Dockerfiles**:
  - multi-stage builds;
  - Go images on `distroless/static:nonroot`;
  - non-root user;
  - a `HEALTHCHECK` (`<service> -healthcheck`);
  - no secret in any image.

## 15. Configuration and secrets

- Variable names are UPPER_SNAKE_CASE. Standard names are used when they exist (`DATABASE_URL`, `OTEL_EXPORTER_OTLP_ENDPOINT`); otherwise the name is prefixed with the service (`CONNECTOR_POLL_MIN_INTERVAL`).
- `.env.example` lists **every** variable, each with a description and a harmless placeholder. CI fails if the code reads a variable that the file does not list.
- **Secrets** reach containers through the environment (Compose) or Kubernetes Secrets. They never appear in the repository, an image or a log.

## 16. Observability

- **Mandatory log fields**: `service`, `request_id`, `trace_id`, `span_id`; plus `user_id`, `run_id` and `node_id` when relevant.
- **Never logged**: passwords, tokens (even encrypted), OAuth codes, cookies, third-party request bodies, email addresses. An automated test searches the logs of a full run for these patterns.
- **Levels**: `debug` is off in production; `error` is reserved for what needs a human action.
- **Metrics** follow the OpenTelemetry semantic conventions. Business metrics are prefixed `area_` (`area_runs_total`).

## 17. Security rules

- SQL is written only through sqlc. Building a query by concatenating strings is forbidden.
- Outbound calls go only through `platform/egress`. Crypto goes only through `platform/crypto`.
- Third-party tokens are decrypted only inside `connector`.
- Cookies use the `__Host-` prefix and are `HttpOnly`, `Secure`, `SameSite=Lax`.
- All input is validated against a contract before it is used: OpenAPI for HTTP, node JSON Schemas for workflows.
- Services accept a user identity only from the signed internal token issued by `gateway`.

## 18. Idempotent, modular, nothing hardcoded

- Provider-specific code exists only inside `providers/<name>/`. A condition like `if provider == "github"` anywhere else is a review blocker.
- Every queue handler is idempotent, and every job carries a uniqueness key. Delivery is **at least once**.
- Every third-party side effect carries the idempotency key `run_id:node_id`. Where the provider cannot honour it, the limit is documented in the provider manifest.
- Delays, intervals, retry counts and quotas come from the manifest, the environment or the database, **never from a constant in code**.
- A workflow run always references an immutable workflow version.

## 19. Adding a provider, an action or a reaction

The target is **one folder, one manifest and one registration line**. The engine never changes.

```
server/internal/connector/providers/spotify/
  manifest.yaml        declarations (what the catalogue shows)
  spotify.go           Poll / Execute implementations
  fake_test_server.go  fake Spotify API for tests
```

Shape of the manifest, version 1. ADR 0015 is the authority, and this example is illustrative only:

```yaml
id: spotify
manifest_version: 1
name: { en: Spotify, fr: Spotify }
auth:
  type: oauth2
  authorize_url: https://accounts.spotify.com/authorize
  token_url: https://accounts.spotify.com/api/token
  pkce: true
  scopes: [user-read-currently-playing, playlist-modify-private]
  client_id_env: SPOTIFY_CLIENT_ID
  client_secret_env: SPOTIFY_CLIENT_SECRET
actions:
  - id: track_played_by_artist
    description: { en: "I play a track by an artist", fr: "Je lance un titre d'un artiste" }
    detection: poll            # poll | push | both
    interval: { default: 60s, min: 30s }
    params:                    # JSON Schema
      type: object
      required: [artist_name]
      properties:
        artist_name: { type: string, minLength: 1 }
    outputs: { track_name: string, artist_name: string, track_url: string, played_at: datetime }
reactions:
  - id: add_track_to_playlist
    description: { en: "Add a track to a playlist", fr: "Ajouter un titre à une playlist" }
    side_effect: true
    idempotency: none          # native | none (documented limit)
    params: { type: object, required: [playlist_id, track_uri], properties: { playlist_id: { type: string }, track_uri: { type: string } } }
    outputs: { snapshot_id: string }
```

Steps:

1. Create the folder and write the manifest.
2. Implement only the handlers it declares.
3. Write the fake server and the tests.
4. Add one line to `providers/all.go`.
5. Add the client variables to `.env.example`.
6. Check that `/about.json` shows the new entries without any client change.

`HOWTOCONTRIBUTE.md` repeats this procedure.

## 20. Automated coding agents

- Read this contract, then the conventions file of the zone you touch (`server/`, `web/`, `mobile/`).
- Work on a branch, run `make check` before proposing a pull request, and never push to `main`.
- Never edit a merged migration, `openapi.yaml` or a `.proto` file without saying so explicitly in the pull request description.
- Never add a dependency outside the approved lists without the written justification.
- Same rules as everyone: no AI attribution in commits, pull requests or issues.
