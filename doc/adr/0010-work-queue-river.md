# ADR 0010: Work queue: River

- **Status**: Accepted
- **Date**: 2026-12-10
- **Deciders**: the group (team meeting of 2026-12-10); to be reviewed by the owner of ENG-ASYNC
- **Milestone**: MVP
- **Supersedes**: partially [ADR 0011](0011-architecture-microservices-grpc.md): only its "work queue" choice (Asynq on Redis). The rest of ADR 0011 stands.
- **Superseded by**: -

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
