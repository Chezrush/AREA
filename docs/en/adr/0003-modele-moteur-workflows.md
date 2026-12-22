# ADR 0003: Workflow engine model: a bounded graph validated on save

- **Status**: Proposed, to be validated by the group; partially superseded by ADR 0025
- **Date**: 2026-12-01
- **Deciders**: raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), to be confirmed in session
- **Milestone**: Plan
- **Supersedes**: -
- **Superseded by**: [ADR 0025](0025-workflow-graph-storage.md) in part

## Why this decision deserves an ADR

The engine is the heart of the product. Its model fixes the persistence schema, the format
exchanged with the web builder (OpenAPI contract), the failure semantics and the way a
new node type is added. Changing it after the MVP forces a migration of the workflows already saved and
a rewrite of the builder: it is the most expensive decision of the project to undo. It is also
asked for by the subject ("*the workflow model and failure semantics*" is part of the technical
documentation). The selected features ENG-RETRY, ENG-ASYNC and AI-REVIEW depend on it directly (section 7).

## Context (constraints of the subject, `area-project.pdf` section Workflows and section Data between nodes)

- Three node types: a **trigger** (the Action), **reactions**, at most **one
  condition** with **two successors**.
- A linear normal chain. No nested condition. Branches end the workflow and do not
  rejoin.
- A workflow with no condition, or with a single reaction, stays valid. The engine must demonstrate
  a useful workflow of at least 4 reactions, but the data model **must not** encode 4
  as a maximum.
- Structural validity is checked **on save**.
- Each node type declares the keys it publishes. A reference outside the declaration is refused on
  save. A value missing at run time is handled deterministically. Substitution
  **never evaluates** code supplied by the user.
- Points the subject does not fix (for example an empty branch) are left to the group, which
  must document them and apply them everywhere.

## Options considered

| Option | Description | For | Against, *for this project* |
|---|---|---|---|
| **A. Ordered list + terminal "fork" condition** | Ordered `nodes[]`. The condition node, if there is one, carries two sub-lists `then[]` and `else[]` of reactions | Very simple to validate and run. The "list of steps" builder follows directly from it | The number of node types is frozen in the structure. Adding a type with two outputs later forces a change of format |
| **B. Generic directed graph (nodes + edges) with validation rules** | `nodes` and `edges` tables, and a validator that enforces: 1 trigger, ≤ 1 condition, a tree with no merge | Same format for a canvas or a list builder. Extensible without migration | The validator is more complex and must refuse everything the graph allows in excess (cycles, merges): many cases to test |
| **C. Text DSL / external rules engine** (evaluated expressions, or an engine such as Temporal / n8n) | Workflows described by a language or delegated to an existing engine | Power, persistence of runs provided (Temporal) | Evaluating user expressions contradicts the requirement "never evaluates user-supplied code". An external engine adds a heavy component to operate in Docker Compose and hides the logic the subject asks us to defend |

## Proposed decision

**Restricted option B**, that is, a graph stored as nodes and edges, but
validated according to the rules of option A:

1. **Structure**: `workflow` → `nodes(id, type, kind ∈ {trigger, reaction, condition}, config)` and
   `edges(from, to, branch ∈ {next, true, false})`. No column or constraint limits the
   number of reactions.
2. **Validation on save** (Go server, save endpoint, `422` refusal with the
   rule that was broken and the node at fault): exactly 1 trigger, at the head. At most 1 condition,
   with exactly two edges `true` and `false`. Each node has at most one predecessor (no
   merge). No cycle. No node after a condition on the common trunk.
3. **Empty branch**: *proposed* = allowed (a branch with no reaction ends the run with the
   status `succeeded` and the step `branch_empty`). **To be validated by the group.**
4. **References between nodes**: syntax `{{ trigger.<key> }}` / `{{ node_<id>.<key> }}`. Each node
   type declares its output keys in the catalogue (the same as `about.json`).
   Saving refuses: an undeclared key, a reference to a node that is not an
   ancestor (for example the other branch). Substitution is a **string interpolation without
   evaluation** (no `text/template` with functions, no expressions).
5. **Value missing at run time**: *proposed* = the step fails with `missing_value` (name of
   the key), the run goes to `failed`, no following reaction is run. Alternative to
   decide: substitute an empty string. **To be validated by the group.**
6. **Execution**: sequential walk from the trigger. Each step is persisted
   (`run_steps`) before moving on to the next. The condition compares a published value with a
   literal using closed operators (`equals`, `contains`, `gt`, `lt`, `exists`). No
   free expression.
7. **Run states** (required by the selected features): `queued` → `running` → `succeeded` |
   `failed` | `rejected` | `expired`, with two intermediate states:
   - `suspended`: a human review node (AI-REVIEW) stops the run. Nothing that follows
     runs. The run is persisted and survives a restart. It resumes on approval with the
     value, possibly edited, passed on by the normal reference mechanism. A refusal gives
     `rejected`, distinct from `failed`. With no answer after the configured delay, the run goes to the
     configured terminal state (for example `expired`);
   - `retrying`: a step that fails transiently is retried a bounded number of times with
     increasing, configurable delays (ENG-RETRY). A REAction with a side effect is retried only if it
     is idempotent or provides an idempotency key to the third party. Once the attempts are used up, the run goes
     to a dead letter store, where it can be inspected and replayed.
   Execution itself happens outside the request, by workers fed from an existing work queue
   (ENG-ASYNC). The choice of that queue is the subject of a dedicated ADR (see ADR 0006).
8. **Extensibility**: a node type is an implementation of a Go interface (declaration of the
   parameters and the published keys, `Execute(ctx, inputs)`) registered in a registry. The
   engine only knows the interface.

## Accepted consequences

- **Positive**: a single format for the database, the API and the builder. No structural maximum. Validation
  is table-testable (valid and invalid cases). Adding a service does not touch
  the engine.
- **Negative**: the validator must explicitly refuse everything the graph allows in excess.
  Each rule must have its test, which costs a battery of tests from the MVP. The graph
  format is more verbose than a list for the "list of steps" builder.
- **With option A**: the builder and the database would be simpler, but introducing a node with
  several outputs or allowing several conditions later would need a migration of the existing
  workflows and a new API contract.
- **With option C**: the product would show free expression fields. It would then need
  an evaluation sandbox, or a Temporal component on top in Docker Compose (dedicated database,
  workers), and the defence would be about an engine we did not write.

## Links

- Detailed failure semantics and persistence model: `docs/en/persistence/choix-techno-persistance.md`
  (proposed), then technical documentation at the MVP.
- Related quality scenarios: `docs/en/plan/scenarios-qualite.md`.
- Open points to decide: empty branch (section 3), missing value (section 5), terminal state of a review
  with no answer (section 7).
