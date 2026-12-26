# ADR 0006: Hooks: detection, scheduling and deduplication of events

- **Status**: Proposed, to be validated by the group
- **Date**: 2026-12-01
- **Deciders**: raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), to be confirmed in session
- **Investigation lead**: Chezrush (`docs/en/plan/questions-architecture.md`)
- **Supersedes**: -
- **Superseded by**: -
- **Updated**: 2026-12-14, completed by [ADR 0010](0010-work-queue-river.md); what is built is in the last section

## Why this decision deserves an ADR

The subject asks for it explicitly: "*How events are identified, scheduled and persisted is an
architectural decision to document and defend.*" Hooks trigger workflows with no client
open, and must never treat the same occurrence as a new event. A mistake here
produces duplicate reactions at third parties (emails sent twice, duplicated issues), and these
effects cannot be undone.

## Context

- Third-party services offer either an API to query (polling), or webhooks, or both.
- The product runs locally with Docker Compose: it is not necessarily reachable from the Internet,
  so incoming webhooks cannot always be used.
- Proposed persistence: PostgreSQL (`docs/en/persistence/choix-techno-persistance.md`).
- **SYS-K8S is selected**: several instances of the server will run at the same time and must never
  take the same hook.
- **ENG-ASYNC is selected**: the execution of workflows must go through "*an existing broker or job
  queue*" and separate workers (see the revision below).
- A database restore moves the cursors back. SYS-BACKUP is not selected, but a
  restore remains possible and its effect must be known.

## Real alternatives

| Option | For | Against, *for this project* |
|---|---|---|
| **A. Scheduled polling in the Go server + one cursor per hook + deduplication table** | Works everywhere, including locally with no public URL. A single component (PostgreSQL) | Latency equal to the polling interval. Consumes the API quotas of third parties |
| **B. Incoming webhooks only** | Real time, no quota consumed | Needs a public URL (tunnel) for the local demo. Not every service offers them. Deduplication is still needed (third parties resend) |
| **C. External message queue (Redis Streams, NATS) + workers** | Decoupling, recovery after a failure | One more component to operate and back up. Does not solve deduplication on its own. Oversized for the targeted volume |

## Proposed decision

**A by default, B as a complement for the services that allow it.** Both feed the **same**
deduplication entry point.

1. **Identification**: each occurrence has a key `(hook_id, external_event_id)`. The external id
   is supplied by the service (id of the mail, the issue, the file). Failing that, it is a stable
   hash of the fields that identify the occurrence, chosen per connector and documented in its code.
2. **Persistence**: table `hook_events` with `UNIQUE (hook_id, external_event_id)`. Insertion is done
   with `INSERT … ON CONFLICT DO NOTHING`, and the run is created **only if** the row is new,
   **in the same transaction** that moves the hook cursor forward.
3. **Scheduling**: a scheduler in the server takes the due hooks with
   `SELECT … FOR UPDATE SKIP LOCKED`. Two instances therefore never take the same hook at the same
   time. The interval is configurable per connector, with a timeout per third-party call (QS-02).
4. **Restore**: the `hook_events` table is backed up **with** the cursors. On the first pass
   after a restore, the events already seen are still refused by the uniqueness constraint.
   **Accepted limit**: the events that happened between the backup and the restore will be processed
   on the first pass. This is intended behaviour (they had never been processed), to be documented.
5. **Retention**: purge of `hook_events` older than a window per connector (proposed: 30 days),
   provided the service cursor guarantees they will not come back. Value **to be validated**.

## Expected revision: the ENG-ASYNC work queue

This ADR was written before the group selected ENG-ASYNC, and it rules out option C ("oversized").
ENG-ASYNC changes that finding **for execution**, not for detection:

- **detection** stays as described above (polling and webhooks, deduplication by
  uniqueness constraint);
- when an occurrence is new, the hook **queues a run** instead of running it itself. The
  queue is an existing component, and separate workers consume it (stop and restart without loss,
  capacity set by configuration);
- the choice of the queue (a PostgreSQL-backed queue, Redis Streams, NATS JetStream) will be the subject of a **dedicated
  ADR**, after gab's spike. This ADR will then be replaced, or completed, citing it.

## Accepted consequences

- **Positive**: a single infrastructure component. An "at most once per occurrence" guarantee
  carried by a database constraint, testable by replay (QS-04). Compatible with several instances.
- **Negative**: detection latency depends on the polling interval. Third-party API quotas
  must be monitored. The fallback hash must be chosen carefully for each connector.
- **With option B alone**: the demo would need a public tunnel, and a service with no webhook could
  not have an Action.
- **With option C**: Docker Compose would gain a Redis or NATS container to back up and
  monitor, and deduplication would still have to be written on the consumer side.

## Evidence

- Uniqueness constraint demonstrated in the persistence spike: `docs/en/persistence/spike/`.
- To do: replay of a batch of events, then restore and replay (tasks in `docs/en/plan/taches.md`).

## Update of 2026-12-14: what is built

The status stays proposed: the repository records no acceptance by the group.

The revision announced above is done: [ADR 0010](0010-work-queue-river.md) puts the queue (River) in
PostgreSQL. It completes this ADR without changing how events are detected, and no separate broker was
added.

**Built** in `server/internal/engine`:

- **Identification**: `hook_events` is unique on `(hook_id, external_id)`, and an event without an id is
  refused. The id is the GitHub issue id, the Spotify track and date of the like, or, for a track being
  played, a counter kept in the cursor. No connector hashes fields.
- **One transaction** stores a new event, its run and the first step job, and moves the cursor
  (`ingest/ingest.go`, `poll/poll.go`). A cursor moved by someone else meanwhile is detected by
  `cursor_version`, and the poll starts again.
- **Planning**: the `engine scheduler` process claims due hooks with `FOR UPDATE SKIP LOCKED` and queues
  one unique poll job per hook, with one attempt. `engine worker` then calls `connector`, outside any
  transaction and with a deadline (`ENGINE_CONNECTOR_TIMEOUT`).
- **First poll**: it only records where the source stands. Enabling a workflow again, or changing its
  trigger, resets the cursor, so what happened in between is not replayed. The next poll is then due within
  30 seconds, not sooner, so that toggling a workflow cannot force polls; events count from that poll.
- **Tests**: `TestSameEventTwentyTimesConcurrentlyCreatesOneRun` (ingest),
  `TestTwoSchedulersNeverClaimTheSameHook` (scheduler), `TestFirstPollOnlySetsTheBaseline` (poll).

**Not built, or different from the proposal**

- **One interval for every hook** (`ENGINE_POLL_INTERVAL`, one minute). The manifests declare one per
  action (10 s for a track being played) and it is validated, but `engine` does not apply it: a track
  that starts and ends between two polls is missed.
- **Webhooks** (option B) are not implemented: see [ADR 0017](0017-service-identity-and-webhooks.md).
- **No purge** of `hook_events`. Runs refer to them and a finished run cannot be deleted, so a purge
  needs the retention role of the contract (section 9) first.
- **No backoff on a rate limit**: a failed poll waits for the next interval, whatever delay the provider
  asked for.
- **Restore**: replay after a restore is not tested.
- **Hard stop of a worker during a poll**: the job stays "running" and holds the unique key of its hook
  until River rescues it, about three minutes later by default
  ([ADR 0010](0010-work-queue-river.md)). That hook is not polled meanwhile.
