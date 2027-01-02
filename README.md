# AREA

[![CI of main](https://github.com/Chezrush/AREA/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Chezrush/AREA/actions/workflows/ci.yml?query=branch%3Amain)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/github/README_banner.png">
  <img src="assets/github/README_banner_white.png" alt="AREA : quand ceci, alors cela." width="100%">
</picture>

An automation suite that connects the online services you already use. When an event happens in a service (a mail received, a file added, an issue opened), the product detects it and automatically triggers one or more actions in other services.

The product has three parts:

- an **application server**, which holds all the logic: accounts, services, workflows and hooks;
- a **web client**, to subscribe to services and build workflows;
- an **Android mobile client**, to follow workflows, enable or disable them and see what they did.

## Contents

- [Vocabulary](#vocabulary)
- [Requirements](#requirements)
- [Installation and running](#installation-and-running)
- [Tests](#tests)
- [Public API](#public-api)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Usage de l'IA](#usage-de-lia)
- [Licence](#licence)

## Vocabulary

| Term | Meaning |
| --- | --- |
| Service | A third-party platform the user subscribes to (messaging, storage, software forge…) |
| Action | An event detected in a service; it is the trigger of a workflow |
| REAction | A task performed by the product in a service, in response to an Action |
| Hook | The mechanism that detects Actions, without any client being open |
| Workflow | A chain of nodes: a trigger, one or more reactions, and at most one condition with two branches |
| AREA | The smallest possible workflow: one Action linked to one REAction |

## Requirements

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose v2.24 or later: the whole product is built and started with Docker Compose.
- `make`, for the server commands. Go is not needed: the commands run in containers.
- Node.js 26 and pnpm 12, pinned in `.mise.toml` (`mise install`): to develop the web and mobile clients outside Docker, and for `make check`, `make test` and `make gen` at the root, which also run the checks of the pnpm workspace on the host.

## Installation and running

```bash
git clone https://github.com/Chezrush/AREA
cd AREA
cp .env.example .env          # Compose variables (ports, PostgreSQL, one password per service, token keys)
docker compose up --build     # or: docker compose watch, which rebuilds a service when its code changes
```

Each server service has its own variables, with defaults suited to Compose. To override them, copy `server/cmd/<service>/.env.example` to `server/cmd/<service>/.env`. The web client has its own in `web/.env.example`, only needed to develop it outside Docker.

To also start observability (Grafana and GlitchTip), set `OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318` in `.env`, then run:

```bash
docker compose --profile observability up --build
```

| Item | Where to find it |
| --- | --- |
| Application server (API) | http://localhost:8080/api |
| Web client | http://localhost:8080 |
| Installable Android APK | `make apk` (with the stack running), then http://localhost:8080/download/area.apk |
| Traefik dashboard | http://localhost:8081 |
| Mailpit (development mail) | http://localhost:8025 |
| Grafana (`observability` profile, user `admin`, password `GRAFANA_ADMIN_PASSWORD`) | http://localhost:3000 |
| Run and queue metrics (Prometheus format) | http://localhost:9464/metrics |
| GlitchTip (`observability` profile) | http://localhost:8000 |

### Observability

The **Activity** page of the web client (http://localhost:8080/activity) shows how much your workflows ran over a period and which ones fail most. The `observability` profile brings up Grafana with its data sources and four dashboards (overview, platform, product, runs), on Prometheus, Loki and Tempo, fed by Grafana Alloy. It is meant for a developer machine: Alloy mounts the Docker socket. Production does not start it.

Its variables are in [`.env.example`](.env.example): `OTEL_EXPORTER_OTLP_ENDPOINT`, `GRAFANA_PORT`, `GRAFANA_ADMIN_PASSWORD`, `GRAFANA_DB_PASSWORD`, `METRICS_DB_PASSWORD`, `ENGINE_METRICS_PORT`, and `CADVISOR_CONTAINERD_SOCKET` (with OrbStack: `/var/run/docker/containerd/containerd.sock`). See [SYS-OBS](docs/en/features/sys-obs.md) and its [demo](docs/en/demo/sys-obs-demo.md).

The server architecture (HTTP gateway, gRPC microservices, Traefik, PostgreSQL, Redis) is described in [ADR 0011](docs/en/adr/0011-architecture-microservices-grpc.md).

## Tests

Server, from `server/`; the identity library `authkit/` ([ADR 0027](docs/en/adr/0027-identity-library.md)) is a Go module of its own with the same `generate`, `test`, `lint`, `vuln` and `check` targets:

| Command | Effect |
| --- | --- |
| `make test` | Tests with the data race detector, including the OpenAPI contract conformance test |
| `make lint` | golangci-lint (rules in the `.golangci.yml` of the module) |
| `make vuln` | govulncheck: known vulnerabilities in dependencies |
| `make generate` | Regenerates the code from `api/openapi.yaml`, the gRPC contracts of `proto/` and the SQL queries (sqlc) |
| `make check` | Lint, tests, vulnerabilities and generated-code check |

Web client, from the repository root, after `pnpm install`:

| Command | Effect |
| --- | --- |
| `pnpm --filter web dev` | Development server with hot reload; calls to `/api` go to Traefik (`docker compose up` must be running) |
| `pnpm --filter web check` | Type check, lint and tests: what the CI runs (`make check` includes it) |
| `pnpm --filter web lint` | Biome: recommended rules, accessibility, no injected HTML, no `javascript:` links, no default export, no `any`, no untranslated text (rules in `biome.json` and `web/biome/`) |
| `pnpm --filter web format` | Applies Biome's formatting and safe fixes |
| `pnpm --filter web test` | Vitest and Testing Library tests (`test:watch` reruns them on every change) |
| `pnpm --filter web e2e` | Opens the main pages in Chromium, in English and in French, and checks them with axe, against a simulated API; once before: `pnpm --filter web exec playwright install chromium --only-shell` |
| `pnpm --filter web build` | Type check, then production build in `web/dist/`: the application in `app/`, the public pages in `site/` |
| `pnpm --filter web preview` | Serves the production build locally |

Shared UI rules for the web and mobile clients (tokens, contrasts, components): [`docs/en/ui/design-system.md`](docs/en/ui/design-system.md).

CI runs on every pull request and runs the checks of the areas that changed, plus a secret scan; `CI gate` sums them up. See [docs/en/ci.md](docs/en/ci.md).

From the repository root, `make dev` starts the stack, `make check` runs every check, `make test` the tests and `make gen` the code generation. `make prompt-compare A=v1 B=v2` measures two versions of a prompt on the same messages ([`prompts/`](prompts/README.md)).

## Public API

The server serves an **OpenAPI** description of its HTTP API, with a browsable interface. It also exposes the description of the available services, Actions and REActions, which the clients read so that nothing is hard-coded.

| Resource | URL |
| --- | --- |
| OpenAPI description | http://localhost:8080/api/openapi.yaml (source: [`server/api/openapi.yaml`](server/api/openapi.yaml)) |
| Browsable API interface (Scalar) | http://localhost:8080/api/docs |
| State of the server and its services | http://localhost:8080/api/health |
| Share image of the site | http://localhost:8080/og/default.png?lang=en (public, PNG for link previews; [ADR 0029](docs/en/adr/0029-share-images.md)) |
| Share image of a template | http://localhost:8080/og/templates/tell-everyone.png?lang=en (public) |
| Service description (`about.json`) | http://localhost:8080/api/about.json (public, with an `ETag`; lists AI, Discord, GitHub, Google, Microsoft, Spotify, Text and Twitch) |

Errors follow the `application/problem+json` format (RFC 9457), and every response carries an `X-Request-ID` header that makes it possible to find the request in the logs ([ADR 0012](docs/en/adr/0012-api-http-openapi-scalar.md)).

The contract describes every route, and all are implemented: `/api/health`, the catalogue (`/api/about.json`), registration (`/api/v1/auth/register`), email confirmation (`/api/v1/auth/confirm`), login (`/api/v1/auth/login`), logout (`/api/v1/auth/logout`), the current user (`/api/v1/auth/me`), the re-authentication asked before sensitive account actions (`/api/v1/auth/reauthenticate`), the reset of a [forgotten password](docs/en/password-reset.md) (`/api/v1/auth/password-resets` and `/confirm`), the [second factor](docs/en/second-factor.md) (`/api/v1/auth/factors`: list, authenticator application, passkeys, recovery codes; once enabled, signing in asks for it on `/api/v1/auth/login/second-step`; a staff account enrolls it at its first sign-in on `/api/v1/auth/login/enrolment/totp`), the connection of services (`GET` and `POST /api/v1/connections`, `GET` and `DELETE /api/v1/connections/{connectionId}`, `/api/v1/oauth/callback`, `POST /api/v1/oauth/finish` for the mobile app), the choices of a parameter (`GET /api/v1/services/{serviceId}/options`), the workflows (`/api/v1/workflows`: create, list, read, update, enable or disable, delete), their run history (`/api/v1/workflows/{workflowId}/runs`, where a `POST` runs it on demand, `/api/v1/runs`, `/api/v1/runs/counts`, `/api/v1/runs/{runId}`), the failed runs kept to be inspected (`/api/v1/dead-letters`, `/api/v1/dead-letters/{deadLetterId}`), their replay (`POST /api/v1/runs/{runId}/replay`, `POST /api/v1/dead-letters/{deadLetterId}/replay`) and the activity over a period (`/api/v1/stats`); every route that needs a session answers `401` without one. The gateway checks every request against the contract before a service sees it: a request that cannot be read, or a parameter out of bounds, is a `400`, and a body that breaks its schema is a `422` with one entry per invalid field.

To create an account on a running stack, open http://localhost:8080/register, or call the API:

```bash
curl -i http://localhost:8080/api/v1/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.org","password":"a long enough password"}'
```

The confirmation email arrives in Mailpit (http://localhost:8025). Open its link and enter the password on the page, or copy the value after `#token=` and send it with that password:

```bash
curl -i http://localhost:8080/api/v1/auth/confirm -H 'Content-Type: application/json' -d '{"token":"<token>","password":"a long enough password"}'
```

Then log in. Repeated attempts are refused with `429` and a `Retry-After` header: after 5 failed logins for one account from one address, or 20 from one address, within 15 minutes; after 50 failed logins for one account from all addresses within an hour; after 3 registrations from one address or for one email address within an hour; after 10 confirmations of one link, or 20 from one address, within 15 minutes. The limits are the `GATEWAY_*_LIMIT` and `GATEWAY_*_WINDOW` variables of [`server/cmd/gateway/.env.example`](server/cmd/gateway/.env.example). With `"session":"bearer"` the answer holds a `token`, to send back in `Authorization: Bearer`; with `"session":"cookie"` it is set in an `HttpOnly` cookie instead. Each use extends a session: it ends after 30 days without use, and at the latest 90 days after the login.

```bash
curl -i http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.org","password":"a long enough password","session":"bearer"}'
curl -i http://localhost:8080/api/v1/auth/me -H 'Authorization: Bearer <token>'
curl -i -X POST http://localhost:8080/api/v1/auth/logout -H 'Authorization: Bearer <token>'
```

A service is connected from a browser that holds the session cookie: `POST /api/v1/connections` with `{"serviceId":"<id>"}` answers the `authorizationUrl` to open, and the provider sends the browser back to `/api/v1/oauth/callback`. The registered providers are [Discord](docs/en/providers/discord.md), [GitHub](docs/en/providers/github.md), [Google](docs/en/providers/google.md), [Microsoft](docs/en/providers/microsoft.md), [Spotify](docs/en/providers/spotify.md) and [Twitch](docs/en/providers/twitch.md). Each one needs its client id and secret in `server/cmd/connector/.env`, and the redirect URI `CONNECTOR_OAUTH_REDIRECT_URL` registered on its side. [Text](docs/en/providers/text.md) needs no account: it composes a text for the next steps, and does not count towards the number of services because it reaches no third party.

[AI](docs/en/providers/ai.md) needs no account: it sorts a text with a versioned prompt of [`prompts/`](prompts/README.md). Its only model is deterministic, so it calls nothing outside.

The [MVP demo](docs/en/demo/mvp-demo.md) walks through a whole workflow: a GitHub issue, a condition and two reactions.

## Documentation

The documentation is in `docs/en/`, the reference, and `docs/fr/`, its French translation; [`docs/en/README.md`](docs/en/README.md) lists the pages:

| Section | Content |
| --- | --- |
| [`docs/en/architecture/`](docs/en/architecture/README.md) | Architecture overview (English, with a French translation) |
| [`docs/en/adr/`](docs/en/adr/README.md) | Architecture decision log |
| [`docs/en/server/`](docs/en/server/choix-techno-serveur.md), [`web/`](docs/en/web/choix-techno-web.md), [`mobile/`](docs/en/mobile/choix-techno-mobile.md), [`persistence/`](docs/en/persistence/choix-techno-persistance.md) | Technology comparisons |
| [`docs/en/deployment.md`](docs/en/deployment.md) | Staging and production on a server: preparation, deployment, rollback (English) |
| [`docs/en/authkit.md`](docs/en/authkit.md) | Developer guide of the identity library: wiring and use |
| [`docs/en/platform-roles.md`](docs/en/platform-roles.md) | Platform roles, permission matrix and the command that sets the owner |
| [`docs/en/password-reset.md`](docs/en/password-reset.md) | Forgotten password: the reset link, what it closes and keeps |
| [`docs/en/second-factor.md`](docs/en/second-factor.md) | Authenticator application, passkeys, recovery codes and the sign-in in two steps |
| [`docs/en/backups.md`](docs/en/backups.md) | Database backups: schedule, worst-case loss, restore (English) |
| [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md) | Add a service, an Action, a REAction or a node type |

More sections will be added as the project goes on:

- workflow model and failure semantics;
- persistence model;
- additional features and security evidence;
- accessibility audit report;
- post-mortem.

## Contributing

The course of a contribution is described in [`CONTRIBUTING.md`](CONTRIBUTING.md): issue → branch → pull request → review → merge. To extend the product (new service, new node), see [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md). Participants undertake to respect the [code of conduct](CODE_OF_CONDUCT.md). Notable changes are listed in the [`CHANGELOG.md`](CHANGELOG.md).

## Usage de l'IA

Conformément à la charte IONIS sur l'usage de l'IA, nous déclarons les outils d'intelligence artificielle utilisés dans ce projet et leur usage. Cette liste est mise à jour dans la pull request qui introduit un nouvel usage.

| Outil | Utilisé pour | Non utilisé pour |
| --- | --- | --- |
| Claude Code (Anthropic) | Rédaction de la documentation et des modèles du dépôt, configuration de l'outillage, rédaction et organisation des issues, écriture des PoC et du script de comparaison mobile. MVP (10-11 December): drafting of the code contract, zone conventions, code owners and ADR 0010, ticket plan and its creation, sprint, ticket and pull request skills. MVP: monorepo layout, drafting of the architecture overview and ADR 0014. MVP: Compose base stack, shared service runner and CI repository guard (#55). Drafting of the MVP plan update. MVP: drafting of the `connector` gRPC contract (#82). MVP: drafting of the login and session code and its tests (#80). MVP: drafting of the request validation of the gateway and its tests (#77). MVP: drafting of the `connector` schema, token encryption and their tests (#75). MVP: drafting of the session check, the signed internal token and their tests (#86). MVP: drafting of the provider manifests, the catalogue, `/about.json`, their tests and ADR 0015 (#84). MVP: drafting of the mobile client scaffold (Expo Router, i18n, Biome, Jest, tests) and Android emulator setup (#56). Jalon Plan : spikes web (React, Vue, Svelte, Next.js) et persistance avec leurs mesures, fiches des features, scénarios, ADR 0003 à 0006 et découpage en tâches (relecture en PR par un membre du groupe). Jalon MVP : rédaction des issues du client web, mise à jour de l'ADR 0005 après la décision du groupe et de la skill `/issue` ; initialisation du client web `web/` (#30) : code, configuration, tests, image Docker et CI, proposés étape par étape et validés par un membre avant chaque commit. Web client rework to the code contract (pnpm workspace, Biome, TypeScript 7, React Aria, design tokens, CSP) and drafting of the shared UI guide `docs/en/ui/design-system.md`, each step validated by a member before its commit. Web login and registration forms, their components, error messages and tests, then the account pages, the session and the logout (#31), each step validated by a member before its commit. Web service catalogue page, connection of a service and their tests (#32, #24). Web workflow builder: step list, parameter forms, condition, saving, reference picker and their tests (#74, #76, #78, #79, #81). Web workflow list, run history and their tests (#35). Web header and its tests (#194). Web accessibility and language checks with Playwright and axe, and their CI job (#83). AREA UI library (`packages/ui`, `packages/ui-tokens`): tokens, components, stories, tests, documentation pages and their loading in the web client, proposed in pull requests for review by a member | Commits et push sans l'accord d'un membre du groupe ; choix de la sélection des features et des fournisseurs (décidés par le groupe) |

Ce qui est produit avec l'aide de l'IA suit exactement les mêmes règles que le reste du projet : relecture en pull request par un autre membre, tests, propreté et sécurité. Les membres du groupe restent auteurs et responsables de chaque commit, et chacun défend lui-même les décisions auxquelles il a contribué.

## Licence

The code is distributed under the [MIT licence](LICENSE).
