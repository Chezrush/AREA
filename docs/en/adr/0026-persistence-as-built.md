# ADR 0026: Persistence as built: one role per service, token encryption and key management

- **Status**: Proposed, to be confirmed by the group
- **Date**: 2026-12-21
- **Deciders**: the group, to be confirmed in a meeting
- **Milestone**: MVP
- **Supersedes**: [ADR 0004](0004-persistance-postgresql.md) in part (D1 to D3 below)
- **Superseded by**: -

## Context

ADR 0004 (Proposed, 2026-12-01) chose PostgreSQL and application-side encryption of third-party tokens,
before any code existed. The MVP was then built with four services that each own their data
([ADR 0011](0011-architecture-microservices-grpc.md), code contract § 1.4). Several points of ADR 0004
no longer match the code, and the number 0007, reserved for "storage of third-party tokens and key
rotation" (task T015, jerem, `doc/plan/taches.csv`), was never written. This ADR records what was
built and lists what the group still has to decide. Code paths are relative to `server/internal/`
unless they start with a folder of the repository root.

## Why this decision deserves an ADR

The database carries guarantees the product relies on: "never twice" for hooks and delegated
credentials kept for hooks without an open client (subject), finished runs that never change (contract
§ 9). The key that protects third-party tokens is the most critical secret of a deployment: losing it
makes every stored token unreadable. Both points are hard to change once real data exists.

## ADR 0004 stands for

- **PostgreSQL 18** (`compose.yaml:285`), accessed with **pgx v5** and **sqlc**, migrations with
  **goose** (`server/go.mod`, `server/sqlc.yaml`).
- Hook deduplication by a unique constraint (column `external_id`) and `ON CONFLICT DO NOTHING`, in the
  transaction that moves the cursor (`engine/store/migrations/20261211181000_engine_init.sql:38`,
  `engine/store/queries/events.sql:10`).
- **Application-side encryption** of tokens: AES-256-GCM envelope, one data key per value, the
  key-encryption key outside the database (details below).

## Divergences from ADR 0004

| # | ADR 0004 says | The code does | Acceptable? Cost |
|---|---|---|---|
| D1 | One application role `area_app` with least privilege | One schema, one role and one URL per service: `identity`, `connector`, `workflow`, `engine` (`deploy/compose/db-init.sh:7-17`; `IDENTITY_DATABASE_URL` and the others, `compose.yaml:146,173,198,223`) | Yes: it is the data ownership rule of ADR 0011. Cost: four passwords to provision, one shared instance and one backup |
| D2 | Structure rules (one condition, one successor on the trunk) are database constraints | No structure constraint. The graph is one `jsonb` value per version (`workflow/store/migrations/20261213200000_workflow_init.sql:24-32`), checked only in Go (`workflow/validation/shape.go`) | Acceptable for the MVP. Cost: a bug in the validation or a manual SQL write can store an invalid graph, and the engine trusts what it reads |
| D3 | `key_id` column for KEK rotation | `key_id` is written (`connector/app/authorize.go:54`, `connector/app/tokens.go:171`) and loaded, but no code compares it; `Envelope` holds one key (`platform/crypto/envelope.go:31-34`) | Not acceptable for the final product: see "Key management gap" |
| D4 | Contract § 9 (not ADR 0004): "Only the dedicated retention role may purge" finished runs | No retention role exists (`db-init.sh` creates the four service roles and the read-only `grafana` role), and no code deletes runs or `hook_events` | Not acceptable once SEC-GDPR is built: see "Open questions" |
| D5 | Least privilege for the application | Each `<service>-migrate` job uses the same URL as its service (`compose.yaml:158-162`): the runtime role owns its tables and could drop a trigger | Accepted: the triggers protect against application bugs, not against a stolen service password |

What the database does enforce, beyond ADR 0004:

- a workflow version never changes: a trigger refuses any `UPDATE` (`workflow_init.sql:44-54`); a
  deferred foreign key keeps the current version present (`workflow_init.sql:35-38`);
- a finished run never changes: a trigger refuses `UPDATE` and `DELETE` of a run in `succeeded`,
  `failed`, `rejected` or `expired` (`engine_init.sql:84-98`);
- one run per hook event (`engine_init.sql:54`); enumerations as `text` with `CHECK`; hashes of 32 bytes.
  Row-Level Security, which ADR 0004 had not demonstrated, is not used.

## Options considered

**Database roles (D1).** (a) *One shared role*, as in ADR 0004: simplest to provision, but any service
could read the tables of the others, which breaks contract § 1.4. (b) *One role per service*, as built.
(c) *One database or instance per service*: stronger isolation, but four PostgreSQL processes on the
deployment host and four backups, for a team of four. Option (b) is recorded. A separate migration
owner role per service, so that the runtime role cannot change the schema, is possible later (D5).

**Where workflow structure is enforced (D2).** (a) *In the database*, with `nodes` and `edges` tables and
constraints, as ADR 0003 and 0004 proposed: invalid rows are refused even by manual SQL, but a branch
rule across rows needs triggers and the model is harder to version. (b) *In the application*, as built:
one immutable `jsonb` graph per save, validated in Go before it is stored. Option (b) is recorded; the
graph storage itself belongs to the engine model ([ADR 0003](0003-modele-moteur-workflows.md), then [ADR 0025](0025-workflow-graph-storage.md)).

## Key management gap

**What exists.** `platform/crypto/envelope.go`: AES-256-GCM (`KeySize` 32, line 14), a fresh data key
and nonce per value (lines 51-56), the data key sealed by the key-encryption key, a format version byte
(lines 17, 60). The additional data binds a value to its column and row
(`connector/store/aad/aad.go:9-26`), so a value copied elsewhere does not open. The key comes from
`CONNECTOR_TOKEN_KEY`, 32 bytes in base64 (`connector/config.go:85-92`). The public key of
`.env.example` is refused unless `CONNECTOR_ENVIRONMENT` is `development` (`config.go:89-90`);
`compose.prod.yaml:108` sets it from `AREA_ENVIRONMENT`, which is required (`compose.prod.yaml:8`), and
`deploy/ssh/init-env.sh:30` generates a key with `openssl rand -base64 32`.

**What is missing.**

- Rotation: only one key is loaded; `Open` does not look at `key_id`; no command re-encrypts the data
  keys under a new key. Changing `CONNECTOR_TOKEN_KEY` today makes every stored token unreadable.
- Lost or wrong key: `Open` returns `ErrDecrypt` and the caller returns it as is
  (`connector/app/tokens.go:132-135`, `connector/app/run.go:80-83`). The connection stays `connected`
  instead of asking the user to reconnect.
- Backup of the key apart from the database, required by ADR 0004: no procedure in the repository, and
  no database backup either.
- A secret service: OpenBao Transit is mentioned in the architecture overview (section 10) with no ADR
  and no code.
- Evidence: the rotation criterion belongs to SEC-CRYPTO, not selected by the group; the base
  requirement still asks that the token life cycle be documented (#27).

## Open questions (not decided here)

1. **Source of the key.** Environment variable (built; visible to `docker inspect` on the host), Compose
   or Kubernetes secret file (small change), or OpenBao Transit (the key never leaves OpenBao; one more
   service to run, unseal and back up). Who decides, and for which milestone?
2. **Rotation.** Load several keys named by `key_id`, one active for writing and the others for reading,
   then a re-encryption command and the removal of the old key (T066, jerem, 1.5 days with the log
   test). Or document that a new key means every user reconnects. Which one?
3. **Lost key.** Map `ErrDecrypt` to `needs_reauth` so users reconnect, or stop the service?
4. **Retention role and purge (D4).** A dedicated role allowed to delete finished runs, a purge that
   drops the trigger in a migration, or a trigger that lets a specific role through. It conditions
   SEC-GDPR criteria 3 and 5 (T064, T068, raph): today a finished run cannot be deleted without
   changing the schema.
5. **Backups.** Where database dumps and the key are kept, and what deletion means for backups (SEC-GDPR
   criterion 6, T063).

## Consequences

- **Positive**: the documentation matches the code; data ownership per service is enforced by
  schema ownership in PostgreSQL; a database dump without the key shows only authenticated ciphertext.
- **Negative**: no structure rule is guaranteed by the database; the key cannot be changed without
  losing every connection; no purge path exists for finished runs.
- **Follow-ups**: accepting this ADR accepts the parts of ADR 0004 that stand. Questions 1 to 3 go to
  the token storage ADR reserved as 0007 (T015, jerem); question 4 to the run storage ADR reserved as
  0009 (T103) or to SEC-GDPR; contract § 9 (retention role, `jsonb`) must be aligned with the code; the
  token life cycle must be documented (#27).

## Related ADRs

- [ADR 0004](0004-persistance-postgresql.md): the decision this one supersedes in part.
- [ADR 0011](0011-architecture-microservices-grpc.md): one schema and one role per service.
- [ADR 0017](0017-service-identity-and-webhooks.md): identity of background callers between services,
  a secret question distinct from token storage.
- [ADR 0020](0020-ownership-and-teams.md) (ownership and teams): shared connections change on whose behalf a stored token acts.
- [ADR 0024](0024-authentication-built-by-the-team.md) (authentication built by the team): sessions and confirmation tokens stored as hashes.
- ADR 0025 (workflow graph storage and engine model as built): the graph storage divergence that goes with D2.
