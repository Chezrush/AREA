# Architecture questions: one per member

- **Status**: each member presents theirs at the defence and may rephrase it
- **Date**: 2026-12-01
- **Requirement** (`area-project.pdf`, Documentation): "*At Plan, each member identifies at least one
  significant technical question to investigate or contribute to. By Final, each member must explain
  one architectural decision they materially contributed to.*"

Each question follows from the features the member is responsible for
([`selection-features.md`](selection-features.md)): the investigation feeds directly into an ADR and
the evidence of the feature. The corresponding tasks are in [`taches.md`](taches.md).

| Member | Question | ADR / feature | Investigation deadline |
|---|---|---|---|
| raph (gigabyteZ390) | How to stay secure without forcing the user to log in again all the time? | Trade-off scenario TC-01 (no ADR, group decision), SEC-AUTH | Spike before 05/12 (critical path of authentication) |
| gab | How to never lose or run a piece of work twice when a worker stops or a third party stops answering? | ADR 0006 hooks to be revised + work queue ADR, ENG-ASYNC, ENG-RETRY | Work queue spike early December, before the engine |
| jerem (R0GW1N) | How to suspend a run for an indefinite time while waiting for a human, without losing it on restart or breaking the references between nodes? | ADR 0003 engine (run states), AI-REVIEW, AI-PROMPT | Before the MVP, at the same time as the executor |
| val (Chezrush) | How to survive the loss of an instance without running a hook twice, and find afterwards what happened? | ADR 0006 hooks (`SKIP LOCKED`), SYS-K8S, SYS-OBS | Logs and traces from the MVP, multi-instance spike after the MVP |

---

## raph: security or session comfort?

- **Why it is significant for AREA**: the account gives access, by delegation, to the user's Google,
  Microsoft, GitHub… accounts. A stolen session is worth all these accesses. But a product that
  logs out every 15 minutes will not be used, especially on mobile. The two clients store the
  session differently.
- **Options considered**:
  1. opaque server session (httpOnly cookie on the web, secure system storage on mobile);
  2. short-lived access JWT + rotating refresh token with reuse detection;
  3. long-lived JWT without refresh (no revocation, to be demonstrated as unacceptable).
- **Investigation**: Go spike that implements 1 and 2. Measure the delay between "log out all
  devices" and the refusal of a request, replay of a stolen cookie. The React spike already shows an
  httpOnly cookie with no token in `localStorage` (`docs/en/web/spikes/react/README.md`).
- **Success measure**: targets of TC-01 and QS-01 ([`scenarios-qualite.md`](scenarios-qualite.md)).
- **Link with SEC-GDPR**: account deletion must revoke all sessions.

## gab: lose nothing, do nothing twice

- **Why it is significant**: an AREA workflow chains calls to slow or failing third parties.
  ENG-ASYNC requires that the work continues outside the request, in an existing queue, and survives
  the stop of a worker. ENG-RETRY requires bounded retries, without repeated side effects, and a
  replayable dead letter store. Both combine with the deduplication of hooks (ADR 0006): this is the
  most structuring question for the executor.
- **Options considered**: PostgreSQL-backed queue (a single component, transaction shared with the
  run state); Redis Streams; NATS JetStream. For idempotency: idempotency key supplied to the third
  party, or reaction declared non-retryable.
- **Investigation**: spike that enqueues 100 runs, kills the worker midway, restarts it, then
  counts the lost runs and the duplicate effects at a dummy third party. Measure the operational cost
  of each option in Docker Compose and in K8S.
- **Success measure**: 0 lost runs, 0 duplicates on the dummy third-party side (TC-05, QS-02).
- **Expected consequence**: revision of ADR 0006, which rejected an external queue before ENG-ASYNC
  was selected.

## jerem: suspend a run while waiting for a human

- **Why it is significant**: AI-REVIEW places a node that suspends the run until a validation.
  The run must survive a server restart, resume with the possibly modified value (through the
  normal reference mechanism `{{ node_x.key }}`), end as `rejected` (distinct from `failed`) or
  reach a terminal state after a configurable delay. This adds a state to the engine (ADR 0003) and
  touches both clients (the web acts, the mobile lists). AI-PROMPT raises a neighbouring question: a
  configuration versioned outside the code, re-read at each run.
- **Options considered**: run persisted in the `suspended` state and resumed by an event (the
  validation); deadline in the database picked up by the scheduler; or waiting carried by gab's work
  queue (delayed message).
- **Investigation**: spike on a chain that produces a constant value (no model call,
  as the criterion requires). Server restart during the suspension, delay set to 1 minute.
- **Success measure**: the run resumes after the restart, and the terminal state is reached at
  1 min ± 10 s.

## val: lose an instance without duplicates, and see what happened

- **Why it is significant**: SYS-K8S runs several instances. If two instances take the same hook,
  an Action triggers its reactions twice. SYS-OBS must make it possible to follow a run across the
  server, the workers and the third parties, without logging secrets (TC-03).
- **Options considered**: locking of hooks by the database (`SELECT … FOR UPDATE SKIP LOCKED`, ADR
  0006); leader election (Kubernetes lease); separate single-instance scheduler. For
  observability: structured logs with a correlation identifier, metrics, traces.
- **Investigation**: spike with 2 replicas on a local cluster, deletion of a pod during a wave
  of hooks, then counting of duplicate runs and of the recovery time.
- **Success measure**: 0 duplicates and recovery in under a minute (QS-11). A failed run
  can be found end to end by its identifier.
