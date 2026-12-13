# Journal des modifications

Tous les changements notables du projet sont consignés dans ce fichier.

Le format suit [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/), et le projet respecte le [versionnage sémantique](https://semver.org/lang/fr/).

## [Non publié]

### Ajouté

- Shared platform packages (#69): `apperr`, the one table that maps each stable error code to a gRPC status and an HTTP `problem+json` response (the gateway and the engine now use it), and `clock`, the injected time source. Every platform package has unit tests.
- Log lines of a request carry `trace_id` and `span_id` even without an OpenTelemetry collector, as in the default Compose stack.
- `connector` gRPC contract (#82, `area.connector.v1`): catalogue, `Poll`, `Execute` with an idempotency key, webhook and subscription methods (not implemented at the MVP), and the error codes with which of them are transient. The API contract names the error codes a failed run can carry.
- Event ingestion with deduplication (#65): one transaction stores each new event, creates its run and enqueues its first step; a replayed event is a duplicate and creates nothing. Served by the `RecordEvents` gRPC method. SQL goes through sqlc (`make sqlc`, checked by the `generated` CI job).
- Engine gRPC contract `area.engine.v1` (#59): `SetHook` (replayable desired state of a workflow's hook, ordered by `revision`), `RecordEvents`, `ListRuns`, `GetRun`; generated code in `server/gen/`. Code contract 1.2.0 lists `internal/platform/template`.
- Engine `worker` mode on River (#54): concurrency set by `ENGINE_WORKER_CONCURRENCY` and shown in the startup log, `ENGINE_JOB_MAX_ATTEMPTS`; services can now run background work next to their gRPC server (`service.Spec.Setup`).
- Engine schema (#60): `hooks`, `hook_events` (one row per occurrence, unique per hook), `runs` and `run_steps`, River tables as goose migrations, applied by `engine migrate`; a trigger refuses any change to a finished run.
- MVP OpenAPI contract (#57): accounts and sessions, service connections, `/about.json`, workflows and runs, with every error response, cursor pagination and `Idempotency-Key`. The gateway declares every route; those without an implementation answer a documented `501 server.not_implemented`.
- Protobuf toolchain (#58): the `generated` CI job now runs the buf lint and generation and fails when committed `gen/` output is stale or missing; the contract directory layout is `server/proto/area/<service>/v1/` (buf `PACKAGE_DIRECTORY_MATCH`), aligned in the code contract, ADR 0011 and the contributor guide.
- River queue adapter with transactional, unique and scheduled jobs, and graceful worker shutdown with cancellation after a timeout.
- Work queue interface (`internal/platform/queue`): enqueue inside the caller's transaction, uniqueness by job kind and arguments, delay, attempt bound and permanent failure; in-memory implementation for tests; River imports confined to the queue packages by `depguard`.
- Shared template parser and renderer for trigger and node references, with deterministic syntax and missing-value errors.
- Compose base stack (#55): one PostgreSQL role and schema per service (`db-init`), one-shot `<service>-migrate` jobs (goose), `connector`, `workflow` and the three `engine` modes with healthchecks, Mailpit, and the `/hooks` route. `.env` needs four new `*_DB_PASSWORD` variables (see `.env.example`).
- Shared entry point of the internal services (`internal/platform/service`): `migrate` command, `-healthcheck`, modes and graceful shutdown.
- Architecture overview (`doc/architecture/`, English with a French translation): services, run life cycle, failure semantics and persistence model, built and planned parts told apart.
- ADR 0014: final technology stack.
- Monorepo layout: root `Makefile` (`dev`, `check`, `test`, `gen`), pinned tool versions (`.mise.toml`), `.editorconfig` and the pnpm workspace.
- Pull request template aligned with the Definition of Done of the code contract.
- Project tooling to run a sprint, create tickets and prepare pull requests, with a script that checks a branch before the pull request is opened.
- Code contract v1.1.0 in English (`doc/CODE_CONTRACT.md`) and French (`doc/CODE_CONTRACT.fr.md`), plus a `CONVENTIONS.md` per zone.
- `.github/CODEOWNERS`: every path has at least two owners, so no author is the only person able to approve their own pull request.
- ADR 0010 (work queue: River on PostgreSQL, behind `internal/platform/queue`), which replaces Asynq on Redis.
- **Socle du serveur** (ADR 0011, 0012, 0013, au statut Proposé) : module Go `server/` avec une **gateway HTTP** (net/http, `GET /health` qui agrège la santé des services internes en gRPC, `GET /openapi.yaml`, documentation **Scalar** sur `GET /docs`) et un premier microservice gRPC **identity** (service de santé standard). Contrat OpenAPI écrit d'abord, code généré par oapi-codegen, test de conformité, erreurs RFC 9457, `X-Request-ID` propagé jusqu'aux services. Un `.env.example` par service.
- **Docker Compose** (`compose.yaml`) : Traefik (point d'entrée unique, `/api` → gateway), gateway, identity, PostgreSQL 18, Redis ; profil `observability` avec Grafana LGTM (OpenTelemetry → Prometheus, Loki, Tempo) et GlitchTip ; `docker compose watch` pour le développement.
- **CI du serveur** (`.github/workflows/server.yml`) : golangci-lint, `go test -race` avec le test de contrat, vérification du code généré, govulncheck, construction des images.
- **Suivi des tickets en epics → user stories → tâches** : taxonomie commune (labels `type:epic`, `type:story`, `catalogue:*`, `bloqué`, échéances des milestones, champs du Project), modèle d'issue `epic.yml`, modèle `fonctionnalite.yml` converti en user story, skill `tickets` (instantané local de l'état des tickets, propositions de changement de statut, création d'epics) et confirmation obligatoire de chaque commande `gh` qui écrit.
- **Jalon Plan** (`doc/plan/README.md`, point d'entrée) : sélection des features décidée par le groupe (18 points, D ≥ 8 : SEC-AUTH, SEC-GDPR, ENG-ASYNC, ENG-RETRY, AI-PROMPT, AI-REVIEW, SYS-K8S, SYS-OBS) avec responsables et fiches (`doc/plan/selection-features.md`, `doc/plan/features/`), fournisseurs retenus (Google, Discord, Spotify, GitHub, Twitch, Microsoft), une question d'architecture par membre, 14 scénarios d'attributs qualité et 6 scénarios de compromis, méthode et outils (Kanban), découpage du projet en tâches jusqu'au 17/01/2027 (`doc/plan/taches.md`, `taches.csv`).
- Comparatif du **client web** avec spikes mesurés React, Vue, Svelte et Next.js (`doc/web/`, serveur factice commun `doc/web/spikes/mock-server/`).
- Comparatif de la **persistance** et spike PostgreSQL (déduplication des hooks, jetons chiffrés, contraintes de structure) dans `doc/persistence/`.
- Compléments au comparatif serveur : vérification des chiffres et matrice pondérée (`doc/server/complements-plan.md`).
- ADR 0003 (moteur de workflows et états de run), 0004 (persistance), 0005 (client web) et 0006 (hooks, révision prévue pour la file de travail d'ENG-ASYNC), au statut Proposé.
- Comparatif de la technologie du **client mobile** (Expo, React Native, SwiftUI) : document `doc/mobile/choix-techno-mobile.md`, **PoC du même écran dans les trois stacks** et script de comparaison léger dans `doc/mobile/benchmark/`, et **ADR 0002** proposant **Expo**.
- Comparatif de la technologie **serveur (back-end)** : document `doc/server/choix-techno-serveur.md` et **benchmark reproductible** 4 langages (Go/Rust/Python/TypeScript, TF-IDF + similarité cosinus) dans `doc/server/benchmark/` (Docker + k6).
- Comparatif **sécurité** des quatre candidats serveur (§ 7 du comparatif) et **ADR 0001** actant le choix de **Go** (`doc/adr/`).
- Import de l'historique du dépôt Epitech d'origine (`.gitignore`, PDF du sujet, modèle de pull request) dans `Chezrush/AREA`, devenu le dépôt de travail (#4).
- Outils de travail pour Claude Code : consignes du projet (`CLAUDE.md`), skills `/issue`, `verif-jalon` et `a11y-area`, hook qui bloque les push sur `main` et les push forcés (#1).
- Organisation du suivi : labels `type:*` et `area:*`, milestones `Plan`, `MVP` et `Final Product`, modèles d'issue et de pull request (#2).
- Fichiers de base du dépôt : `README.md`, `HOWTOCONTRIBUTE.md` (squelette), `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `CHANGELOG.md`, `LICENSE` (MIT), `.env.example` (#3).

### Modifié

- **Breaking** for the public API (#57): JSON fields are camelCase (`latency_ms` → `latencyMs`, `request_id` → `requestId`), every problem carries a stable `code`, and the contract and its `detail` messages are in English.
- `prepare-pr` skill: always gives the command that copies the pull request description to the clipboard.
- CI and mirror jobs run in `Chezrush/AREA` only: they are skipped in the Epitech mirror.
- Updated MVP plan and analysis of changes (`doc/plan/mvp-update.md`).
- Working rule: a pull request never exceeds 1000 changed lines, tests and documentation excluded.
- Working rules: single-line Conventional Commits, squash and merge only, English for everything new, board checked before starting a task.
- `git commit` and `git push` stay blocked by default for automated tools, now through the git guard hook, with a per-machine opt-in that asks for confirmation.
- ADR 0011 is partially superseded by ADR 0010 (work queue only); the rest of the ADR stands.
- Asynq mentions removed from `.env.example` and `compose.yaml`: Redis holds caches and rate-limit counters only (ADR 0010).
- **ADR 0005 accepté** (#29) : client web React + Vite en SPA, décidé par le groupe le 2026-12-08 ; Next.js écarté pour ce projet, raisons dans l'ADR et dans le scénario de compromis TC-06.
- Suivi : le GitHub Project de référence est **Area Main** (n° 19, `Chezrush`) dans `CLAUDE.md`, `CONTRIBUTING.md`, la méthode et les skills `/issue` et `verif-jalon` ; la skill `/issue` reprend les champs du Project (statut, priorité, taille, estimation, dates), les labels `type:epic` et `type:story` et le rattachement en sous-issues (#29).
- Langues : code, messages de commit et pull requests en anglais, documentation et issues en français (`CLAUDE.md`).
- Chemin des ADR corrigé en `doc/adr/` (README, `CLAUDE.md`, `CONTRIBUTING.md`, modèle de PR).
- `CLAUDE.md` : 4 membres (M = 4) et seuils associés, stack, features retenues, prochain jalon MVP, dossier `doc/`.
- `README.md` : usage de Claude Code au jalon Plan déclaré dans la section IA.

### Corrigé

- A requested stop exits with status 0, also when it arrives before the gRPC server is serving or when the telemetry collector is unreachable; the final export now has its own 5 s budget, and the Compose `stop_grace_period` (20 s) covers the whole shutdown (#128).
- The `migrate` jobs are rebuilt and re-run by `docker compose watch`, so a migration added during development is applied without restarting the stack (#128).
- Traefik routes `/api` and `/api/...`, `/hooks` and `/hooks/...` only: `/hooksfoo` and `/apifoo` no longer reach the gateway (#128).
- `compose.yaml`: the comment on the gateway start-up order describes what really happens when `identity-migrate` fails (#128).

### Sécurité

- Upgrade `golang.org/x/net` to v0.64.0 to fix GO-2026-7051 (excessive CPU consumption in IDNA processing).
- `db-init` no longer passes the role passwords as `psql` arguments, where any user of the host could read them in the process list: they go through the environment and `\getenv` (#128).
