# ADR 0004: Persistence: PostgreSQL, third-party tokens encrypted by the application

- **Status**: Proposed, to be validated by the group; partially superseded by ADR 0026
- **Date**: 2026-12-01
- **Deciders**: raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), to be confirmed in session
- **Milestone**: Plan
- **Supersedes**: -
- **Superseded by**: [ADR 0026](0026-persistence-as-built.md) in part

## Why this decision deserves an ADR

The database carries three guarantees of the common base: the structural validity of workflows, the
"never twice" of hooks (ADR 0006) and the keeping of delegated credentials. It also determines
the encryption of tokens (common base), the persistence of suspended runs (AI-REVIEW) and the work queue
of ENG-ASYNC if it is backed by PostgreSQL. Changing the database after the MVP forces a rewrite of the migrations, the
queries and the backup strategy.

## Context

Go server (ADR 0001), Docker Compose, bounded-graph workflow model (ADR 0003), OAuth2 tokens
stored for hooks that run with no client open.

## Real alternatives

Compared in `docs/en/persistence/choix-techno-persistance.md` (weighted matrix, security, spike):
**PostgreSQL 18** (4.70 / 5), **MySQL 8.4 / MariaDB 11.8** (3.30), **MongoDB 8.3** (3.25),
**SQLite** (2.85). The team's familiarity is unknown and received a neutral score everywhere.

## Proposed decision

- **PostgreSQL 18**. Go access through **pgx v5 + sqlc** (hand-written SQL, generated typed code).
  **goose** migrations.
- Hook deduplication by `UNIQUE (hook_id, external_event_id)` + `INSERT … ON CONFLICT DO
  NOTHING`, in the transaction that moves the cursor forward.
- The structure rules that can be expressed in the database (a single condition, a single successor on the trunk)
  are **constraints** on top of the Go validation. The `{{ }}` references, the cycles and the two
  branches of the condition stay validated in Go.
- **OAuth2 tokens encrypted by the application** (AES-256-GCM envelope: one DEK per token, encrypted
  by a KEK kept outside the database). AAD tied to the row. A `key_id` column for KEK rotation. A
  least-privilege application role `area_app`.

## Accepted consequences

- **Positive**: deduplication and structure constraints guaranteed by the database and demonstrated
  (same event received 2 times then 20 times in parallel: a single run). A dump is unusable without the
  KEK. Footprint at rest measured at about 22 MiB.
- **Negative**: application-level encryption is our own code (about 75 lines in the spike), to
  test and to defend. The KEK becomes a critical secret, which must be backed up **separately** from the
  database and never committed (public repository). The SQL queries are written by hand.
- **With MongoDB**: workflows stored as documents, more natural to write. But deduplication
  needs a replica set (demonstrated in the spike), and the structure constraints would be
  entirely in the application.
- **With MySQL/MariaDB**: equivalent relational model, without Row-Level Security, and about
  435 MiB at rest measured for MySQL against 22 MiB for PostgreSQL.
- **With SQLite**: no container, but a single writer at a time. This suits a concurrent hook
  scheduler and several instances poorly.

## Evidence

- `docs/en/persistence/spike/demo.sh --compare`: real output in the choice document, section 6.
- Not demonstrated to date: multi-instance `SKIP LOCKED`, RLS extended to all tables.
