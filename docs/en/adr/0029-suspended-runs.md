# ADR 0029: Suspended runs: the wait of a human review is a row, not a job

- **Status**: Proposed, to be confirmed by the group
- **Date**: 2026-12-30
- **Deciders**: jerem (owner of AI-REVIEW); the group has yet to confirm
- **Milestone**: Final Product (implemented: suspending, #345, answering, #346, and the deadline, #347)
- **Supersedes**: - (it details decision 7 of [ADR 0003](0003-modele-moteur-workflows.md))
- **Superseded by**: -

## Context

A `review` node stops a run until its user approves or rejects a value (AI-REVIEW). The wait lasts from one
minute to 30 days. The subject asks that nothing after the node runs, that the run survives a restart of the
server, and that a review without an answer reaches a configured state after its delay.

The engine runs one job per step ([ADR 0010](0010-work-queue-river.md)): a worker executes a node, stores its
result and queues the next one in the same transaction. A worker handles ten jobs at a time by
default (`ENGINE_WORKER_CONCURRENCY`), and an interrupted job is delivered again.

## Alternatives

| Option | For | Against, for this project |
|---|---|---|
| **The job waits**: the worker keeps the step until the answer | Nothing new to store | Each review holds a worker slot for up to 30 days, so ten of them stop every other run of that worker. A restart interrupts the wait and delivers the job again |
| **A delayed job is the wait**: the next step is queued for the deadline, and an answer brings it forward | The queue already delays the retries | The state of the review lives in the arguments of a job, which only the queue may read (ADR 0010): listing the reviews of a user, or refusing a second answer, would need a table anyway |
| **A workflow engine** such as Temporal, with its signals | Made for long waits | A second engine and its database next to ours; ADR 0003 already rejected it for this project |
| **A row is the wait**: the run is `suspended` and nothing is queued | Survives a restart because it is only data; costs no worker; can be listed and locked | Something else must act at the deadline |

## Decision

**The wait is a row of `engine.reviews`.** When a run reaches a review node, one transaction:

1. stores the step as `running`, with the value to review in its inputs and no end date;
2. inserts the review: the run, the node and the one after it, the user, the value, the deadline, and what
   happens without an answer;
3. marks the run `suspended`.

It queues nothing. The next node has no job and no row in `run_steps`, so it cannot run.

- **The value is stored after its references are replaced.** What the user reads is what the next nodes
  receive if they approve it. A missing value fails the run with `template.missing_value`, as for a reaction.
- **The deadline is stored as a date**, computed once from the delay of the node, so a restart does not
  extend it. Without an answer the review ends `expired` by default, or `rejected` or `approved`, as the node says.
- **The step has no `suspended` status of its own.** The run says it, and the clients show such a step as
  waiting. A new step status would change the contract for the same information.
- **A review belongs to the record of its run**: a trigger refuses to change it once the run is finished, so
  an answer is written before the run ends.

**The answer is one transaction, made by the API (#346).** It locks the run, writes the decision in the review
and the outputs in the step, then queues the next node (approval) or ends the run as `rejected` (refusal). The
worker stored the next node when it suspended the run, so an answer needs neither the workflow service nor a
worker. The alternative was a job that finishes the review step in the worker, which has the graph: the answer
would then be accepted before the run moves, and a refusal could still fail. The price is that a refusal does
not record the steps it skips: `gateway` deduces them, as it does for a graph that could not be read.

**The scheduler applies the deadline (#347).** At each tick (5 seconds by default) it lists the pending reviews past
their date and ends each one in its own transaction, the same as for an answer. This record first planned one job
per review, scheduled for `expires_at`. The sweep was preferred:

| | One scheduled job per review | A sweep by the scheduler (chosen) |
|---|---|---|
| It fails several times | The queue discards the job, and the run stays suspended for good | The next tick tries again |
| Reviews opened before this change | A job must be added for each | Found like the others |
| Review answered early | Its job stays in the queue, up to 30 days | Nothing is left |
| Delay after the deadline | The queue also looks for due jobs at an interval | One tick at most |
| Cost | One more kind of job | One indexed query per tick |

Several schedulers may run: they may list the same review, and the lock of its run leaves it to one of them. A
review that cannot be ended is logged and does not hold the others.

## Consequences

**Positive**

- A suspended run adds two rows and holds no worker, whatever the length of the wait.
- A job delivered twice finds the step already recorded and changes nothing: one review per run and node, which
  a unique constraint also guarantees.
- Two answers lock the same run, so only one of them wins. The deadline takes the same lock.
- A replay reuses the approval: the user is not asked twice for the same value.

**Negative, accepted**

- A review ends up to one tick after its deadline, and later if the scheduler is stopped. Meanwhile an answer is
  refused, so the result does not depend on that moment.
- Without an answer, `approved` lets a value through that nobody read. It is a choice of the author of the workflow,
  never the default, and `decidedBy: timeout` tells it apart.
- The duration of a run counts from its creation to its end, so it will include the wait: the durations in the
  metrics and in the activity page will grow with the reviews.
- The value to review is personal data, kept in `reviews` as well as in the steps. It is deleted with its run,
  under the same limits (SEC-GDPR, [ADR 0026](0026-persistence-as-built.md)).

## Verification

- `TestAReviewSuspendsTheRun` ([`review_test.go`](../../../server/internal/engine/step/review_test.go)): the run is
  `suspended`, the next node has no step and no job, and a job delivered again changes nothing.
- `TestASuspendedRunSurvivesARestart` ([`review_test.go`](../../../server/internal/e2e/review_test.go)): through the
  real services, the worker is replaced while a run is suspended. The new one executes another run, and the first
  is still suspended with its value.
- `TestAReviewIsAnsweredAfterARestart` (same file): the answers are taken while the worker is stopped. Once
  restarted, it sends the edited text of the approved run, and nothing for the rejected one.
- `TestOnlyOneOfTwoAnswersWins` ([`decide_test.go`](../../../server/internal/engine/step/decide_test.go)): an approval
  and a refusal sent together, one of them gets `ErrReviewDecided`.
- `TestAReviewWithoutAnAnswerExpiresAfterARestart` (end to end): the deadline passes while the scheduler is stopped,
  and the run ends `expired` once it starts again.
- `TestTheAnswerOrTheDeadlineWins` ([`expire_test.go`](../../../server/internal/engine/step/expire_test.go)): an answer
  and two schedulers at the same time, one decision.
- `TestReviewsOfAFinishedRunCannotChange`
  ([`migrations_test.go`](../../../server/internal/engine/store/migrations/migrations_test.go)).

## Related ADRs

- [ADR 0003](0003-modele-moteur-workflows.md): engine model and run states
- [ADR 0010](0010-work-queue-river.md): the queue that runs the steps
- [ADR 0025](0025-workflow-graph-storage.md): the engine as built
