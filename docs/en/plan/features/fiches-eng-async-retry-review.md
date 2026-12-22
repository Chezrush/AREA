# Sheets of the selected features: ENG-ASYNC, ENG-RETRY, AI-REVIEW

Document of the **Plan** milestone (01/12/2026). It complements [`fiches-sec.md`](fiches-sec.md) and
[`fiches-sys-ai-eng.md`](fiches-sys-ai-eng.md) for the three selected features that had no sheet
(selection: [`../selection-features.md`](../selection-features.md), decided on 2026-12-01).

- Source: `area-additional_features.pdf` and `area-project.pdf`. The verbatims and acceptance criteria are copied **as they are** (in English).
- Everything that is not a quotation is a **proposal** from the team: tables, endpoints, commands, tools, costs and milestones may change.
- Milestones: **MVP** = 14/12/2026 (observable progress on at least one third of the selected points), **Final** = 17/01/2027 (every criterion observable).
- Stack: Go server (ADR 0001, accepted), Expo mobile client (ADR 0002, accepted). PostgreSQL (ADR 0004), the engine model (ADR 0003) and hooks (ADR 0006) are **proposed**, not yet accepted.
- Costs in person-days (p-d), tests and documentation included.

---

## ENG-ASYNC: Asynchronous execution (3 points)

**Client verbatim**: "A slow partner must not hold the whole product hostage or lose work."

**Restated need (proposal)**: triggering a workflow (hook, API call) only records a job in a queue.
Workers, processes separate from the application server, pick up this work and run the nodes. A slow
third-party Service only occupies one worker, bounded by a documented timeout, and the pending work
survives the workers being stopped.

**Acceptance criteria**

1. Workflow execution continues outside the request that triggered it, which answers before the work is finished.
2. An existing broker or job queue carries pending work, and the choice is justified.
3. A worker separate from the application server can be stopped, work queued, then restarted without losing that work.
4. Third party waits are bounded by documented timeouts.
5. Worker capacity can be changed through configuration rather than source modification.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Manual trigger endpoint (in the OpenAPI) that answers `202` with the run identifier; the run then goes from "pending" to "finished" in the history | MVP |
| 2 | Existing queue (option to be chosen, see dependencies); justification in an ADR that revises ADR 0006 | MVP (ADR); Final |
| 3 | Separate `worker` service in Docker Compose: `docker compose stop worker`, triggers, `docker compose start worker`, then all the runs execute | Final |
| 4 | Timeout per third-party call (`context.WithTimeout` on the Go side), values documented in `doc/`; demonstration with a slow fake Service | MVP (mechanism); Final (doc) |
| 5 | Number of workers and concurrency per worker as environment variables (documented in `.env.example`); `docker compose up --scale worker=N` | Final |

**Dependencies and synergies**

- **Criterion 2**: "*An existing broker or job queue carries pending work*". ADR 0006 (proposed) rules out
  option C "External message queue (Redis Streams, NATS) + workers" ("Oversized for the targeted
  volume"). **ADR 0006 must therefore be revised** (new ADR) for the work queue. Event detection and
  deduplication (`hook_events`, `ON CONFLICT DO NOTHING`) remain valid.
- **Options to compare, no choice made**: a job queue backed by PostgreSQL (for example River, for Go),
  which adds no component to operate; a dedicated broker (Redis, NATS), which adds a container to monitor
  and back up. The criterion says "*existing*": a queue written by the team is not acceptable.
- **ENG-RETRY**: independent (see its sheet), but both touch the executor and are designed together
  by the same owner.
- **SYS-K8S** (val): the workers are the natural component to scale (separate Deployment,
  number of replicas in configuration). Multi-instance hooks rely on `SKIP LOCKED` (ADR 0006).
- **SYS-OBS** (val): each run executed by a worker writes its record to the same store; the
  waiting time in the queue can be a metric.
- **AI-REVIEW** (jerem): a suspended run must not occupy a worker; resuming after approval
  puts a job back in the queue.

**Cost**: 5 to 8 p-d. **Risk: medium to high.** 3 points lost if a single criterion is missing; ADR
revision to be done early; two processes to deploy (Compose and K8S); tests of recovery after a stop.

**MVP feasibility**: partial (answer before the work is finished, timeouts, queue ADR). The separate
worker stopped then restarted is aimed at the Final.

**Educational justification**: it is the direct answer to the base requirement "a slow third-party Service does not
block the rest". It forces us to compare real existing components (queue on PostgreSQL versus
broker), which is the architect role asked for.

**Owner**: gab.

---

## ENG-RETRY: Retries and idempotency (2 points)

**Client verbatim**: "Transient errors should recover without performing the same side effect four times."

**Restated need (proposal)**: a node that fails transiently is retried a bounded number of times with
a growing delay. A REAction with a side effect (sending a message, creating an issue) carries an
idempotency key that prevents the effect from being produced twice. An exhausted run goes to a dead
letter store, which can be inspected and replayed.

**Acceptance criteria**

1. Failed nodes are retried automatically a bounded number of times with growing delays, stated before the evaluator provokes a failure.
2. Retries do not require a broker, and this requirement never requires ENG-ASYNC.
3. A side effecting REAction is protected against duplicate effects during retry, and the mechanism is explained.
4. Exhausted work is retained in a dead letter store from which it can be inspected and replayed.
5. The evaluator removes the cause of failure and replays a dead lettered run successfully.
6. The retry policy, attempts and delays are configuration.
7. The group explains how retry, persistence and idempotence depend on each other in its architecture.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Announced policy (for example 3 attempts, exponential backoff); fake Service that returns `503`; each attempt visible in the run steps (`run_steps`, ADR 0003) | MVP |
| 2 | Retries driven by the executor and the state persisted in the database, without a broker; checkable by disabling ENG-ASYNC | MVP |
| 3 | Idempotency key per (run, node) passed to the Service when it accepts one, otherwise the effect is recorded before retrying; explanation in `doc/` | Final |
| 4 | Dead letter table (run, node, last error, attempts); web view and replay endpoint in the OpenAPI | Final |
| 5 | Demo: the fake Service becomes healthy again, the evaluator replays the run, which ends in success | Final |
| 6 | Number of attempts, initial delay, factor and cap as environment variables, documented in `.env.example` | MVP |
| 7 | Dedicated section in the doc of the workflow model and failure semantics | Final |

**Dependencies and synergies**

- **Criterion 2**: "*Retries do not require a broker, and this requirement never requires ENG-ASYNC.*"
  ENG-RETRY can therefore be observable at the MVP before the ENG-ASYNC queue.
- The base requires **documented failure semantics**: ENG-RETRY makes them precise (transient failure,
  definitive failure, dead letter). To be aligned with ADR 0003 (run in `failed`, step in `missing_value`).
- **Criterion 7**: the persistence of each step (ADR 0003, ADR 0004) makes resuming possible;
  idempotence makes the retry safe. With ENG-ASYNC, a queue that redelivers a job has the same need
  for idempotence.
- **SYS-OBS** (val): the attempts and dead letters appear in the run store; the failure
  rate must not count a replayed run twice (to be specified).
- **SEC-GDPR** (raph): the dead letters contain node inputs, hence personal data
  to be covered by the export and the deletion.

**Cost**: 4 to 6 p-d. **Risk: medium.** Idempotence depends on each third-party Service (not all accept
a key); the replay must avoid retriggering effects that were already produced.

**MVP feasibility**: partial (bounded and configurable retries on a fake Service, without a broker).
Dead letters, replay and explanation at the Final.

**Educational justification**: it links persistence, engine and third-party Services, and
turns the failure semantics of the base into a demonstrable mechanism.

**Owner**: gab.

---

## AI-REVIEW: Human validation (2 points)

**Client verbatim**: "Your product may draft the answer, but one of my people approves it, and I want to know what happens when nobody does."

**Restated need (proposal)**: a "review" node type suspends the run and records the value
produced by the previous node. A human approves it (possibly after editing it), rejects it,
or does not answer: after a configurable delay, the run reaches a configured terminal state. The web lists
the reviews and lets the user act; the mobile only lists them.

**Acceptance criteria**

1. A review node suspends the run, and nothing placed after it executes.
2. A suspended run survives a restart of the application server.
3. The web client lists pending reviews with the value produced before them, and an approval resumes the chain.
4. A value edited before approval is what the following nodes receive through the ordinary key path mechanism.
5. A rejected review ends the run as rejected, distinguishable from failed.
6. An unanswered review reaches the configured terminal state after the configured delay, which the evaluator sets to one minute.
7. The mobile client lists pending reviews, and acting on them is web only.
8. The node makes no model call and is demonstrated on a chain producing a constant value. AI-NODE is not required.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | "Suspended" run status in the database; the steps after the review node stay absent from `run_steps` | MVP |
| 2 | `docker compose restart server`, then the review is still listed and can be approved (state in the database, ADR 0004, not in memory) | Final |
| 3 | Web "Pending reviews" screen (value displayed); approval through an endpoint described in the OpenAPI | Final |
| 4 | The edited value is published as a declared key of the review node, read by `{{ node_<id>.<key> }}` (ADR 0003) | Final |
| 5 | Terminal status `rejected` distinct from `failed` in the run model (ADR 0003 to be completed) and in the history | Final |
| 6 | Delay and terminal state in the node configuration; deadline checked by a scheduler on the server side; the evaluator sets 1 min | Final |
| 7 | Read-only Expo mobile screen (ADR 0002), without an action button | Final |
| 8 | Demo on a chain trigger → constant value → review → REAction; no model call | Final |

**Dependencies and synergies**

- **Criterion 8**: "*AI-NODE is not required.*" No model call and no AI provider.
- **ADR 0004** (persistence): the suspended run, the value and the deadline are in the database, otherwise criterion 2
  fails.
- **ADR 0003** (engine): add the "suspended" and `rejected` statuses to the run model, distinct from
  `failed`, and the resumption of a run from a node.
- **ADR 0002** (Expo mobile): the mobile already lists the workflows and their activity; the list of pending
  reviews is added to it, without action (the mobile does not drive the reviews).
- **ENG-ASYNC** (gab): resuming after approval can go through the queue; the suspended run does not occupy
  a worker.
- **SYS-OBS** (val): the suspended, approved, rejected or expired run is traced in the same run store.
- **SYS-K8S** (val): with several replicas, the review deadline must be handled only once
  (same `SKIP LOCKED` mechanism as the hooks, ADR 0006).
- **SEC-GDPR** (raph): the values under review are personal data to be covered by the export and the
  deletion.

**Cost**: 4 to 6 p-d. **Risk: medium.** Touches the engine (suspension, resumption), the web and the mobile;
the expiry must stay correct after a restart.

**MVP feasibility**: partial (node that suspends the run, persisted status). Web and mobile screens,
expiry and `rejected` at the Final.

**Educational justification**: it forces us to design a long-lived, persistent and resumable run state,
and to split the roles between web (action) and mobile (consultation), as the base requires.

**Owner**: jerem.

---

## Summary

| ID | Points | Domain | Cost (p-d) | Risk | MVP-able | Dependencies / synergies | Owner |
|---|---|---|---|---|---|---|---|
| ENG-ASYNC | 3 | software engineering | 5-8 | medium to high | partial | existing queue or broker: revision of ADR 0006; SYS-K8S (workers), SYS-OBS | gab |
| ENG-RETRY | 2 | software engineering | 4-6 | medium | partial | neither broker nor ENG-ASYNC (criterion 2); failure semantics of the base; SYS-OBS, SEC-GDPR | gab |
| AI-REVIEW | 2 | AI | 4-6 | medium | partial | no AI-NODE; ADR 0002, 0003, 0004; SYS-OBS, SYS-K8S, SEC-GDPR | jerem |

Reminder from the subject: M = 4, so D ≥ 8; a feature only counts if **all** its criteria are
observable; the selection can be revised only once, at the MVP.
