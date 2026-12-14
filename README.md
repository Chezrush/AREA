# _Nom du produit à définir_

Une suite d'automatisation qui relie les services en ligne que vous utilisez déjà. Quand un événement se produit dans un service (un mail reçu, un fichier ajouté, une issue ouverte), le produit le détecte et déclenche automatiquement une ou plusieurs actions dans d'autres services.

Le produit se compose de trois parties :

- un **serveur d'application**, qui porte toute la logique : comptes, services, workflows et hooks ;
- un **client web**, pour s'abonner aux services et construire ses workflows ;
- un **client mobile Android**, pour suivre ses workflows, les activer ou les désactiver et voir ce qu'ils ont fait.

## Sommaire

- [Vocabulaire](#vocabulaire)
- [Prérequis](#prérequis)
- [Installation et lancement](#installation-et-lancement)
- [Tests](#tests)
- [API publique](#api-publique)
- [Documentation](#documentation)
- [Contribuer](#contribuer)
- [Usage de l'IA](#usage-de-lia)
- [Licence](#licence)

## Vocabulaire

| Terme | Sens |
| --- | --- |
| Service | Une plateforme tierce à laquelle l'utilisateur s'abonne (messagerie, stockage, forge logicielle…) |
| Action | Un événement détecté dans un service ; c'est le déclencheur d'un workflow |
| REAction | Une tâche réalisée par le produit dans un service, en réponse à une Action |
| Hook | Le mécanisme qui détecte les Actions, sans qu'aucun client soit ouvert |
| Workflow | Une chaîne de nœuds : un déclencheur, une ou plusieurs réactions, et au plus une condition à deux branches |
| AREA | Le plus petit workflow possible : une Action reliée à une REAction |

## Prérequis

- [Docker](https://docs.docker.com/get-docker/) et Docker Compose v2.24 ou plus : tout le produit se construit et se lance avec Docker Compose.
- `make`, pour les commandes du serveur. Go n'est pas nécessaire : les commandes tournent dans des conteneurs.
- Node.js 26 and pnpm 12, pinned in `.mise.toml` (`mise install`): only to develop the web client outside Docker.

## Installation et lancement

```bash
cp .env.example .env          # Compose variables (ports, PostgreSQL, one password per service, token keys)
docker compose up --build     # ou : docker compose watch, qui reconstruit un service quand son code change
```

Chaque service du serveur a ses propres variables, avec des valeurs par défaut adaptées à Compose. Pour les surcharger, copier `server/cmd/<service>/.env.example` en `server/cmd/<service>/.env`. The web client has its own in `web/.env.example`, only needed to develop it outside Docker.

Pour lancer aussi l'observabilité (Grafana et GlitchTip), mettre `OTEL_EXPORTER_OTLP_ENDPOINT=http://lgtm:4318` dans `.env`, puis :

```bash
docker compose --profile observability up --build
```

| Élément | Où le trouver |
| --- | --- |
| Serveur d'application (API) | http://localhost:8080/api |
| Client web | http://localhost:8080 |
| APK Android installable | `make apk` (with the stack running), then http://localhost:8080/download/area.apk |
| Tableau de bord Traefik | http://localhost:8081 |
| Mailpit (development mail) | http://localhost:8025 |
| Grafana (profil `observability`, admin / admin) | http://localhost:3000 |
| GlitchTip (profil `observability`) | http://localhost:8000 |

L'architecture du serveur (gateway HTTP, microservices gRPC, Traefik, PostgreSQL, Redis) est décrite dans l'[ADR 0011](doc/adr/0011-architecture-microservices-grpc.md).

## Tests

Serveur, depuis `server/` :

| Commande | Effet |
| --- | --- |
| `make test` | Tests avec détecteur de data races, dont le test de conformité au contrat OpenAPI |
| `make lint` | golangci-lint (règles dans `server/.golangci.yml`) |
| `make vuln` | govulncheck : vulnérabilités connues des dépendances |
| `make generate` | Régénère le code depuis `api/openapi.yaml` (et depuis `proto/` dès qu'un contrat gRPC existe) |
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
| `pnpm --filter web build` | Type check, then production build in `web/dist/` |
| `pnpm --filter web preview` | Serves the production build locally |

Shared UI rules for the web and mobile clients (tokens, contrasts, components): [`doc/ui/design-system.md`](doc/ui/design-system.md).

CI runs on every pull request and runs the checks of the areas that changed, plus a secret scan; `CI gate` sums them up. See [doc/ci.md](doc/ci.md).

From the repository root, `make dev` starts the stack, `make check` runs every check, `make test` the tests and `make gen` the code generation.

## API publique

Le serveur sert une description **OpenAPI** de son API HTTP, avec une interface navigable. Il expose aussi la description des services, Actions et REActions disponibles, que les clients lisent pour ne rien coder en dur.

| Ressource | URL |
| --- | --- |
| Description OpenAPI | http://localhost:8080/api/openapi.yaml (source : [`server/api/openapi.yaml`](server/api/openapi.yaml)) |
| Interface navigable de l'API (Scalar) | http://localhost:8080/api/docs |
| État du serveur et de ses services | http://localhost:8080/api/health |
| Description des services (`about.json`) | http://localhost:8080/api/about.json (public, with an `ETag`; lists Discord, GitHub and Spotify) |

Les erreurs suivent le format `application/problem+json` (RFC 9457), et chaque réponse porte un en-tête `X-Request-ID` qui permet de retrouver la requête dans les journaux ([ADR 0012](doc/adr/0012-api-http-openapi-scalar.md)).

The contract describes every MVP route: accounts, service connections, catalogue, workflows and runs. Implemented today: `/api/health`, the catalogue (`/api/about.json`), registration (`/api/v1/auth/register`), email confirmation (`/api/v1/auth/confirm`), login (`/api/v1/auth/login`), logout (`/api/v1/auth/logout`), the current user (`/api/v1/auth/me`), the connection of services (`GET` and `POST /api/v1/connections`, `/api/v1/oauth/callback`), the workflows (`/api/v1/workflows`: create, list, read, update, enable or disable, delete) and their run history (`/api/v1/workflows/{workflowId}/runs`, `/api/v1/runs/{runId}`); every route that needs a session answers `401` without one, and the one route left, `DELETE /api/v1/connections/{connectionId}`, answers `501` with the code `server.not_implemented`. The gateway checks every request against the contract before a service sees it: a request that cannot be read, or a parameter out of bounds, is a `400`, and a body that breaks its schema is a `422` with one entry per invalid field.

To create an account on a running stack, open http://localhost:8080/register, or call the API:

```bash
curl -i http://localhost:8080/api/v1/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.org","password":"a long enough password"}'
```

The confirmation email arrives in Mailpit (http://localhost:8025). Open its link and confirm on the page, or copy the value after `#token=` and send it:

```bash
curl -i http://localhost:8080/api/v1/auth/confirm -H 'Content-Type: application/json' -d '{"token":"<token>"}'
```

Then log in. Repeated attempts are refused with `429` and a `Retry-After` header: after 5 failed logins for one account from one address, or 20 from one address, within 15 minutes; after 50 failed logins for one account from all addresses within an hour; after 3 registrations from one address or for one email address within an hour. The limits are the `GATEWAY_*_LIMIT` and `GATEWAY_*_WINDOW` variables of [`server/cmd/gateway/.env.example`](server/cmd/gateway/.env.example). With `"session":"bearer"` the answer holds a `token`, to send back in `Authorization: Bearer`; with `"session":"cookie"` it is set in an `HttpOnly` cookie instead. A session lasts seven days.

```bash
curl -i http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.org","password":"a long enough password","session":"bearer"}'
curl -i http://localhost:8080/api/v1/auth/me -H 'Authorization: Bearer <token>'
curl -i -X POST http://localhost:8080/api/v1/auth/logout -H 'Authorization: Bearer <token>'
```

A service is connected from a browser that holds the session cookie: `POST /api/v1/connections` with `{"serviceId":"<id>"}` answers the `authorizationUrl` to open, and the provider sends the browser back to `/api/v1/oauth/callback`. The registered providers are [Discord](doc/providers/discord.md), [GitHub](doc/providers/github.md), [Google](doc/providers/google.md) and [Spotify](doc/providers/spotify.md). Each one needs its client id and secret in `server/cmd/connector/.env`, and the redirect URI `CONNECTOR_OAUTH_REDIRECT_URL` registered on its side.

The [MVP demo](doc/demo/mvp-demo.md) walks through a whole workflow: a GitHub issue, a condition and two reactions.

## Documentation

Toute la documentation est en français. Elle sera rangée dans `docs/` au fil du projet :

| Rubrique | Contenu |
| --- | --- |
| [`doc/architecture/`](doc/architecture/README.md) | Architecture overview (English, with a French translation) |
| [`doc/adr/`](doc/adr/README.md) | Journal des décisions d'architecture |
| [`doc/deployment.md`](doc/deployment.md) | Staging and production on a server: preparation, deployment, rollback (English) |
| [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md) | Ajouter un service, une Action, une REAction ou un type de nœud |

D'autres rubriques s'ajouteront au fil du projet :

- comparatifs de technologies ;
- modèle de workflow et sémantique d'échec ;
- modèle de persistance ;
- fonctionnalités additionnelles et preuves de sécurité ;
- rapport d'audit d'accessibilité ;
- post-mortem.

## Contribuer

Le déroulé d'une contribution est décrit dans [`CONTRIBUTING.md`](CONTRIBUTING.md) : issue → branche → pull request → relecture → merge. Pour étendre le produit (nouveau service, nouveau nœud), voir [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md). Les participants s'engagent à respecter le [code de conduite](CODE_OF_CONDUCT.md). Les changements notables sont listés dans le [`CHANGELOG.md`](CHANGELOG.md).

## Usage de l'IA

Conformément à la charte IONIS sur l'usage de l'IA, nous déclarons les outils d'intelligence artificielle utilisés dans ce projet et leur usage. Cette liste est mise à jour dans la pull request qui introduit un nouvel usage.

| Outil | Utilisé pour | Non utilisé pour |
| --- | --- | --- |
| Claude Code (Anthropic) | Rédaction de la documentation et des modèles du dépôt, configuration de l'outillage, rédaction et organisation des issues, écriture des PoC et du script de comparaison mobile. MVP (10-11 December): drafting of the code contract, zone conventions, code owners and ADR 0010, ticket plan and its creation, sprint, ticket and pull request skills. MVP: monorepo layout, drafting of the architecture overview and ADR 0014. MVP: Compose base stack, shared service runner and CI repository guard (#55). Drafting of the MVP plan update. MVP: drafting of the `connector` gRPC contract (#82). MVP: drafting of the login and session code and its tests (#80). MVP: drafting of the request validation of the gateway and its tests (#77). MVP: drafting of the `connector` schema, token encryption and their tests (#75). MVP: drafting of the session check, the signed internal token and their tests (#86). MVP: drafting of the provider manifests, the catalogue, `/about.json`, their tests and ADR 0015 (#84). MVP: drafting of the mobile client scaffold (Expo Router, i18n, Biome, Jest, tests) and Android emulator setup (#56). Jalon Plan : spikes web (React, Vue, Svelte, Next.js) et persistance avec leurs mesures, fiches des features, scénarios, ADR 0003 à 0006 et découpage en tâches (relecture en PR par un membre du groupe). Jalon MVP : rédaction des issues du client web, mise à jour de l'ADR 0005 après la décision du groupe et de la skill `/issue` ; initialisation du client web `web/` (#30) : code, configuration, tests, image Docker et CI, proposés étape par étape et validés par un membre avant chaque commit. Web client rework to the code contract (pnpm workspace, Biome, TypeScript 7, React Aria, design tokens, CSP) and drafting of the shared UI guide `doc/ui/design-system.md`, each step validated by a member before its commit. Web login and registration forms, their components, error messages and tests, then the account pages, the session and the logout (#31), each step validated by a member before its commit. Web service catalogue page, connection of a service and their tests (#32, #24). Web workflow builder: step list, parameter forms, condition, saving, reference picker and their tests (#74, #76, #78, #79, #81). Web workflow list, run history and their tests (#35). Web header and its tests (#194). Web accessibility and language checks with Playwright and axe, and their CI job (#83) | Commits et push sans l'accord d'un membre du groupe ; choix de la sélection des features et des fournisseurs (décidés par le groupe) |

Ce qui est produit avec l'aide de l'IA suit exactement les mêmes règles que le reste du projet : relecture en pull request par un autre membre, tests, propreté et sécurité. Les membres du groupe restent auteurs et responsables de chaque commit, et chacun défend lui-même les décisions auxquelles il a contribué.

## Licence

Le code est distribué sous [licence MIT](LICENSE).
