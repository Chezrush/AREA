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
| `engine` | One binary, three modes: `api` (runs and history), `scheduler` (due hooks), `worker` (steps) | `engine` schema, including the job queue | **Built**: `SetHook` stores hooks, `RecordEvents` stores events and creates runs (no service calls it yet), `ListRuns`, `CountRuns` and `GetRun` read the run history, the scheduler queues the polls of due hooks, the worker polls them and runs the steps. `ReplayRun` starts a failed run again from its failed node |
| `connector` | Providers, delegated OAuth 2.0, encrypted tokens, catalogue, `Poll` and `Execute`, outbound filtering | `connector` schema | **Built**: gRPC health, catalogue, schema and token encryption, OAuth 2.0 connection flow (authorization code, PKCE), lazy token refresh, `Poll` and `Execute` with idempotency keys; six providers: Discord, GitHub, Google, Microsoft, Spotify and Twitch, plus AI and Text, which need no account. **Planned**: `IngestWebhook`, `Subscribe` and `Unsubscribe`, declared in the gRPC contract and not implemented |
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
    user's run is `NOT_FOUND`. The gateway serves both over HTTP, and asks `workflow` in one
    `DescribeVersions` call for the names, version numbers and nodes that `engine` does not send.
    `GET /v1/runs` lists the runs of every workflow of the user, filtered by workflow, status, group,
    period and workflow name (`q`, which `workflow` resolves with `FindByName`); the filters
    add up. The group `attention` holds the runs that wait for the user or failed on a connection to
    renew, and `review` those suspended, rejected or expired. `GET /v1/runs/counts` counts the same runs
    (`CountRuns`), without the status and group filters. A run of a deleted workflow stays in both, without
    a name. When `workflow` does not answer within a second, `GET /v1/runs` lists the runs without names,
    versions and nodes; only `q` needs it, and then answers `503`. A run that will be retried carries `nextRetryAt`, stored in `runs.next_retry_at`.
13. `engine worker` polls a hook: it calls `Poll` on `connector` outside any transaction, then stores the
    new events, their runs and first steps with the next cursor in one transaction, unless the cursor moved
    meanwhile (it then polls again). The first poll only sets the baseline.
14. `engine worker` runs a step: it reads the run's graph from `workflow`, substitutes the references of
    a reaction and calls `Execute` on `connector` with the key `run_id:node_id`, outside any transaction.
    One transaction then stores the step and queues the next one, or finishes the run. A missing value or
    a permanent error fails the step and the run; a transient error is retried, and fails them on the
    last attempt. The nodes that the run will not reach are stored `skipped` in the same transaction, with
    the reason: `previous_failed`, or `branch_not_taken` for the other branch of a condition. When the
    provider answered, the step keeps the HTTP status, a code from a closed list and the wait it asked
    for: `connector` sends them as a `ProviderFailure` detail and never the text of the provider, which
    may quote a token. When the graph itself could not be read, the failed run has no `skipped` step: `gateway`
    completes `skippedSteps` with the nodes that have none. Two executions of the same attempt are told apart
    under the lock of the run: the second one to finish records nothing and queues nothing.
15. `engine worker` decides a condition: it looks its one reference up, compares the value with the
    literal (`equals`, `not_equals`, `contains`, `gt` and `lt` on finite numbers, `exists`, `is_empty`) and
    follows the `true` or `false` edge. `is_empty` holds for a missing value and for an empty text. An empty
    branch ends the run `succeeded`; with the operators that compare, a missing value fails it, as does a text
    compared as a number.
16. A transient step error is retried by the engine itself, with no broker: the failed attempt is stored
    in `run_steps` (`retrying`, attempt number, cause), the run is `retrying`, and the next attempt is a new
    job scheduled after a growing delay (`ENGINE_STEP_MAX_ATTEMPTS`, `ENGINE_STEP_RETRY_DELAY`,
    `ENGINE_STEP_RETRY_FACTOR`, `ENGINE_STEP_RETRY_MAX_DELAY`), longer if the provider asked for it. Every
    attempt sends the same key `run_id:node_id`. The time and the error of each attempt of a retried step are
    kept in `run_step_attempts`. When a run fails, after its last attempt or at once for an error that a
    new attempt cannot fix, the transaction that ends it also writes a row of `dead_letters`: the run and the
    node that failed. The error, the attempts and the inputs stay in `run_steps`, where the row leads.
    `GET /v1/dead-letters` lists them and `GET /v1/dead-letters/{deadLetterId}` adds the inputs. A worker of a
    version before this table, back after a rollback, fails runs without that row: replaying such a run
    creates it, and until then the list does not show it.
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
20. `POST /v1/workflows/{workflowId}/runs` runs a workflow without an event. `gateway` counts the request
    (`GATEWAY_RUN_USER_LIMIT` per user and window), `workflow` checks with `PrepareRun` that the workflow is
    enabled and that the trigger publishes each value given, and names the current version with its trigger
    node, then `engine api` creates the event, the run
    and its first step job in one transaction (`StartRun`). With an `Idempotency-Key`, the same transaction
    stores the key of the user (`run_start_keys`), and `gateway` first asks `FindStartedRun`: the same request
    gets its first run, even when the workflow changed since, and another request answers
    `409 idempotency.key_reused`. The answer is `202` with the id of the run: no step has
    run yet, and with no worker the run waits in the queue. The external id of such an event starts with
    `demand:`, so that no poll takes it for one of its own.
21. `POST /v1/runs/{runId}/replay` and `POST /v1/dead-letters/{deadLetterId}/replay` replay a failed run
    (`ReplayRun`). One transaction creates a new run of the same version (`replay_of`), copies the steps that
    had succeeded (`reused`), queues the failed node and closes the dead letter; the failed run does not
    change, and its detail names the replay (`replayRunId`). A run is replayed once, and a replay that fails leaves a dead letter of its own. Reactions keep the
    key of the first run, `<first run id>:<node_id>`, along the whole chain: if an answer was lost on the way
    back, `connector` returns the outputs it stored instead of acting again. **Limits**: `connector` keeps those
    outputs for `CONNECTOR_EXECUTION_RETENTION` (72 h); and when the provider itself did not answer, nobody
    knows whether a reaction without native idempotency took effect, so replaying it can repeat it, as an
    automatic attempt can. A worker of a version before the replays ignores the key of the first run: it must
    not run beside this one. The links between a run and its replays are checked at commit: one transaction can
    delete a whole chain in any order, and cannot delete a part that others still name.
22. `identity`, `connector`, `workflow` and `engine` publish aggregate views (`stats_*`) in their own schema,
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
| An edge joins two known nodes; one edge per node and branch; `true` or `false` out of a condition, `next` elsewhere; none into the trigger; a review is always followed by a node | `workflow.invalid_edge` |
| Branches never merge, no cycle, every node is reached from the trigger | `workflow.merge`, `workflow.cycle`, `workflow.unreachable_node` |
| At most one condition, so none nested; either branch may be empty | `workflow.second_condition` |
| The component is in the catalogue: an action for the trigger, a reaction otherwise | `workflow.unknown_component` |
| Parameters follow the schema of the component: required, declared, type, `enum`, lengths, bounds, `pattern`, and the formats `email`, `uri`, `uuid`, `date` and `date-time` | `workflow.invalid_param` |
| A reference names a key published by a node that always runs before; the trigger takes none; the value of a condition or of a review is exactly one reference | `workflow.invalid_reference`, `template.syntax` |
| A review waits from 1 minute to 30 days (43200 minutes); without an answer it is `expired` (the default), `rejected` or `approved` | `validation.invalid` |
| `exists` and `is_empty` take no value to compare to, the other operators need one | `validation.required`, `validation.invalid` |
| No null character: PostgreSQL stores none | `validation.invalid` |

A string that holds a reference is only known at run time: its `enum`, lengths, `pattern` and format are
not checked on save. A numeric or boolean parameter takes no reference, since a reference gives text.

These sizes are limits of protection, not of the model: they bound what one workflow costs to the
engine shared by every user. A user also has at most `WORKFLOW_MAX_PER_USER` workflows (100 by default),
enabled or not: a creation beyond it is refused with `409 workflow.limit_reached`. Workflows saved
before these limits keep running; saving their graph again must respect them, renaming them with
`PATCH` need not. Each save adds a version of the graph, and old versions are not pruned yet.
`GET /v1/workflows` reads graphs by batches of 25 and ends a page before 3 MiB, so a page may hold
fewer items than `limit`.

**The list and its summaries.** A row needs data of three services: the workflow, its last run
(`engine`) and its connections (`connector`). `workflow` puts them together, because it owns the list, its
filters and its cursor: `state=attention` and `counts` depend on the other two services and must be known
before a page is cut. `gateway` only turns `q` into the services whose name contains it, from the
catalogue; `workflow` looks for it in the names and the descriptions. Both ignore case and accents.
`workflow` reads the caller's workflows without their graphs, asks `engine` (`LatestRuns`) and `connector`
(`CheckConnections`) once each for all of them, at the same time and for one second at most, filters, then
reads the graphs of the page. The number of internal calls does not depend on the number of workflows, up to 1000 of them per user.

| `summary.attention`, first match | Meaning |
|---|---|
| `service_missing` | a service was never connected |
| `needs_reauth` | a service no longer accepts the access |
| `failed` | the last run failed, on the current version: editing the workflow clears it |
| `none` | nothing to do |

`state=attention` is every value but `none`, for enabled and paused workflows. When `engine` or `connector`
does not answer in time, the list still does, without `attention`; only `state=attention` answers
`503 server.unavailable`. A cursor holds a digest of its filters and is refused with others.

### 4.2 Saving a workflow and telling the engine

**Built**. `workflow` owns the desired state of each hook. It first commits its own transaction, then
sends the whole state to `engine` with `SetHook` and a `revision` raised by every change of the hook,
so a state that arrives late is ignored. The call to `engine` keeps running when the client hangs up,
within `WORKFLOW_ENGINE_TIMEOUT`.

A new workflow is enabled when every service it uses is connected and paused otherwise, unless `POST`
gives its state; the hook of a paused workflow is sent disabled. `PUT` replaces the name and the graph and creates a version; a `description` or an `enabled` left out keeps
its value, so a paused workflow stays paused. `PATCH` changes `enabled`, `name` or `description` without a
version, and calls `engine` only when `enabled` is sent.

An enabled workflow needs a connection to the services it uses. `workflow` asks `connector` with one
`CheckConnections` call, only for the services that the request puts in play. A service without
authentication never blocks.

| Request | Services checked | When one is not connected |
|---|---|---|
| `POST` without `enabled` | all | saved paused, `201` with its `blockers`: a refusal would lose the draft |
| `POST` with `enabled: true` | all | `409` |
| `PATCH` or `PUT` that enables a paused workflow | all | `409` |
| `PUT` or restore on an enabled workflow | those its current graph does not use | `409` |
| `PATCH` or `PUT` with `enabled: true` on an enabled workflow | those its current graph does not use, so none for `PATCH` | `409` |
| Any request that leaves the workflow paused | none | |

The `409 workflow.service_not_connected` has one `errors` entry per service, `connection.not_found` or
`connection.needs_reauth`, and nothing is saved. A connection lost since fails the runs of an enabled
workflow, not its edition nor the repair of its hook. The state that was checked is the one saved: the
write carries the `revision` it was read at, and starts again when another change came first.

When `connector` cannot be reached, a request that would answer `409` answers `503 server.unavailable` and
saves nothing, since the answer would be a guess; `POST` without `enabled` saves the workflow paused. An
answer about one workflow gives its services to connect in `blockers`, which waits for `connector` one
second at most and is left out beyond. `connector` only learns that a provider revoked an access when it uses the token, so such a connection does not block
until then.

`POST /v1/workflows/{workflowId}/duplicate` creates a paused workflow at version 1 from the current graph,
with the checks of the graph and the limits of a creation. Its idempotency key covers the identifier alone, so a
repetition returns the first copy even when the original changed.

`GET /v1/workflows/{workflowId}/versions` lists the versions without their graphs, and
`GET .../versions/{version}` reads one. `POST .../versions/{version}/restore` is a `PUT` of that old graph:
it is checked against the present catalogue and becomes a new version. The name, the description and the
enabled state do not belong to a version, so they do not change.

When `engine` cannot be told, the request fails with `503 server.unavailable` and what was saved
stays saved. Repeating the request sends the state again:

| Request | After a `503` | Repeating it |
|---|---|---|
| `POST /v1/workflows` | the workflow is stored | with the same `Idempotency-Key`, creates nothing and sends the hook; without a key, creates a second workflow |
| `PUT` | the new version is stored | adds one more version and sends the hook |
| `PATCH` with `enabled` | the change is stored | sends the hook |
| `DELETE` | nothing is removed, the workflow is disabled | sends the hook, then removes the workflow |

**Limit**: nothing resends a state in the background. Until the request is repeated, `engine` keeps
watching the previous state, so a workflow shown as disabled can still run. A workflow is removed only
after `engine` accepted its disabled hook. Idempotency keys are kept without expiry: no purge exists yet.

### 4.3 Sharing a workflow

**Built**. `GET /v1/workflows/{workflowId}/export` gives the current version as a file, without any account
and without the values that the catalogue marks as personal. `workflow` reads the catalogue for that: when
it cannot, nothing is exported. The format, what its digest proves and its limits are in
[the workflow file](../server/area-file-format.md).

`POST /v1/workflows/import` creates a workflow from such a file, paused by default. The file goes through the
checks of 4.1, and every service it uses that needs an account must be connected by the user who imports it. `workflow` asks
`connector` for these connections with the gateway token of the request, which it forwards as it is: it
cannot sign one for another user.

The Store (`GET /v1/store/templates`) serves the [official templates](../server/official-templates.md): files
of the repository, embedded in `workflow`, that the table `template_listings` can unpublish or feature.
`POST /v1/store/templates/{slug}/install` creates a workflow from one, through the same code as an import.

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
   A review node (`kind: review`) stops the run: one transaction stores the value and the deadline in
   `reviews`, marks the run `suspended` and queues nothing, so the wait holds no worker and survives a
   restart ([ADR 0029](../adr/0029-suspended-runs.md)). `GET /v1/reviews` lists the reviews of
   the user: those that wait, the first deadline first, or with `status=decided` those already decided, the
   latest first. Each gives the value, its workflow and the step that would receive the value. A list cuts a
   value at 1,000 characters, so that a page fits in a gRPC message; `GET /v1/reviews/{reviewId}` gives all
   of it.
   `POST /v1/reviews/{reviewId}/approve` and `/reject` answer it, in one transaction that holds the run. An
   approval stores the outputs of the node, among them the value as the user may have changed it, marks the
   run `running` again and queues the next step. A refusal ends the run as `rejected`, which is not a
   failure: it leaves no dead letter, and `gateway` lists the steps after it as `not_approved`. The same
   answer again returns the first one, and the other one is `409 review.already_decided`. An edited text is
   used as it is: its references are not replaced. Only the web client may answer: a bearer session, that
   of the mobile client, gets `403 auth.forbidden`.
   Past its deadline a review is `409 review.expired`. At each tick, the scheduler ends the reviews past
   theirs, as the node says: the run becomes `expired` (the default) or `rejected`, or goes on with the value
   as it is (`approved`). It takes the same lock as an answer, so only one of them counts, and a
   deadline passed while the scheduler was stopped is applied when it starts again. `decidedBy` says `user`
   or `timeout`.
6. References such as `{{ trigger.subject }}` are replaced by plain string substitution. Nothing the
   user writes is ever evaluated.

Run states: `queued` → `running` → `succeeded`, `failed`, `rejected` or `expired`, with `suspended`
(waiting for a human review) and `retrying` in between. A finished run is immutable: a database
trigger refuses to change or delete it, and a second one refuses to add, change or delete a step of a
finished run. These triggers guard against application bugs, not against the role that owns the tables,
which could drop them ([ADR 0026](../adr/0026-persistence-as-built.md)). The engine sets all eight
states: `rejected` and `expired` are the ends of a human review.

## 6. Failure semantics

| Failure | Behaviour | Status |
|---|---|---|
| An internal service is down | `/health` answers `503` and the gateway stays reachable | **Built** |
| The database is down or unreachable | `/health` answers `503` with `database` failing; the services stay up and reconnect when it returns | **Built** |
| A third party is slow or failing | Every call has a deadline; polls and steps run outside the HTTP request, so the API stays available. Polls and steps have separate queues and workers, so slow polls do not hold the steps | **Built** (`engine` poll and step jobs); an end-to-end test stops the worker while a step waits for its next attempt and new issues are opened, then starts it again: every run completes, each reaction once (`server/internal/e2e`) |
| A transient step error | Bounded retries with growing delays; a side effect is retried only if it is idempotent or carries the key `run_id:node_id` | **Built** (`engine` step job; the key is sent on every attempt) |
| Retries exhausted | The step and the run are `failed` with the cause and every attempt in their history, and the run is kept in the dead letter store, from which its user replays it from the failed step | **Built**; an end-to-end test replays a run once the provider answers again |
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
| `workflow` | `workflows`, `workflow_versions` (never updated), `idempotency_keys`, `template_listings` |
| `engine` | `hooks`, `hook_events`, `runs`, `run_steps`, `run_step_attempts`, `run_start_keys`, `dead_letters`, `reviews`, job queue tables |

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
- The browser that the mobile app opens has no session, so the callback cannot check who came back.
  `POST /api/v1/connections` with `client: mobile` (#290) starts a flow that ends in two steps:
  1. the callback consumes the state, keeps the code of the provider encrypted, connects nothing, and
     opens the app with a one-time `ticket`, valid two minutes;
  2. the app sends the ticket to `POST /api/v1/oauth/finish` with its session. Only the user who started
     the flow can use it: then the code is exchanged and the connection saved.

  With one step, the state alone would decide whose account it is: an attacker could send their own
  authorization URL and have the reader's account connected to theirs. Here the link
  opens the reader's app, which is refused with `connection.invalid_state`, and the attacker does not
  see the ticket, as long as the link opens our app. A replayed callback finds no state, since the
  first one replaced it by the ticket. (**Built** on the server)

  **Limit of a custom scheme.** Any app can register `area://`. A hostile app on the phone of a victim can
  open an authorization URL that an attacker started, receive the ticket, and hand it to the attacker,
  who finishes with their own session: the account of the victim is then connected to the attacker's. The
  victim sees at most the consent screen of the provider, and nothing at all when the access was already
  granted. The two steps do not prevent this. In production, `CONNECTOR_MOBILE_RETURN_URLS` must hold a
  verified `https` link only, which the system opens in our app alone.
- The app is only opened by the links of `CONNECTOR_MOBILE_RETURN_URLS` (`area://services` by default),
  compared exactly. Whoever deploys the server controls the list; a client only picks one of them
  (`returnTo`), and `connector` refuses to start with an `http` link or one with a query. The custom
  scheme is meant for development: a verified link (Android App Links, iOS Universal Links) needs
  `/.well-known/assetlinks.json` and `apple-app-site-association` to name the certificate and the team
  that sign the app for the host of the server. The project does not serve these files yet, so the limit
  above holds until it does; the `https` link then replaces the scheme in the list without a change of
  code. (List **Built**, verified links **not built**)
- An access token is refreshed when it is used and about to expire, with the connection locked so
  that two calls never refresh it at once. A provider that answers `invalid_grant` puts the
  connection in `needs_reauth`; an outage leaves it connected. (**Built**)
- A provider may refuse a token before it expires. The poll, the reaction or the list of choices that
  finds it refreshes the token once, under the same lock, and runs once more; a call refused at the same
  time takes the new token instead of refreshing again. The connection only becomes `needs_reauth` when
  there is no refresh token, when the refresh is refused, or when the new token is refused too. A
  reaction can be repeated here because the provider refused the first request: nothing was done. No
  other failure is retried by `connector`. (**Built**)
- A lost connection keeps why and since when. `revoked`: the provider refuses the access, whether the
  user or the provider withdrew it, which no provider tells apart. `expired`: the access has run out and
  the provider gave no refresh token. The first loss is kept until the user connects again. (**Built**)
- `GET /api/v1/connections` and `GET /api/v1/connections/{connectionId}` also say what the user allowed,
  in the words of the catalogue, and which workflows depend on the service. The gateway asks `workflow`
  for those of a whole page in one call (`ListDependents`, 50 per provider with their total, from the
  current version of each workflow). When `workflow` does not answer, the connections are still
  returned, without these two fields. (**Built**)
- `DELETE /api/v1/connections/{connectionId}` (#482) first pauses the workflows that depend on the
  service, with their hooks (`PauseDependents`), then deletes the connection and its tokens in one
  transaction, which waits for a refresh that is running, so that the last tokens are the ones revoked.
  The answer is sent then. The provider is asked to revoke the access after it, within
  `CONNECTOR_REVOKE_TIMEOUT` (3 s), and `connector` waits for that before it stops. Google withdraws
  everything the user granted when it is given one token, so a user who connects the same service again
  waits for the revocation to end, at most as long, before the authorization starts and before its code
  is exchanged. If pausing fails,
  nothing is deleted and the request can be sent again. If the revocation fails, the tokens are gone all
  the same: the failure is logged by its kind and not tried again. A crash between the deletion and the
  revocation leaves the same thing without a log: the product holds no token any more, but the provider
  still accepts them until they expire, still lists the application, and Discord keeps the webhook. The
  user can remove the access at the provider. A workflow enabled between the two steps fails at its next
  poll with `connection.not_found`. Connecting again does not enable the workflows. (**Built**)
- **Limit with several replicas of `connector`.** A replica does not know the revocations of the others.
  A user who disconnects through one and connects again through another within
  `CONNECTOR_REVOKE_TIMEOUT` can have the new access withdrawn as well: the connection then becomes
  `needs_reauth` at its first use, and connecting once more repairs it. Compose runs one replica. An
  authorization that is being finished at the very moment of the disconnection meets the same limit.
- When `connector` stops, it starts no refresh and no revocation any more, and waits for those that run,
  at most `CONNECTOR_PROVIDER_TIMEOUT` plus 2 s (10 s). A disconnection that arrives then deletes nothing
  and answers `503`. A panic in this work is logged without its value and does not stop the process.
  (**Built**)
- `GET /api/v1/services/{serviceId}/options` lists the choices of a parameter (#485). `connector` reads at
  most five pages of the provider for one request, within `CONNECTOR_OPTIONS_TIMEOUT` (4 s), and keeps
  them 60 s per connection, account, source and parent. A rate limit of the provider becomes a `429` with
  `Retry-After`. When a page of the provider fails after some choices were found, they are returned with
  a cursor that starts at the failed page. ([ADR 0015](../adr/0015-provider-manifests.md), **Built**)
- A refresh holds a row lock, and so a database connection, during its call to the provider: the
  lock is what keeps a rotated refresh token from being lost, across replicas too. Each replica
  therefore runs at most two refreshes per provider; the others wait in memory, at most
  `CONNECTOR_PROVIDER_TIMEOUT`, then answer `provider.unavailable`. The pool holds two connections per
  provider plus four, so a provider that hangs delays neither the others nor the rest of the
  service. A caller stops waiting at its own deadline and gets `provider.unavailable`; the refresh goes
  on without it, and `connector` waits for it before it stops. A rate limit of the token endpoint gives
  the delay that the provider names, one minute without one. (**Built**)
- When a call to a provider fails, `connector` logs the HTTP status, or a kind of failure (`timeout`,
  `dns`, `network`, `forbidden address`...), never the text of the error, which may quote a URL, a
  token or the answer. An error that no handler classified is logged with the known secrets redacted. (**Built**)
- `connector` keeps the outputs of a reaction under its idempotency key for
  `CONNECTOR_EXECUTION_RETENTION` (72 h): a repeated call returns them without reaching the provider,
  and the same key with another user or request is refused. While the call runs, a lease
  (`CONNECTOR_EXECUTION_LEASE`, 1 min) holds the key, so that a crash does not block it forever. A
  reaction is stopped after half of the lease. It only calls the provider while a whole
  `CONNECTOR_PROVIDER_TIMEOUT` is left: a request cut short could have its effect without an answer, and
  be sent again under the same key. Otherwise it answers `provider.unavailable`, and nothing was done. (**Built**)
- The cursor that `Poll` returns is bound to the third-party account, the action and its parameters:
  when one of them changes, the next poll only sets a new baseline. A batch is capped by
  `CONNECTOR_POLL_BATCH_EVENTS` and `CONNECTOR_POLL_BATCH_BYTES`; an event that could never be sent
  (larger than the byte cap, or without id or time) is dropped with a warning. (**Built**)
- Access uses `pgx` and `sqlc`; migrations use `goose`, with an `up` and a `down`.
- A workflow (`workflows`) holds its name, its description, its enabled state, the number of its current version and a
  `revision`, raised by every change of its hook, to order what `SetHook` sends to `engine`. Each save adds a row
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
- **End state of a review that gets no answer** (ADR 0003): chosen on the node, `expired` by default, as
  [ADR 0029](../adr/0029-suspended-runs.md) proposes; the group must confirm it.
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
