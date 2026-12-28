# ADR 0010: Work queue: River

- **Status**: Accepted
- **Date**: 2026-12-10
- **Deciders**: the group (team meeting of 2026-12-10); to be reviewed by the owner of ENG-ASYNC
- **Milestone**: MVP
- **Supersedes**: partially [ADR 0011](0011-architecture-microservices-grpc.md): only its "work queue" choice (Asynq on Redis). The rest of ADR 0011 stands.
- **Superseded by**: -
- **Updated**: 2026-12-14, result of the verification (last section); the decision does not change
- **Updated**: 2026-12-28, `identity` has its own queue (last section); the decision does not change
- **Updated**: 2026-12-21, Redis is now used by the gateway; run metrics and the Google idempotency (last section); the decision does not change

## Context

ENG-ASYNC requires that workflows run through an existing broker or job queue, with workers separate
from the API. ADR 0006 and ADR 0003 add: delivery is at least once, every handler is idempotent, and
detecting an event, creating its run and enqueuing the first step must not be able to half-happen
(contract section 18). The whole back end is Go (ADR 0001).

ADR 0011 had picked Asynq on Redis and asked for a comparison with River; this ADR is that
comparison. Asynq stores its queue only in Redis, so Redis would become the source of truth for
pending work and would need durable persistence (AOF) to be trusted. The code contract keeps Redis
for caches and rate-limit counters only (section 1.10): anything lost with Redis must be
recomputable.

## Alternatives

| Option | For | Against, for this project |
|---|---|---|
| **Asynq** (Redis) | Familiar (BullMQ-like), retries, scheduled and unique tasks | Enqueuing cannot join the PostgreSQL transaction that writes the event and the run: a crash between the two loses the work or creates a ghost run, so an outbox table and a relay become necessary. Redis becomes a source of truth, against contract section 1.10. Go only. v0.x |
| **NATS JetStream** | Mature, light, any language, CNCF | Same transaction gap as Asynq. Retries with growing delays, dead-letter handling and uniqueness are ours to build on acknowledgements. One more stateful component to run |
| **RabbitMQ** | Very mature, any language | Heaviest to run; retries and dead letters are configured with exchanges and TTLs; same transaction gap |
| **A hand-written table with `FOR UPDATE SKIP LOCKED`** | No dependency | Not "an existing queue" as ENG-ASYNC asks; retries, scheduling and uniqueness would all be ours |
| **River** (PostgreSQL) | Insert in the same transaction as the business data; unique jobs; retries with backoff; scheduled and periodic jobs; discarded jobs act as the failed-jobs list; no new component | v0.x API; adds load on PostgreSQL; Go workers only |

## Decision

**River, with the `riverpgxv5` driver, reached only through the `internal/platform/queue` interface**
(contract section 1.7). Engine code never imports River. Jobs live in the `engine` schema, owned by the
`engine` role. Redis stays a cache and a rate-limit counter store; losing it loses no work.

The interface exposes: enqueue inside a caller-supplied transaction, a uniqueness key, a delay, and
worker registration with a configurable concurrency. Other services never enqueue directly.

## Consequences

**Positive**

- The event, the run and its first job are written in one transaction: either all exist or none does.
- No additional infrastructure; one backup and one recovery story, the same PostgreSQL as the rest
  of the data (ADR 0004).
- Redis no longer needs durable persistence (no AOF requirement): it holds caches and rate-limit
  counters that can be rebuilt, and losing it loses no work.
- Retry delay, attempt count and uniqueness come from configuration or the database (contract section 18).

**Negative, accepted**

- River is 0.x: minor releases may break its API, so the version is pinned in `go.mod` and upgraded
  on purpose. The `platform/queue` interface limits the blast radius to one package.
- The queue adds read and write load on PostgreSQL (polling, notifications, row churn, vacuum). It is
  small at our volume but must be measured (SYS-OBS metrics: queue depth, job latency).
- Workers are Go only. A non-Go consumer would need another ADR (NATS JetStream is the likely candidate).
- River brings its own schema migrations; they must be committed as goose migrations (contract
  section 9). The exact mechanism is settled in FND-4.

## Verification and limits

No measurement is published with this ADR. The acceptance check is the ENG-ASYNC scenario: enqueue
work, stop the worker, restart it, observe that nothing is lost and nothing runs twice. It becomes an
automated test in FND-4, and this ADR is updated with the result.

Revisit if a non-Go consumer appears, or if PostgreSQL load from the queue shows up in the metrics.

## Update of 2026-12-14: result of the check

**The check announced above is now a test**, `TestAStoppedWorkerLosesNoWork`
(`server/internal/e2e/worker_test.go`). It runs `connector`, `workflow` and `engine` on a real
PostgreSQL with River and fake providers, stops the worker while a step waits for its next attempt,
opens new issues, then starts it again. It expects every run to succeed, with one message and one
comment per issue. CI runs it with the server tests; locally it needs Go and Docker:

```sh
cd server && go test -race -count=1 -run TestAStoppedWorkerLosesNoWork ./internal/e2e
```

**Built**: `internal/platform/queue` (River in `riverq`, an in-memory double in `memq`), River migrations
committed as goose files, and two job kinds, `engine.step` (unique by run, node and attempt) and
`engine.poll` (unique by hook). Workers are registered through the implementation, not through the
interface. There are two levels of retry: River replays a job after an internal error
(`ENGINE_JOB_MAX_ATTEMPTS`), and `engine` queues a new attempt after a transient provider error
(`ENGINE_STEP_MAX_ATTEMPTS`).

**Limits**

- The test stops the worker **cleanly**. The jobs of a killed worker are rescued later: see the update of
  2026-12-25.
- Delivery is at least once. A crash after a provider accepted a reaction and before `connector` stored
  the result can repeat it: GitHub, Discord and Spotify declare `idempotency: none`.
- A job that River discards after its last attempt leaves its run unfinished: nothing reconciles it.
- The queue metrics (depth, job latency) are not exported yet, so the load on PostgreSQL is not measured.
- No service connects to Redis yet: it runs in Compose, for the caches and counters to come.

## Update of 2026-12-21: Redis, idempotency and metrics

The decision stands: River behind `internal/platform/queue` (the only package that imports it), Asynq
gone, and the event, the run and its first job written in one transaction (`ingest.go` enqueues with
`EnqueueTx` inside the transaction of `Record`).

- A service now connects to Redis: `gateway` keeps its rate-limit counters there (#203,
  `server/cmd/gateway/main.go`, `server/internal/gateway/ratelimit/redis.go`). This replaces the last
  limit above. Redis still holds only counters that can be rebuilt, never work.
- Compose still starts Redis with `--appendonly yes` (`compose.yaml`), so that counters survive a restart.
  It is a convenience, not a requirement of the decision.
- Google (#205) declares `idempotency: native`; GitHub, Discord and Spotify still declare `none`.
- The queue metrics (depth, job latency) are still not exported. #206 only adds run metrics
  (`area_runs_total`, `area_run_duration_seconds`), see [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md).

## Update of 2026-12-25: two queues and a shorter rescue

- **Polls and steps no longer share their workers.** Polls go to the River queue `poll`
  (`ENGINE_POLL_CONCURRENCY`), steps stay in the default queue (`ENGINE_WORKER_CONCURRENCY`). A slow
  provider can fill the poll workers, not those of the steps. Polls queued in the default queue by an
  earlier version are still worked. An earlier version does not read the `poll` queue: before going back
  to one, let that queue empty, or its hooks stay silent.
- **A killed worker loses minutes, not an hour.** The job timeout is computed from the timeouts of the
  calls (`Config.queue` in `server/internal/engine/app/app.go`), 1 min 45 s by default, and River rescues a
  job still "running" one minute later. A step then runs again; a poll, which has one attempt, is
  discarded and the scheduler queues the next one.
- **Tests**: `TestAFullQueueDoesNotBlockAnother`, `TestJobsOfAKilledWorkerAreRescued` (riverq, the kill is
  simulated in the job table), `TestWorkerRunsPollsOfBothQueuesAndSteps` (app).
- **Limits**: providers still share the poll workers, so a slow one delays the polls of the others, and
  slow reactions still delay other steps. No limit applies per user.

## Update of 2026-12-28: the queue of `identity`

`identity` now enqueues and works jobs: the e-mail of an identity event (#675, ADR 0027). This
replaces "other services never enqueue" and "jobs live in the `engine` schema" in the decision. It has
its own River tables, in the `identity` schema under the `identity` role
(`server/internal/identity/store/migrations/`), still goes through `internal/platform/queue`, and no
service reads the queue of another.
