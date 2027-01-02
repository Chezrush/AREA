# SYS-OBS: observable runs

French translation: [docs/fr/features/sys-obs.md](../../fr/features/sys-obs.md). This English file wins if they differ.

Where each of the six criteria of SYS-OBS can be observed. The [demo](../demo/sys-obs-demo.md) sets up the
stack and produces the runs that the commands below read. Run them from the repository root.

## 1. Every run writes a persisted record

`engine` keeps one row per run and one per executed node, in PostgreSQL:

| Asked for | Where it is recorded |
|---|---|
| AREA | `runs.workflow_id`, `runs.workflow_version_id` (the exact version that ran) |
| User | `runs.user_id` |
| Timing | `created_at`, `started_at`, `finished_at` of the run and of each step |
| Nodes, inputs, outputs | `run_steps`: `node_id`, `status`, `attempt`, `inputs` (parameters after substitution), `outputs`, `error_code`; the outputs of the trigger are in `runs.trigger_outputs` |
| Outcome | `runs.status`, `runs.error_code` |

Each run also keeps the provider of its trigger, each reaction step that of its reaction, and the run its
`trace_id`.

To see it:

- **Web**: "My workflows" → "History" next to a workflow, then open a run: each node, its status, its
  attempts and its error. This screen does not show inputs and outputs.
- **API**: `GET /api/v1/runs/{runId}` returns the steps with their `inputs` and `outputs`
  ([demo, step 7](../demo/sys-obs-demo.md#7-read-the-record-of-a-run)), the `triggerOutputs`, every attempt of
  a retried step (`attemptLog`), what the service answered to a failed one (`errorDetail`: status, code and
  wait, never its text) and the nodes not reached with the reason (`skippedSteps`).
- **Database**, user included:

  ```sh
  docker compose exec postgres psql -U area -d area -c \
    "SELECT r.id, r.workflow_id, r.user_id, r.created_at, r.finished_at, r.status, s.node_id, s.status, s.inputs, s.outputs
     FROM engine.runs r JOIN engine.run_steps s ON s.run_id = r.id ORDER BY r.created_at DESC, s.created_at LIMIT 10;"
  ```

## 2. Finished runs are never rewritten

A run is finished when its status is `succeeded`, `failed`, `rejected` or `expired`. PostgreSQL itself
refuses to change it, through these triggers:

| Trigger | Table | Refuses, on a finished run |
|---|---|---|
| `trg_runs_refuse_finished_change` | `engine.runs` | `UPDATE` and `DELETE` of the run |
| `trg_run_steps_refuse_finished_run` | `engine.run_steps` | `INSERT`, `UPDATE` and `DELETE` of a step |
| `trg_reviews_refuse_finished_run` | `engine.reviews` | `INSERT`, `UPDATE` and `DELETE` of a review |

The last two lock the run before reading it, so neither a step nor a review can be written while another
transaction finishes its run. They are defined in the migrations
[`20261211181000_engine_init.sql`](../../../server/internal/engine/store/migrations/20261211181000_engine_init.sql),
[`20261222100000_run_record.sql`](../../../server/internal/engine/store/migrations/20261222100000_run_record.sql) and
[`20261230100000_reviews.sql`](../../../server/internal/engine/store/migrations/20261230100000_reviews.sql).
Their tests are `TestFinishedRunIsImmutable`, `TestStepsOfAFinishedRunCannotChange` and
`TestReviewsOfAFinishedRunCannotChange` in
[`migrations_test.go`](../../../server/internal/engine/store/migrations/migrations_test.go).

To see it, even as the database administrator, once a run has finished:

```sh
docker compose exec postgres psql -U area -d area -c \
  "UPDATE engine.runs SET error_code = 'rewritten' WHERE status = 'failed';"
# ERROR:  run <id> is finished (failed) and cannot change

docker compose exec postgres psql -U area -d area -c \
  "DELETE FROM engine.run_steps WHERE run_id IN (SELECT id FROM engine.runs WHERE status = 'failed');"
# ERROR:  steps of a finished run cannot change
```

## 3. Run count, failure rate and duration over HTTP

`engine-api` serves `GET /metrics` in the Prometheus text format, on `127.0.0.1:9464`
(`ENGINE_METRICS_PORT`), with or without the `observability` profile:

```sh
curl http://localhost:9464/metrics
```

| Metric | Type | Labels |
|---|---|---|
| `area_runs_total` | counter | `status`: `succeeded`, `failed`, `rejected`, `expired` |
| `area_run_duration_seconds` | histogram, creation to final status | `status` |
| `area_queue_jobs` | gauge, completed jobs excluded | `kind`, `state`: `available`, `pending`, `running`, `scheduled`, `retry_scheduled`, `retryable`, `cancelled`, `discarded` |
| `area_queue_oldest_available_age_seconds` | gauge | `kind` |

The failure rate, in PromQL (Grafana → Explore → Prometheus):

```promql
rate(area_runs_total{status="failed"}[5m]) / ignoring(status) sum without(status) (rate(area_runs_total[5m]))
```

Every replica of `engine-api` serves the same totals: aggregate them with `max`, never with `sum`. The
values are read from the database when scraped, and cached for `ENGINE_METRICS_CACHE_TTL` (10 s).

The same figures for one user, as JSON, are on `GET /api/v1/stats`
([contract](../../../server/api/openapi.yaml)).

## 4. A provisioned dashboard comes up with the stack

```sh
docker compose --profile observability up --build -d
```

Open <http://localhost:3000> (user `admin`, password `GRAFANA_ADMIN_PASSWORD`). The folder **AREA** holds
four dashboards, loaded from [`deploy/observability/grafana/`](../../../deploy/observability/grafana/) with
their data sources. Nothing is set up by hand.

| Dashboard | What it shows |
|---|---|
| AREA - Overview (home page) | Is everything fine: services up, errors and latency now, oldest waiting job; runs, success rate and duration of the period; failures by error code, service availability, connections to reconnect |
| AREA - Platform | State of each service, HTTP and gRPC traffic, latency and errors, job queue, containers, PostgreSQL, Redis, Traefik |
| AREA - Product | Users and growth, activation, runs, success rate and durations per day, what fails (workflows, providers, error codes), connections to reconnect |
| AREA - Runs | Filters by status, error code and trigger provider; counts, trends and the list of runs, each with a link to its trace (`trace_id`) and its logs (`run_id`) |

The run panels are empty until a run exists. The duration panel of the Product dashboard only counts
succeeded runs, and rates need a few minutes of traffic.

## 5. From the web client alone: how much ran and which AREA fails most

Log in and open **Activity** (`/activity`). Choose "Today", "Last 7 days" or "Last 30 days". The page shows
the number of runs, the failure rate, the longest run, the totals by status, **the workflows that fail
most** (ten at most, each linked to its history) and the runs per day. Days are UTC days. It counts the
runs of the logged-in user only.

## 6. History, metrics and web views read one store

There is one record of a run: the tables `engine.runs` and `engine.run_steps`.

| Reader | How it reads them |
|---|---|
| Run history (web, mobile, API) | `ListRuns`, `CountRuns` and `GetRun`, on the tables |
| `/activity` and `GET /v1/stats` | `GetRunStats`, on the tables |
| `/metrics` | views `stats_run_totals` and `stats_run_duration_buckets` |
| Grafana, Overview, Product and Runs dashboards | views `engine.stats_*`, through the role `grafana`, which reads views and no table |

No counter is kept aside, so a restart loses nothing and two readers cannot drift apart, apart from the
10 s cache of `/metrics` and the refresh delay of each screen. Prometheus keeps its own copy of what it
scraped (15 days), which is a sample of this record, not a second source. The Platform dashboard, the logs
(Loki) and the traces (Tempo) describe the services, not the runs' record.

## Known limits

- The `observability` profile is for a developer machine: `compose.prod.yaml` does not start it. Alloy
  mounts the Docker socket, which gives control of the host, and cAdvisor mounts host directories
  (read-only).
- `/metrics` has no authentication; in development it is bound to `127.0.0.1`.
- The counters are computed from the database: purging runs would lower them, which Prometheus reads as a
  reset. Nothing purges runs today.
- The triggers protect against application code, not against the role that owns the tables, which can drop
  them ([ADR 0026](../adr/0026-persistence-as-built.md)).
- `rejected` and `expired` are never produced yet: they belong to the human review, which is not built.
- A run that has not finished is counted in the total, not in the failure rate.
- Runs recorded before these columns have no `trace_id` and no provider.
- "Users active in the last 7 days" counts the accounts that signed in or whose session was used. A closed
  session counts only through its sign-in.
- A connection is shown as `needs_reauth` only once a use of its token finds it lost.
- No alert is configured. The web and mobile clients send no traces.
- Prometheus keeps 15 days, Loki and Tempo 7 days.
