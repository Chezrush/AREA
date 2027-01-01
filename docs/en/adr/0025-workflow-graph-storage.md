# ADR 0025: Workflow graph storage and engine model as built

- **Status**: Proposed, to be confirmed by the group
- **Date**: 2026-12-21
- **Deciders**: the group, to be confirmed in session
- **Milestone**: MVP
- **Supersedes**: [ADR 0003](0003-modele-moteur-workflows.md) in part: its storage model (decision 1), its node type registry (decision 8) and the run states of decision 7 that are not built
- **Superseded by**: -

## Context

[ADR 0003](0003-modele-moteur-workflows.md) proposed a bounded graph checked on save, stored as `nodes` and
`edges` tables. [`persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md) § 5 went further: one row per node, so that
partial unique indexes and foreign keys enforce one trigger, one condition and no merge, and it rejected
"one JSONB document per workflow" because the database would guarantee none of these rules.

The code does something else. Since #92 (WFL-1, commit `6d93e96`, PR #152, 2026-12-13):

- [`workflow_init.sql`](../../../server/internal/workflow/store/migrations/20261213200000_workflow_init.sql)
  creates `workflows` and `workflow_versions`. Each save adds one version row whose `graph jsonb` holds
  the whole graph, encoded with `protojson` from the `Graph` message of `area.workflow.v1`
  ([`store.go`](../../../server/internal/workflow/store/store.go)). A trigger refuses any `UPDATE` of a
  version; a deferred foreign key requires the current version of each workflow.
- The database checks nothing inside `graph`. Every structural rule is Go code in
  [`workflow/validation`](../../../server/internal/workflow/validation/), run on create, update and `Validate`.
- The engine never reads the `workflow` schema. Each `engine.step` job calls `GetVersion` over gRPC with the
  run's `workflow_version_id`, finds its node by id and follows the edge of the chosen branch
  ([`step.go`](../../../server/internal/engine/step/step.go)). `run_steps` keys a step by `(run_id, node_id)`,
  where `node_id` is the id chosen by the client inside the graph. `SetHook` copies the trigger node id and
  its parameters into `engine.hooks`.

Contract § 9 allows `jsonb` "only for node configuration and step outputs". The graph column, and
`run_steps.inputs`, do not fit that sentence.

## Why this decision deserves an ADR

ADR 0003 calls its model "the most expensive decision to undo". The repository says three different things
today (ADR 0003, the contract, the schema), and [`architecture/README.md`](../architecture/README.md) § 10 has listed the gap as
open since the scaffold of 2026-12-11. A reader must find the model as built, and why.

**Why the schema diverged.** The repository does not record the reason. The note added on 2026-12-11
(commit `9381940`) only says that "the planned ticket for the `workflow` schema stores the graph as
`jsonb` in an immutable version. One must be chosen." Ticket #92 asks for "graph in JSONB, never updated"
with contract § 18 ("a workflow run always references an immutable workflow version") as its only context.
PR #152 says "Graph stored as `jsonb`, as the issue asks" and defers aligning contract § 9 and ADR 0003 to
a separate pull request. No ADR or changelog entry compares it with tables.
**To be confirmed by the author of the schema**: the likely reason is that a whole-graph document makes
an immutable version one insert and one trigger, matches the `Graph` message already exchanged by gRPC
and the API, and fits a validator that reads the whole graph anyway.

## Options considered

| Option | What it costs this project |
|---|---|
| **A. `nodes` and `edges` tables** (ADR 0003, persistence comparison) | Immutability means copying every node and edge row on each save, with a trigger per table. The validator still loads the whole graph, then needs it rebuilt from rows. Constraints cover only part of the rules (no cycle, references and parameter schemas stay in Go). Rejected *for this project* because the Go validator is the one source of the rules and is tested by table; constraints would duplicate a part of it. |
| **B. One `jsonb` document per immutable version** (as built) | No database guarantee on structure: a row written outside the application can hold any graph. The stored shape follows `protojson`, so renaming a proto field or enum value changes the stored keys. Queries by node need JSON path expressions. |
| **C. Hybrid**: the document as in B, plus a derived `version_nodes(version_id, node_id, kind, provider_id, component_id)` table written in the same transaction | Indexed queries by component, at the cost of a second write path to keep in step. No query needs it yet; it can be added later without touching B. |

## Decision

Option B, as built. A workflow version is one immutable row holding the whole graph as `jsonb`. The Go
validator is the only guard on structure. The engine reads a version only through `GetVersion` and refers
to nodes by their id in the graph. Changing a workflow adds a version; a run keeps the version it started with.

## Consequences

- **Contract § 9**: proposed amendment, not applied here: "`jsonb` is allowed only for node configuration,
  the inputs and outputs of a node (steps, trigger, events, executions) and the graph of an immutable
  workflow version (ADR 0025). A value read by a constraint, a join or a frequent filter stays in a column."
- **Query by node**: done on current versions, for example
  `jsonb_path_exists(graph, '$.nodes[*] ? (@.componentId == $c)', jsonb_build_object('c', 'send_message'))`
  joined on `workflows.version`. There is no index; a GIN index or option C comes when a query needs one.
- **Format changes**: a change of the stored shape means a migration that rewrites `graph`, which the
  version trigger forbids. It must disable the trigger inside the migration, or add versions instead.
- **Going back to option A**: a migration that expands every version into rows, `GetVersion` and the store
  rewritten, the validator unchanged. `run_steps.node_id` keeps working if node ids are kept as they are.
- [ADR 0020](0020-ownership-and-teams.md) (ownership) adds owner columns to `workflows` and saves a new version on transfer; it does not
  change how a graph is stored. [ADR 0026](0026-persistence-as-built.md) is written alongside this one.

**ADR 0003 stands for**: one trigger first and at least one reaction, with no maximum in the model (the validator refuses more than 100 nodes or 256 KiB, as a protection of the shared engine); at most one condition,
whose `true` and `false` edges end the workflow; no merge and no cycle; checks on save that return `422`
with the rule and the node; an empty branch allowed (the run ends `succeeded`, but no `branch_empty` step is
recorded); references `{{ trigger.<key> }}` and `{{ node_<id>.<key> }}` checked on save against keys a
node that always runs before publishes, replaced by substitution with no evaluation; a missing value fails
the step and the run with `template.missing_value`; the closed operators `equals`, `contains`, `gt`, `lt`,
`exists`; one step stored before the next is queued; execution outside the request by a work queue, which is
[ADR 0010](0010-work-queue-river.md) (River), not ADR 0006.

**Built differently**: retries. ADR 0003 retries an idempotent step a bounded number of times, then moves the
run to a dead letter store. The engine retries a step whose `connector` error is transient (`Unavailable`,
`DeadlineExceeded`, `Aborted`, or a provider rate limit), up to `ENGINE_STEP_MAX_ATTEMPTS` (3) attempts. The
first wait is `ENGINE_STEP_RETRY_DELAY` (30 s), multiplied by `ENGINE_STEP_RETRY_FACTOR` (2) each time and capped
by `ENGINE_STEP_RETRY_MAX_DELAY` (10 min); a longer delay asked by the provider wins (#98). Every reaction sends
the key `run_id:node_id` on each attempt. When attempts run out the step and the run are `failed` with their cause. Node types are not Go implementations in an engine registry: they are
provider manifests in `connector` (ADR 0015), called over gRPC (ADR 0011).

**Not built**: the human review node and the `suspended`, `rejected` and `expired` states (present in the
`CHECK` of `runs`, never set by any code); the dead letter store and replaying a failed run; the end state of
a review that gets no answer. No ticket covers them on 2026-12-21; #106 (freeze the feature selection for
the final product) is where the group decides whether AI-REVIEW and ENG-RETRY stay.

**Update, 2026-12-27**: the dead letter store (#341) and replaying a failed run (#342) are built. See items 16
and 21 of the [architecture](../architecture/README.md).

**Update, 2026-12-30**: the review node and the `suspended` state are built (#345), see
[ADR 0029](0029-suspended-runs.md). `rejected` is set since #346; `expired` is still never set (#347).

## Related ADRs

- [ADR 0003](0003-modele-moteur-workflows.md): engine model, superseded in part by this ADR
- [ADR 0006](0006-hooks-detection-deduplication.md): hooks, events and the run created in one transaction
- [ADR 0010](0010-work-queue-river.md): the work queue that runs the steps
- ADR 0011 (gRPC microservices), ADR 0015 (provider manifests), ADR 0020 (ownership), ADR 0026
