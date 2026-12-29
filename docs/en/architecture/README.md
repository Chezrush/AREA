# Architecture overview

French translation: [docs/fr/architecture/README.md](../../fr/architecture/README.md). This English file wins if they differ.

Every statement is marked **Built** (on `main`, can be demonstrated) or **Planned** (decided or
proposed, not written yet). Rules that bind the code are in the [code contract](../CODE_CONTRACT.md);
the reasons behind the choices are in the [ADRs](../adr/README.md); the technology stack is
summarised in [ADR 0014](../adr/0014-technology-stack.md).

## 1. The product in one paragraph

AREA is an automation server. A user connects third-party services and composes workflows: an Action
detected by a hook starts one or more REActions, with at most one condition. The server holds all the
business logic. The web and mobile clients only present data and send requests to the public API.

## 2. System view

```mermaid
flowchart TB
    web["Web (React SPA)"] -->|HTTPS| traefik
    mobile["Mobile (Expo)"] -->|HTTPS| traefik
    traefik["Traefik"] -->|"/api"| gateway["gateway (REST)"]
    traefik -->|"/"| static["web static files"]
    gateway -->|gRPC| identity
    gateway -->|gRPC| workflow
    gateway -->|gRPC| api["engine api"]
    gateway -->|gRPC| connector
    workflow -->|gRPC GetCatalog| connector
    workflow -->|gRPC SetHook| api
    scheduler["engine scheduler"]
    worker["engine worker"] -->|"gRPC Poll, Execute"| connector
    worker -->|gRPC GetVersion| workflow
    connector -->|HTTPS| providers["Third-party APIs"]
    identity --> db[("PostgreSQL: one schema and role per service")]
    workflow --> db
    api --> db
    scheduler --> db
    worker --> db
    connector --> db
    gateway --> redis[("Redis: caches and counters")]
```

Traefik, `gateway`, PostgreSQL, Redis, Mailpit and every internal service run, and every call of the
diagram is made. Redis holds only the rate-limit counters of the gateway today; no cache exists. The
table below says what each service does today.

## 3. Services and responsibilities

| Service | Responsibility | Data it owns | Status |
|---|---|---|---|
| `gateway` | Only public entry point: REST API, API reference, health, session check, signed internal token. No business logic | none | **Built**: health, API contract and reference, validation of every request against the contract, registration, email confirmation, login, logout and `me` (session in a `__Host-` cookie or a bearer token), re-authentication, second-factor routes, session check on every route that needs one, signed internal token; the catalogue (`/about.json`), the connection routes and the OAuth callback; the workflow routes; the run history routes. **Planned**: the `/hooks` endpoints |
| `identity` | Accounts, email confirmation, OIDC, sessions | `identity` schema | **Built**: registration, email confirmation, login and opaque sessions; OIDC is **Planned** |
| `workflow` | Workflows, immutable versions, structural validation on save | `workflow` schema | **Built**: create, update, read, list, enable, disable and delete workflows, one immutable version per save, checks on save (§ 4.1), and the hook of each change sent to `engine` (§ 4.2) |
| `engine` | One binary, three modes: `api` (runs and history), `scheduler` (due hooks), `worker` (steps) | `engine` schema, including the job queue | **Built**: `SetHook` stores hooks, `RecordEvents` stores events and creates runs (no service calls it yet), `ListRuns` and `GetRun` read the run history, the scheduler queues the polls of due hooks, the worker polls them and runs the steps. **Planned**: replaying a failed run |
| `connector` | Providers, delegated OAuth 2.0, encrypted tokens, catalogue, `Poll` and `Execute`, outbound filtering | `connector` schema | **Built**: gRPC health, catalogue, schema and token encryption, OAuth 2.0 connection flow (authorization code, PKCE), lazy token refresh, `Poll` and `Execute` with idempotency keys; four providers: Discord, GitHub, Google and Spotify. **Planned**: `IngestWebhook`, `Subscribe` and `Unsubscribe`, declared in the gRPC contract and not implemented |
| web client | Builder and management screens | none | **Built**, in English and French, served on `/`: registration, email confirmation, login, logout, the services page (catalogue and OAuth connection), a builder that creates a workflow, the workflow list with enable and disable, and the run history of a workflow. Editing and deleting a workflow from the web are not built |
| mobile client | Lists, enables, disables and shows history. Never builds workflows | none | **Built**, in English and French: server address, registration, login, logout, the workflow list with enable and disable, and the run history of a workflow |

Two rules hold for all services. A service never imports another service's package and never reads
another service's schema. Only `connector` talks to the providers and decrypts their tokens; `identity`
sends the confirmation and security emails through an SMTP relay (Mailpit in development, Resend in
production).

## 4. What happens today (Built)

1. Traefik listens on port 8080 (`HTTP_PORT`) and sends `/api/*` to the gateway, removing `/api`.
2. `GET /api/health` makes the gateway call, in parallel, the gRPC health service of `identity`,
   `connector`, `workflow`, `engine` (`api` mode), `engine-scheduler` and `engine-worker`. It answers
   `200` when every entry is `ok` and `503` otherwise, with one entry per service and one named
   `database`:
   - The whole check has one deadline, `GATEWAY_HEALTH_TIMEOUT` (800 ms by default, never above
     900 ms), so the answer comes within one second even when a dependency hangs.
   - The gateway has no database credentials. Each service pings PostgreSQL with its own role, on a
     connection kept for this, when it is asked about the gRPC health service name `database`.
     `database` fails when one serving service cannot reach it, or when no service can say.
   - The empty health service name, which the Docker health checks probe, does not depend on the
     database: an outage does not mark the containers unhealthy.
   - A failing entry carries a gRPC code or a health status, never an error message. The cause of a
     database failure is in the logs of the service.

   To see it fail: `docker compose stop postgres`, then `curl -i http://localhost:8080/api/health`.
3. `GET /api/openapi.yaml` serves the contract and `GET /api/docs` its browsable reference (Scalar), except in
   production, which answers `404` on both.
4. Every response carries `X-Request-ID`. Errors use `application/problem+json` (RFC 9457).
5. A test validates real responses against the contract, so the code cannot drift from it.
6. Traefik also sends `/hooks/*` to the gateway, path unchanged. No hook endpoint exists yet.
7. At start-up, `db-init` creates one PostgreSQL role and schema per service, then
   `<service> migrate` runs once with that role. `identity`, `connector`, `workflow` and `engine`
   create tables.

8. `POST /api/v1/auth/register` makes `identity` check the values, store the account with an argon2id
   password hash and a confirmation token, then send the link by SMTP (Mailpit in development). If the
   email cannot be sent, the account is removed and the request answers `503`.
9. `POST /api/v1/auth/confirm` takes the token and the password of the registration, so that a link
   alone cannot confirm an account somebody else created for the address. A wrong password leaves the
   link usable. A token works once and expires after `IDENTITY_CONFIRMATION_TTL` (24 h). Registering
   an address whose account was never confirmed replaces that account.
10. `engine api` serves `SetHook`: `workflow` sends the whole desired state of a workflow's hook with a
    revision, and an older or equal revision changes nothing. Enabling the hook again or changing its
    trigger clears the polling cursor and makes the next poll due within 30 seconds, not sooner, so that toggling a workflow cannot force polls. A hook never changes user.
11. `engine scheduler` claims the due hooks every `ENGINE_SCHEDULER_TICK` (`FOR UPDATE SKIP LOCKED`),
    moves their next poll one interval ahead and enqueues one unique poll job each, in one transaction
    that calls no third party. The worker handles these jobs (item 13).
12. `engine api` serves `ListRuns` and `GetRun` to a caller signed in through the gateway: the user's runs,
    newest first, paginated by a cursor on creation time and id, and one run with its steps. Another
    user's run is `NOT_FOUND`. The gateway serves both over HTTP, and reads from `workflow` the version
    number and the nodes that `engine` does not send.
13. `engine worker` polls a hook: it calls `Poll` on `connector` outside any transaction, then stores the
    new events, their runs and first steps with the next cursor in one transaction, unless the cursor moved
    meanwhile (it then polls again). The first poll only sets the baseline.
14. `engine worker` runs a step: it reads the run's graph from `workflow`, substitutes the references of
    a reaction and calls `Execute` on `connector` with the key `run_id:node_id`, outside any transaction.
    One transaction then stores the step and queues the next one, or finishes the run. A missing value or
    a permanent error fails the step and the run; a transient error is retried, and fails them on the
    last attempt.
15. `engine worker` decides a condition: it looks its one reference up, compares the value with the
    literal (`equals`, `contains`, `gt`, `lt` on finite numbers, `exists`) and follows the `true` or `false`
    edge. An empty branch ends the run `succeeded`; a missing value or a text compared as a number fails it.
16. A transient step error is retried by the engine itself, with no broker: the failed attempt is stored
    in `run_steps` (`retrying`, attempt number, cause), the run is `retrying`, and the next attempt is a new
    job scheduled after a growing delay (`ENGINE_STEP_MAX_ATTEMPTS`, `ENGINE_STEP_RETRY_DELAY`,
    `ENGINE_STEP_RETRY_FACTOR`, `ENGINE_STEP_RETRY_MAX_DELAY`), longer if the provider asked for it. Every
    attempt sends the same key `run_id:node_id`.
17. `engine api` serves the run metrics on `GET /metrics` in the Prometheus format
    (`ENGINE_METRICS_ADDR`): `area_runs_total{status}` and `area_run_duration_seconds{status}`, from the
    creation of the run to its end. They are read at scrape time from the recorded runs, through the views
    `stats_run_totals` and `stats_run_duration_buckets` (cached for `ENGINE_METRICS_CACHE_TTL`), so the
    history and the metrics cannot disagree and a restart loses nothing. Every replica of `engine api`
    serves the same totals, so a query over several takes the `max` across instances, never the `sum`.
    Purging runs would lower these counters, which Prometheus reads as a reset: nothing purges
    runs today. The same endpoint serves the queue, read from the job table: `area_queue_jobs{kind,state}`
    (completed jobs excluded; states `available`, `pending`, `running`, `scheduled`, `retry_scheduled`,
    `retryable`, `cancelled`, `discarded`) and `area_queue_oldest_available_age_seconds{kind}`. The failure
    rate is
    `rate(area_runs_total{status="failed"}[5m]) / ignoring(status) sum without(status) (rate(area_runs_total[5m]))`.
18. `GET /v1/stats?from=&to=&workflowId=` gives a user the same records over a period: runs by final
    status, failure rate (failed over finished runs), longest duration (`longestSeconds`, absent when no
    run finished), median and 95th percentile of the duration per
    day, and the ten workflows that failed most (ties by identifier). Days are UTC days and a run
    belongs to the day it was created. The period is the last 7 days by default and at most 90, else
    `422`. `engine` counts the runs of the caller only; `gateway` asks `workflow` for the names, and a
    deleted workflow stays in the ranking without one. Unlike the metrics, which count the runs of every
    user, this answer never holds another user's run. The web page `/activity` shows it.
19. A run can be followed across processes. A run gets a `trace_id` when it is created (`runs.trace_id`),
    and the W3C trace context travels in the metadata of each River job, so the steps belong to the same
    trace. The runs created by one poll or by one `RecordEvents` call share it. When a run finishes, the
    worker logs one `run finished` line with `run_id`, `status`, `duration` and `trace_id`.
20. `identity`, `connector`, `workflow` and `engine` publish aggregate views (`stats_*`) in their own schema,
    granted to the read-only role `grafana`, which reads no table: accounts (`users.last_login_at` is set at
    each login and feeds the count of the last 7 days), connections per provider and status, workflows,
    and runs. See [SYS-OBS](../features/sys-obs.md).

### 4.1 Checks on a workflow graph

**Built**: creating and updating a workflow run these checks, and so does the `Validate` method of
`workflow`, which stores nothing. They read the catalogue from `connector`.
Each violation gives a JSON Pointer in the HTTP body, a stable code and the node in cause; at most 20
are returned. The rules are in `server/internal/workflow/validation/`, with their tests.

| Rule | Code |
|---|---|
| Exactly one trigger | `workflow.no_trigger`, `workflow.second_trigger` |
| At least one reaction | `validation.required` |
| At most 100 nodes, trigger and condition included, and 256 KiB for the graph in its protobuf encoding; checked first and reported alone | `validation.too_long` |
| At most 50 references in one value | `validation.too_long` |
| Node ids are unique; `trigger` is the id of the trigger node and of no other | `workflow.invalid_node_id` (`validation.format` for a malformed id) |
| An edge joins two known nodes; one edge per node and branch; `true` or `false` out of a condition, `next` elsewhere; none into the trigger | `workflow.invalid_edge` |
| Branches never merge, no cycle, every node is reached from the trigger | `workflow.merge`, `workflow.cycle`, `workflow.unreachable_node` |
| At most one condition, so none nested; either branch may be empty | `workflow.second_condition` |
| The component is in the catalogue: an action for the trigger, a reaction otherwise | `workflow.unknown_component` |
| Parameters follow the schema of the component: required, declared, type, `enum`, lengths, bounds, `pattern`, and the formats `email`, `uri`, `uuid`, `date` and `date-time` | `workflow.invalid_param` |
| A reference names a key published by a node that always runs before; the trigger takes none; the value of a condition is exactly one reference | `workflow.invalid_reference`, `template.syntax` |
| `exists` takes no value to compare to, the other operators need one | `validation.required`, `validation.invalid` |
| No null character: PostgreSQL stores none | `validation.invalid` |

A string that holds a reference is only known at run time: its `enum`, lengths, `pattern` and format are
not checked on save. A numeric or boolean parameter takes no reference, since a reference gives text.

These sizes are limits of protection, not of the model: they bound what one workflow costs to the
engine shared by every user. A user also has at most `WORKFLOW_MAX_PER_USER` workflows (100 by default),
enabled or not: a creation beyond it is refused with `409 workflow.limit_reached`. Workflows saved
before these limits keep running; saving them again, even to rename them, must respect them. Each save adds a version of the
graph, and old versions are not pruned yet. `GET /v1/workflows` reads
graphs by batches of 25 and ends a page before 3 MiB, so a page may hold fewer items than `limit`.

### 4.2 Saving a workflow and telling the engine

**Built**. `workflow` owns the desired state of each hook. It first commits its own transaction, then
sends the whole state to `engine` with `SetHook` and a `revision` raised by every change, so a state
that arrives late is ignored. A new workflow is enabled. The call to `engine` keeps running when the
client hangs up, within `WORKFLOW_ENGINE_TIMEOUT`.

When `engine` cannot be told, the request fails with `503 server.unavailable` and what was saved
stays saved. Repeating the request sends the state again:

| Request | After a `503` | Repeating it |
|---|---|---|
| `POST /v1/workflows` | the workflow is stored | with the same `Idempotency-Key`, creates nothing and sends the hook; without a key, creates a second workflow |
| `PUT` | the new version is stored | adds one more version and sends the hook |
| `PATCH` | the new state is stored | sends the hook |
| `DELETE` | nothing is removed, the workflow is disabled | sends the hook, then removes the workflow |

**Limit**: nothing resends a state in the background. Until the request is repeated, `engine` keeps
watching the previous state, so a workflow shown as disabled can still run. A workflow is removed only
after `engine` accepted its disabled hook. Idempotency keys are kept without expiry: no purge exists yet.

## 5. Life of a run (Built)

From [ADR 0006](../adr/0006-hooks-detection-deduplication.md),
[ADR 0010](../adr/0010-work-queue-river.md) and
[ADR 0003](../adr/0003-modele-moteur-workflows.md).

1. The scheduler claims due hooks (`FOR UPDATE SKIP LOCKED`) and enqueues one unique poll job each.
2. A worker calls `Poll` on `connector`, outside any database transaction.
3. In **one** transaction it stores the new events (unique on hook and external event id), creates the
   run, advances the cursor and enqueues the first step. An occurrence seen twice creates no run.
4. Each job executes one step. The step result is stored before the next job is enqueued.
5. A condition node compares a published value with a literal using a closed list of operators, then
   follows its `true` or `false` branch. Branches never merge.
6. References such as `{{ trigger.subject }}` are replaced by plain string substitution. Nothing the
   user writes is ever evaluated.

Run states: `queued` → `running` → `succeeded`, `failed`, `rejected` or `expired`, with `suspended`
(waiting for a human review) and `retrying` in between. A finished run is immutable: a database
trigger refuses to change or delete it, and a second one refuses to add, change or delete a step of a
finished run. These triggers guard against application bugs, not against the role that owns the tables,
which could drop them ([ADR 0026](../adr/0026-persistence-as-built.md)). The schema accepts all eight states, but the engine only sets
`queued`, `running`, `retrying`, `succeeded` and `failed` today: `suspended`, `rejected` and `expired`
belong to the human review, which is **Planned**.

## 6. Failure semantics

| Failure | Behaviour | Status |
|---|---|---|
| An internal service is down | `/health` answers `503` and the gateway stays reachable | **Built** |
| The database is down or unreachable | `/health` answers `503` with `database` failing; the services stay up and reconnect when it returns | **Built** |
| A third party is slow or failing | Every call has a deadline; polls and steps run outside the HTTP request, so the API stays available. Polls and steps have separate queues and workers, so slow polls do not hold the steps | **Built** (`engine` poll and step jobs); an end-to-end test stops the worker while a step waits for its next attempt and new issues are opened, then starts it again: every run completes, each reaction once (`server/internal/e2e`) |
| A transient step error | Bounded retries with growing delays; a side effect is retried only if it is idempotent or carries the key `run_id:node_id` | **Built** (`engine` step job; the key is sent on every attempt) |
| Retries exhausted | The step and the run are `failed` with the cause and every attempt in their history; replaying them is **Planned** | **Built** in part |
| A worker stops mid-job | The job is delivered again: delivery is at least once, so every handler is idempotent. After a hard stop this takes about three minutes by default ([ADR 0010](../adr/0010-work-queue-river.md)) | **Built** (`engine` poll and step jobs); an end-to-end test stops the worker while a step waits for its next attempt and new issues are opened, then starts it again: every run completes, each reaction once (`server/internal/e2e`) |
| The same event received twice | Rejected by a unique constraint | **Built** (`engine` event ingestion) |
| A referenced value is missing | The step and the run fail with `template.missing_value` and no later reaction runs | **Built** as ADR 0003 proposes; the choice is still open, see § 10 |
| A value exceeds 256 KiB once its references are replaced | The step and the run fail with `template.too_large`, without a retry; the reaction is not called and no input is stored | **Built** |

## 7. Persistence model

One PostgreSQL 18 instance, one schema and one SQL role per service, no join across schemas. The
tables of all four schemas are **built**.

| Schema | Main tables |
|---|---|
| `identity` | `users`, `email_confirmations`, `sessions`, `login_challenges`, `enrolment_challenges`, `staff_roles`, `outbox_events`, job queue tables |
| `connector` | `connections`, `connection_tokens` (encrypted), `oauth_states`, `executions` |
| `workflow` | `workflows`, `workflow_versions` (never updated), `idempotency_keys` |
| `engine` | `hooks`, `hook_events`, `runs`, `run_steps`, job queue tables |

- Keys are UUIDv7 created by the application. Enumerations are `text` with a `CHECK`.
- Deletes are hard deletes, for GDPR: removing a user removes its confirmations and sessions. No
  endpoint deletes an account yet (**Planned**). Only an unconfirmed account is removed: when its
  confirmation email cannot be sent, or when its address is registered again.
- An identity event (second factor enabled, removed or reset, passkey added or removed, platform roles changed) is written to `outbox_events` in
  the transaction of the change, with its job in the queue of `identity`: a change that is rolled
  back emits nothing (**Built**: `authkit/events`; enabling and removing an authenticator application, and adding and removing a passkey, emit
  one, the other kinds have no emitter yet). One event per kind
  and key. The job sends the email and marks the event handled. It is tried
  `IDENTITY_EVENT_MAX_ATTEMPTS` times (15, about a day and a half); each failure is logged, the last
  one as an error. The event then stays unhandled and the job `discarded`: River deletes discarded
  jobs after 7 days and **nothing replays them**. Delivery is at least once: an email is sent again,
  with the same `Message-ID`, when the SMTP reply that accepts it is lost, or when the sending cannot
  be recorded (the process stops, or the database stays down through three tries). Removing an
  account removes its events.
- An account keeps a language (`users.locale`), taken from `Accept-Language` at registration: English
  or French, English when none matches and for older accounts. Event emails use it. The list is in
  `server/internal/platform/lang`; adding a language takes an entry there and its email templates, no
  migration.
- Email confirmation tokens and session tokens are stored as SHA-256 hashes only (**Built**): the
  columns hold 32 bytes. Sessions are those of
  `authkit/session` (**Built**). Each use extends a session: it ends after `IDENTITY_SESSION_IDLE_TTL`
  without use (30 days by default), and at the latest `IDENTITY_SESSION_MAX_TTL` after the sign-in
  (90 days). A use is written at most once a minute. A session records its assurance level and the time
  and method of its second factor; an authenticator application can be enrolled (**Built**:
  [second factor](../second-factor.md)). Signing in to such an account opens a login challenge, and the session
  only after the second step, with level 2 (**Built**: `authkit/secondfactor`). A session records at its opening
  whether it is a back-office one, which then gets `IDENTITY_BACKOFFICE_SESSION_IDLE_TTL` (30 minutes)
  and `IDENTITY_BACKOFFICE_SESSION_MAX_TTL` (8 hours); the other sessions of the same account keep
  theirs. No route opens a back-office session yet (**Planned**).
- A session alone, which may have been stolen, is not enough for a sensitive account action
  (**Built**: `authkit/session`). The user must have proved who they are on this session less than
  `IDENTITY_REAUTH_WINDOW` ago (10 minutes): at its opening, or since with
  `POST /api/v1/auth/reauthenticate`, which asks for the password or a passkey. A refused proof changes
  nothing and counts as a failed login. Otherwise `identity` answers `auth.reauthentication_required`
  (`403`). Starting, confirming and removing an authenticator application and replacing the recovery codes use
  this check (**Built**); it is ready for e-mail change, account deletion, unlinking an identity and data
  export, none of which exists yet (**Planned**). The second
  factor will be another proof (**Planned**), and an account without a password has no way to
  re-authenticate until external sign-in exists.
- Third-party tokens, the other secrets of a connection (such as a webhook URL) and PKCE verifiers
  are encrypted by the application (**Built**:
  `platform/crypto`, AES-256-GCM envelope, one data key per value). The key-encryption key comes from
  `CONNECTOR_TOKEN_KEY`, never from the database. `connector` refuses the public key of
  `.env.example` only when `CONNECTOR_ENVIRONMENT` is set to something else than `development`, its
  default: a deployment must set both. `key_id` records which key sealed a row. Changing the key is
  not supported yet: rows sealed with the old one could no longer be read.
- An OAuth state is stored as a SHA-256 hash, is bound to the user who started the flow, expires
  and is deleted when it is used. (**Built**)
- An access token is refreshed when it is used and about to expire, with the connection locked so
  that two calls never refresh it at once. A provider that answers `invalid_grant` puts the
  connection in `needs_reauth`, as does a provider that refuses the token during a poll or a
  reaction; an outage leaves it connected. (**Built**)
- A refresh holds a row lock, and so a database connection, during its call to the provider: the
  lock is what keeps a rotated refresh token from being lost, across replicas too. Each replica
  therefore runs at most two refreshes per provider; the others wait in memory, at most
  `CONNECTOR_PROVIDER_TIMEOUT`, then answer `provider.unavailable`. The pool holds two connections per
  provider plus four, so a provider that hangs delays neither the others nor the rest of the
  service. (**Built**)
- When a call to a provider fails, `connector` logs the HTTP status, or a kind of failure (`timeout`,
  `dns`, `network`, `forbidden address`...), never the text of the error, which may quote a URL, a
  token or the answer. An error that no handler classified is logged with the known secrets redacted. (**Built**)
- `connector` keeps the outputs of a reaction under its idempotency key for
  `CONNECTOR_EXECUTION_RETENTION` (72 h): a repeated call returns them without reaching the provider,
  and the same key with another user or request is refused. While the call runs, a lease
  (`CONNECTOR_EXECUTION_LEASE`, 1 min) holds the key, so that a crash does not block it forever. A
  reaction is stopped after half of the lease. (**Built**)
- The cursor that `Poll` returns is bound to the third-party account, the action and its parameters:
  when one of them changes, the next poll only sets a new baseline. A batch is capped by
  `CONNECTOR_POLL_BATCH_EVENTS` and `CONNECTOR_POLL_BATCH_BYTES`; an event that could never be sent
  (larger than the byte cap, or without id or time) is dropped with a warning. (**Built**)
- Access uses `pgx` and `sqlc`; migrations use `goose`, with an `up` and a `down`.
- A workflow (`workflows`) holds its name, its enabled state, the number of its current version and a
  `revision`, raised by every change, to order what `SetHook` sends to `engine`. Each save adds a row
  to `workflow_versions` with the whole graph as `jsonb`, in one transaction (**Built**).
- A version never changes: a trigger refuses any `UPDATE` of its row, and the version number is unique
  within its workflow. It protects against application code; the `workflow` role owns the table and
  could remove the trigger. Deleting a workflow removes all its versions.

## 8. Security boundaries

- Only Traefik and the gateway are meant to be reached from outside. In development PostgreSQL, Redis
  Mailpit and the observability tools are bound to `127.0.0.1`. (**Built**)
- A service role cannot read or write another service's schema. (**Built**)
- Compose splits the containers into networks, and two containers talk only if they share one
  (**Built**, checked by `deploy/compose/networks.test.sh`):

  | Network | Members |
  |---|---|
  | `front` | Traefik (`edge` in a deployment), web client, `gateway` |
  | `services` | `gateway`, the internal services, and Mailpit in development |
  | `data` | the internal services, the migrations, PostgreSQL |
  | `cache` | `gateway`, Redis |
  | `observability` | the monitoring tools of the development profile, which join the other networks to collect |

  So the proxy, the web client and Redis share no network with a gRPC service or PostgreSQL. This
  narrows who can reach a service, it does not authenticate the caller: `gateway` and every internal
  service still reach each other's anonymous methods
  ([ADR 0017](../adr/0017-service-identity-and-webhooks.md)). The proxy and the web client still reach
  `gateway`, outgoing traffic is not filtered, and nothing is encrypted. In the observability profile,
  Alloy, Prometheus and GlitchTip are on `services`, Prometheus also on `front`, Grafana and
  `postgres-exporter` on `data`, and `redis-exporter` on `cache`. The separation is verified on Docker
  Engine on Linux, the engine of a deployment. **OrbStack does not enforce it**: another network is
  hidden by name but reachable by IP address, and a container reaches the ports that development
  publishes on `127.0.0.1` (PostgreSQL among them) through `host.docker.internal`.
- Traefik reads its routes from a file and has no access to the Docker socket. (**Built**)
- A service accepts a user identity only from the token signed by the gateway: a JWT (Ed25519)
  valid 60 seconds, in the `authorization` gRPC metadata. Only the gateway has the private key.
  A service refuses every method called without it, except the ones it lists as anonymous.
  (**Built**) Calls made outside a user request (polling, execution, hooks) name the user in the
  request itself: only the private networks protect those.
- Calls to third parties go through one filtered HTTP client (`platform/egress`), against
  server-side request forgery: it dials public addresses only, checked on the resolved address at
  connection time, ignores the proxy variables, does not follow redirects, and bounds the duration
  of an exchange and the size of a response, headers and body. No setting lifts the check, and the
  linter forbids the default client of the standard library; a client built by hand is left to
  review. (**Built**: the client, used by `connector` for the OAuth
  exchanges, polls and reactions.) Telemetry and error reports are not filtered: the operator
  sets where they go, usually on the private network. (**Built**)
- Login and registration attempts are limited by the gateway, with counters in Redis that every
  replica shares and that expire with their window (a wrong password given to re-authenticate
  counts as a failed login): by default 5 failed logins per email and IP
  address and 20 per IP address in 15 minutes, 50 per email from all addresses in an hour, 3
  registrations per email and per IP address in an hour, 10 confirmations per link and 20 per IP
  address in 15 minutes. The second factor is limited too: 20 failed second steps per IP address in
  15 minutes, 5 login challenges not passed per email and IP address in 15 minutes and 10 per email
  from all addresses in an hour, 5 wrong codes per user and 20 per IP address at the TOTP
  confirmation in 15 minutes ([second factor](../second-factor.md#attempt-limits)). Two indicators
  of an attack on it: failed second steps per account, and challenges opened per IP address
  ([evidence](../security/sec-auth.md)). Redis is capped at 128 MB and evicts the
  least recently used counters first. Past a limit the answer is `429` with `Retry-After`, the same whether the account exists or
  not. Each attempt is logged with its IP address and outcome, without the password or the email
  address. The client address comes from `X-Forwarded-For`, counted from the right over the proxies
  of the deployment (`GATEWAY_TRUSTED_PROXY_HOPS`). (**Built**)
  Known limits:
  - until an address is confirmed, anybody can register it again, which cancels the pending
    registration and its link, and use up its registrations of the hour;
  - without Redis attempts pass and an error is logged;
  - someone using several addresses can fill the limit of an email and delay the login of its owner
    until the window ends;
  - someone who has the password can fill the limit of challenges and delay the second step of the
    owner until the window ends;
  - behind Cloudflare the counted address is one of Cloudflare's until the proxy of the host trusts
    its ranges: check `client_ip` in the logs after deploying, and raise the IP limits in
    `env/gateway.env` if needed;
  - `AREA_PROXY_HOPS=3` without that change on the host puts everyone in one bucket;
  - IPv6 addresses are counted per /64, and one /48 holds 65,536 of them;
  - another container on the shared `proxy` network can forge `X-Forwarded-For`.
- TLS is left to the proxy of the host, which the labels of `compose.prod.yaml` ask for. (**Built**:
  the configuration)

## 9. Run and observe

**Built**:

```sh
cp .env.example .env
make dev                                                   # or: docker compose up --build
curl -i http://localhost:8080/api/health
curl http://localhost:9464/metrics                         # run metrics, served by engine-api
docker compose --profile observability up --build          # adds Alloy, Prometheus, Loki, Tempo, Grafana and GlitchTip
make check                                                 # lint, tests, vulnerabilities, generated code
```

Services write structured JSON logs and can export traces, metrics and logs with OpenTelemetry. The
export is off unless it is configured ([ADR 0013](../adr/0013-observabilite-otel-grafana-glitchtip.md)).

## 10. Open points

- **Graph storage**: the schema stores each graph as `jsonb` in an immutable version.
  [ADR 0025](../adr/0025-workflow-graph-storage.md) records it, and proposes the wording that
  contract § 9 needs: the group must confirm it.
- **Empty condition branch**: allowed by the checks on save, both branches included, and the engine ends
  such a run `succeeded`; ADR 0003, which proposes it, is still to be accepted.
- **`gt` and `lt` on a value that is not a number** (ADR 0003): nothing checks them on save; at run time
  the step fails with `condition.not_a_number`.
- **Missing value at run time**: fail the step, or substitute an empty string (ADR 0003).
- **End state of a review that gets no answer** (ADR 0003).
- **Key management for the final product**: the key comes from the environment for the MVP; a
  dedicated secret service (OpenBao Transit) is being considered. ADR 0007 (storage of third-party
  tokens and key rotation) is reserved for it and has not been written; the gap and the questions the group
  must settle are in [ADR 0026](../adr/0026-persistence-as-built.md).
- **Planned, with an ADR and no code yet**: a back-office on a separate site
  ([ADR 0018](../adr/0018-back-office-separate-site.md)), ownership of AREAs and teams
  ([ADR 0020](../adr/0020-ownership-and-teams.md)), assisted access to an account
  ([ADR 0021](../adr/0021-assisted-account-access.md)), the AREA UI library
  ([ADR 0019](../adr/0019-area-ui-component-library.md), still Proposed), OIDC sign-in
  ([ADR 0024](../adr/0024-authentication-built-by-the-team.md)), a service mesh with Kubernetes
  ([ADR 0022](../adr/0022-service-mesh-istio-with-kubernetes.md)) and mobile widgets and notifications
  ([ADR 0023](../adr/0023-mobile-platform-capabilities.md)).
