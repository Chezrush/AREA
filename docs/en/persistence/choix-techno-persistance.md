# Persistence technology choice: PostgreSQL vs MySQL/MariaDB vs MongoDB vs SQLite

> **AREA project, Plan milestone.** Choice document for the server database.
> Date: 2026-12-01. **Status: Proposed, to be validated by the group** (no decision taken
> so far; an ADR will be written once the decision is validated).
>
> **Recommendation: PostgreSQL 18**, Go access through **pgx + sqlc**, migrations with **goose**.
> Reproducible proof: [`spike/`](spike/) (`./spike/demo.sh --compare`).

Legend used throughout the document:
**[verified]** observed by us (command, Docker image); **[measured]** figure produced by
our spike; **[source]** dated external documentation; **[hypothesis]** unproven judgement.

---

## 1. Context: what the database must guarantee

The server is written in Go ([ADR 0001](../adr/0001-technologie-serveur.md)). The subject imposes
rules that persistence must carry, or at least not weaken:

| Subject requirement | Consequence for the database |
|---|---|
| Local accounts + linked external OIDC identities | uniqueness of `(issuer, subject)`, foreign keys to `users` |
| Delegated OAuth2 tokens kept for hooks; secrets never exposed (SEC-CRYPTO possible) | encrypted columns, key outside the database, rotation |
| Workflow: 1 trigger, reactions, **at most one condition** with two branches, linear chain, no maximum of 4, validity **checked at save time** | constrained graph model, transactional validation |
| Keys published by each node (`{{ node_2.file_id }}`) | configuration and outputs per node type: semi-structured |
| Autonomous hooks, **never the same occurrence twice** | uniqueness of the event **and** creation of the run in the **same transaction** |
| Runs visible on mobile, documented failure semantics | timestamped runs and steps |
| Docker Compose, SYS-BACKUP possible | official image, backup/restore tooling |

The hard part is not volume (a few thousand rows) but **integrity**: hook
deduplication under concurrency and the structure of workflows.

## 2. Options studied

| | **PostgreSQL** | **MySQL / MariaDB** | **MongoDB** | **SQLite** |
|---|---|---|---|---|
| Version tested [verified 2026-12-01] | `postgres:18-alpine` → 18.7 | `mysql:8.4` → 8.4.13 (LTS); `mariadb:11.8` → 11.8.10 | `mongo:8` → v8.3.17 | 3.45.3 (Alpine 3.20 package) |
| Model | relational + indexable JSONB | relational + JSON | BSON documents | embedded relational (file) |
| Partial unique index | yes (`WHERE`), `NULLS NOT DISTINCT` (≥ 15) | no (workaround with a generated column) | yes (`partialFilterExpression`) | yes |
| Multi-object transactions | yes | yes (InnoDB) | yes, **replica set required** | yes, **a single writer at a time** |
| Row-Level Security | yes | no | no (permissions per collection) | no (no users) |
| Go driver | pgx (native), sqlc, ent, GORM | go-sql-driver/mysql, sqlc, ent, GORM | official mongo-go-driver | mattn/go-sqlite3 (cgo) or modernc |

All four are free software and have an official Docker image (SQLite does not need one).
Image sizes recorded [verified]: postgres:18-alpine 426 MB, mariadb:11.8 478 MB,
mysql:8.4 1.08 GB, mongo:8 1.14 GB.

## 3. Weighted matrix

Scores from 1 (unsuitable) to 5 (excellent), **for AREA**. Weights out of 100.

| Criterion | Weight | PostgreSQL | MySQL/MariaDB | MongoDB | SQLite |
|---|---:|:-:|:-:|:-:|:-:|
| Security (details in § 4) | 25 | 5 | 3 | 3 | 2 |
| Transactional integrity and constraints (hook dedup) | 20 | 5 | 4 | 3 | 3 |
| Fit with the workflow model | 15 | 5 | 3 | 4 | 3 |
| Go support | 10 | 5 | 4 | 4 | 3 |
| Operations: Compose, backup/restore (SYS-BACKUP) | 10 | 4 | 4 | 3 | 2 |
| Memory footprint [measured] | 10 | 5 | 2 | 3 | 5 |
| Team familiarity | 10 | 3 | 3 | 3 | 3 |
| **Weighted score / 5** | **100** | **4.70** | **3.30** | **3.25** | **2.85** |

Justification of the scores:

- **Integrity.** PostgreSQL: `UNIQUE (hook_id, external_event_id)` + `INSERT … ON CONFLICT
  DO NOTHING RETURNING` + creation of the run and advance of the cursor **in a single
  transactional statement**, demonstrated under 20 concurrent connections (§ 6). MySQL: `INSERT IGNORE`
  or `ON DUPLICATE KEY` exist but `INSERT IGNORE` also turns other errors into
  warnings, and there is no `RETURNING` [source: MySQL 8.4 doc]; MariaDB has
  `RETURNING`. MongoDB: the unique index works (demonstrated), but multi-document
  transactions require a replica set, even for a single node (demonstrated: `--replSet`).
  SQLite: correct but a single writer; the hooks and the API write at the same time.
- **Workflow model.** With PostgreSQL, the structural rules of the subject are expressed
  **as constraints** (partial unique indexes, composite FK, CHECK) and the config of each
  node stays in JSONB. MongoDB naturally stores a workflow in one document, but
  "at most one condition" cannot be constrained without a limited `$jsonSchema` validator
  or application code. MySQL has neither partial indexes nor `NULLS NOT DISTINCT`.
- **Go support.** pgx is the reference PostgreSQL driver in Go, and sqlc generates typed
  Go from hand-written SQL [source: pgx/sqlc docs]. SQLite in Go goes either through
  cgo (complicates the image) or through a pure Go port.
- **Memory footprint** [measured, empty database, 10 s after start]: PostgreSQL ≈ 22 MiB,
  MongoDB ≈ 122 MiB, MySQL ≈ 435 MiB (§ 6). SQLite runs inside the Go process.
- **Familiarity.** Unknown so far: **not assessed, neutral score of 3 everywhere**. To be
  replaced by each member's opinion; a gap of 1 point does not change the ranking.

## 4. Security compared

| Aspect | PostgreSQL | MySQL/MariaDB | MongoDB | SQLite |
|---|---|---|---|---|
| Client-server TLS | yes (`ssl=on`, `sslmode=verify-full` on the pgx side) | yes | yes | not applicable (local file) |
| Native encryption at rest | no (disk/volume; or application level) | yes (InnoDB TDE, keyring) | Enterprise only (encrypted engine) | no (paid/third-party SQLCipher extension) |
| Roles, least privilege | fine-grained roles, GRANT per table/column | yes | yes (roles per database/collection) | **none** |
| Row-Level Security | **yes** | no | no | no |
| Injection | parameterised queries (pgx extended protocol); sqlc only emits parameterised queries | parameterised | operator injection (`$where`, `$ne`) if client JSON is passed as is | parameterised |
| Vulnerability history | published per version, quarterly minor fixes [source: postgresql.org/support/security] | published (quarterly Oracle CPUs, MariaDB) | published; instances exposed without auth have historically been frequent | small surface (no network) |
| Encrypted backup | `pg_dump` → external encryption (age/gpg) | `mysqldump` same | `mongodump` same | file copy same |

**Encryption of OAuth2 tokens: application-level (AES-GCM envelope) rather than pgcrypto.**

| | AES-256-GCM envelope in Go (proposed) | `pgcrypto` (`pgp_sym_encrypt`) |
|---|---|---|
| Where the key is | outside the database (Docker secret / variable, KMS later) | must be **sent to the database** in every query |
| Possible leaks | none on the database side: it only sees bytes | the key and the plaintext go through queries: `log_statement`, `pg_stat_statements`, error messages |
| Theft of a dump | unusable without the KEK | unusable without the key, if it has not leaked through the logs |
| Portability | independent of the DBMS | tied to PostgreSQL |
| Cost | ~75 lines of Go (spike), rotation through `key_id` | one line of SQL |

Principle: a random **DEK** per service connection encrypts the tokens; the DEK is itself
encrypted by the **KEK** (master key outside the database). An **AAD**
(`service_connection:<id>:access_token`) binds the ciphertext to its row: copied elsewhere, it
can no longer be decrypted (demonstrated). KEK rotation: re-encrypt only the DEKs, `key_id` column.

**Proposed defence in depth**: the server connects as `area_app` (DML only,
no DDL, `audit_log` append-only); migrations use `area_owner`. RLS on
`workflows` filters by `app.user_id` set per transaction (demonstrated); extending it to the
other tables is to be decided (cost: every query must set the context).

**Security verdict**: PostgreSQL wins thanks to RLS, fine-grained roles and the
expressiveness of constraints. MySQL's native encryption at rest does not make up for it:
for tokens, we want application-level encryption anyway, independent of the DBMS.

## 5. Proposed data model

Full commented schema: [`spike/schema.sql`](spike/schema.sql). Relational for everything
that carries a rule; JSONB only for what depends on the node type.

```
users ─┬─ user_identities (issuer, subject) UNIQUE          ← OIDC: who
       ├─ service_connections (encrypted tokens, expiry)     ← OAuth2: what
       ├─ workflows ─┬─ workflow_nodes (constrained tree, JSONB config)
       │             └─ hooks (cursor, scheduling) ── hook_events UNIQUE(hook_id, external_event_id)
       │                                                        └── workflow_runs (1 run per event) ── run_steps
       └─ audit_log (append-only)
```

**Workflows: relational tables + JSONB, not a single JSONB document.** One node per
row makes it possible to express the rules of the subject as constraints:

- `one_trigger_per_workflow` and **`one_condition_per_workflow`**: partial unique indexes;
- `one_successor_per_branch`: unique `(parent_node_id, branch) NULLS NOT DISTINCT` → linear
  chain, the condition has at most two successors (`true`/`false`), branches that do not
  rejoin (a single parent per node); **no maximum of reactions**;
- composite FK `(workflow_id, parent_node_id, parent_kind)`: the parent is in the same
  workflow, and `CHECK` imposes that a branch exists only under the condition.

What remains for the **Go validation at save time**, in the same transaction: the condition
does have its two successors, every `{{ ref.key }}` cites a key declared by an ancestor
node, the config respects the component's schema, and the absence of cycles (nodes are
rewritten at each version, never re-parented). Rejected: one JSONB document per workflow
(simple to read, but none of these rules is guaranteed by the database).

**Hooks and deduplication.** `hooks` carries the cursor (`jsonb`: date, ETag, id…) and
`next_poll_at`; workers take the due hooks with `FOR UPDATE SKIP LOCKED`
[design hypothesis, not tested here]. Ingesting an event is **one transaction**:

```sql
WITH ev AS (INSERT INTO hook_events (hook_id, external_event_id, payload) VALUES (…)
            ON CONFLICT ON CONSTRAINT hook_events_dedup DO NOTHING RETURNING id, hook_id),
     run AS (INSERT INTO workflow_runs (workflow_id, workflow_version, hook_event_id)
             SELECT … FROM ev … RETURNING id)
UPDATE hooks SET cursor = …, next_poll_at = now() + interval '1 minute' WHERE id = …;
```

If the event already exists, `ev` is empty, so there is no run; the cursor advances anyway.
If the server goes down before the `COMMIT`, nothing is written and the event will be seen
again on the next pass, then inserted only once. `workflow_runs.hook_event_id UNIQUE` is a
second lock. `external_event_id` = identifier supplied by the Service, otherwise a stable
hash of the content.

**Runs.** `workflow_runs` (status, version of the workflow that ran) and `run_steps`
(one row per node and per attempt, `output` JSONB = published keys, cleaned `error`, never
a token): this is what the mobile displays, and the basis of ENG-RETRY if selected.

## 6. Reproducible proof

```bash
cd docs/en/persistence/spike && ./demo.sh --compare   # without --compare: PostgreSQL only
```

Conditions [verified]: Apple M5, 16 GB, OrbStack (Docker 29.8.2, Compose 5.5.0, VM limited
to 7.8 GiB), images already downloaded, compose project `area-persist-spike`, ports 55432,
53306, 57017. The script removes everything (`down -v`) on exit. Real output of 2026-12-01
(faithful excerpts; full output by re-running). The script prints in French, so the output
is reproduced as it appears:

```
=== Démarrage (image déjà téléchargée) ===
postgres  prêt (healthy) en 2.5 s
mysql     prêt (healthy) en 6.6 s
mongo     prêt (healthy) en 1.5 s
postgres (PostgreSQL) 18.7

=== Mémoire au repos (docker stats, 10 s après healthy, base vide) ===
area-persist-spike-mongo-1      121.8MiB / 7.816GiB
area-persist-spike-mysql-1      435.4MiB / 7.816GiB
area-persist-spike-postgres-1   21.67MiB / 7.816GiB

=== (b) Workflow : 1 déclencheur, 5 réactions, 1 condition (4 réactions sur la branche vraie) ===
      noeud       |   kind    |      type_key       | branche
 trigger          | trigger   | github.issue_opened |
   node_2         | reaction  | drive.create_file   |
     node_3       | reaction  | sheets.append_row   |
       node_4     | condition | core.contains       |
         node_5   | reaction  | discord.send        | true
           node_6 | reaction  | gmail.send          |
         node_7   | reaction  | todoist.add_task    | false

=== (d) Règles structurelles refusées PAR LA BASE ===
-- deuxième condition dans le même workflow :
ERROR:  duplicate key value violates unique constraint "one_condition_per_workflow"
-- deuxième successeur de node_2 (la chaîne doit rester linéaire) :
ERROR:  duplicate key value violates unique constraint "one_successor_per_branch"
-- réaction sans parent (seul le déclencheur peut être racine) :
ERROR:  new row for relation "workflow_nodes" violates check constraint "workflow_nodes_check"

=== (c) Même événement de hook reçu deux fois → une seule exécution ===
-- réception 1 puis réception 2 du même événement gh-issue-4242 :
 gh-issue-4242 |          1        (runs_crees)
 gh-issue-4242 |          0        (runs_crees)
-- 20 réceptions SIMULTANÉES de gh-issue-4243 (20 connexions en parallèle) :
 external_event_id | runs
 gh-issue-4242     |    1
 gh-issue-4243     |    1
 total_hook_events | total_runs
                 2 |          2
 {"last_seen": "gh-issue-4243"}    (curseur avancé)

=== (e) Jeton OAuth2 chiffré par l'application (enveloppe AES-256-GCM, KEK hors base) ===
 service_key | key_id | octets |             debut_hex             | clair_trouve
 github      | kek-v1 |     66 | 3be598db4b6267463d26dfbe0d7a66f6… |            0
-- recherche dans les fichiers de données de PostgreSQL (après CHECKPOINT) :
témoin en clair  : 2 fichier(s)
jeton OAuth2     : 0 fichier(s)
-- relecture depuis la base et déchiffrement par l'application (KEK fournie) :
gho_SpikeDemoAccessToken0123456789abcd
-- même chiffré, autre ligne (AAD différente) : refusé
erreur: cipher: message authentication failed

=== Moindre privilège et RLS (rôle area_app) ===
ERROR:  permission denied for table audit_log      (DELETE)
ERROR:  must be owner of table workflows           (DROP TABLE)
 workflows_visibles_user_999 = 0
 workflows_visibles_user_1   = 2

=== MongoDB : même démonstration de déduplication ===
db version v8.3.17
gh-issue-4242 : run créé
gh-issue-4242 : refusé (code 11000)
runs = 1
```

What this proves: (a) the schema is created; (b) a workflow with 5 reactions, 4 of them on
one path, is stored, with no structural limit; (c) **an event received twice, or 20 times
in parallel, creates only one run**, and the cursor advances in the same transaction; (d) two
conditions, a non-linear chain and an orphan node are refused by the database; (e) the
token appears neither in the column nor in the data files (the plaintext marker, on the other hand,
is found there), and only the application that holds the KEK reads it back. MongoDB achieves the same
dedup, at the price of a replica set.

Measurements over three successive runs [measured]: PostgreSQL start 1.6 / 2.6 / 2.5 s,
MySQL 5.5 / 6.4 / 6.6 s, MongoDB 1.7 / 1.5 / 1.5 s; memory PostgreSQL 25.6 / 21.2 /
21.7 MiB, MySQL 447 / 439 / 435 MiB, MongoDB 142 / 122 / 122 MiB.

## 7. Proposed decision (to be validated by the group)

1. **PostgreSQL 18** (image `postgres:18-alpine`, version to be pinned in the final Compose).
2. **Go access: pgx v5 + sqlc.** Hand-written SQL (we keep `ON CONFLICT`, CTEs, partial
   indexes, RLS), generated typed Go, queries always parameterised. Rejected for this project:
   **GORM** (reflection-based ORM, hides the very SQL that carries our guarantees, late
   errors); **ent** (generation from a Go schema, powerful for graphs, but we would
   have to re-express our partial constraints and defend a second schema language).
3. **Migrations: goose** (versioned SQL `up`/`down` files, binary or Go library,
   run at startup with `area_owner`). Rejected: **golang-migrate** (equivalent, a
   defensible choice; goose retained for the optional Go migrations); **Atlas** (declarative
   migrations and schema lint, but an extra tool and advanced features under a commercial
   licence [source: atlasgo.io, to be re-checked]).
4. OAuth2 tokens: **AES-256-GCM envelope encryption in Go**, KEK outside the database.
5. Backup (if SYS-BACKUP): scheduled, encrypted `pg_dump -Fc`, restore tested.

## 8. Alternatives rejected for this project

- **MySQL/MariaDB**: solid and well known, but without partial indexes or RLS; the rule "at most
  one condition" and the dedup + run in one statement would need triggers or Go code. The
  product would be the same, with more rules in the code and a database that uses ≈ 20 ×
  more memory at rest (MySQL measured; MariaDB not measured).
- **MongoDB**: one workflow = one document, a natural read for the builder. But
  structural integrity would go entirely through Go, transactions impose a
  replica set in the Compose, and the risk of operator injection imposes extra
  discipline. The product would work, with a more permissive database to defend.
- **SQLite**: zero operations, ideal for a prototype. Rejected because hooks, workers and
  API write in parallel (a single writer), there are neither roles nor RLS, and the
  file ties the database to the server's container (no scaling of workers).
  It would remain usable for unit tests, but we prefer to test on PostgreSQL
  (testcontainers) to test the real constraints.

## 9. Limits

- A single machine, empty database: the memory figures are orders of magnitude, not a
  real load; default image configurations, not optimised.
- MariaDB: version verified but neither start-up nor memory measured.
- The spike encrypts with a random KEK per run; the real management of the KEK
  (Docker secret, rotation) remains to be written.
- `FOR UPDATE SKIP LOCKED` to spread hooks across workers, generalised RLS and the
  Go validation of `{{ }}` references are not demonstrated here.
- The schema is not final: notably account confirmation, sessions, reset tokens,
  subscriptions to services outside the OAuth2 connection.
- Team familiarity not assessed.

## 10. Sources (consulted on 2026-12-01)

- Versions: official Docker images `postgres:18-alpine` (created 2026-11-18),
  `mysql:8.4` (2026-11-23), `mariadb:11.8` (2026-11-28), `mongo:8` (2026-11-20), through
  `docker run --rm <image> <binary> --version` [verified].
- PostgreSQL 18: `INSERT … ON CONFLICT`, partial indexes, `NULLS NOT DISTINCT` (since 15),
  Row-Level Security — https://www.postgresql.org/docs/18/
- PostgreSQL security policy — https://www.postgresql.org/support/security/
- MySQL 8.4: `INSERT IGNORE`, `ON DUPLICATE KEY UPDATE`, InnoDB encryption —
  https://dev.mysql.com/docs/en/refman/8.4/en/
- MongoDB: transactions (replica set required), unique and partial indexes —
  https://www.mongodb.com/docs/manual/core/transactions/
- SQLite: write concurrency — https://www.sqlite.org/lockingv3.html
- pgx — https://github.com/jackc/pgx; sqlc — https://docs.sqlc.dev;
  goose — https://github.com/pressly/goose; golang-migrate —
  https://github.com/golang-migrate/migrate; Atlas — https://atlasgo.io
- Go `crypto/cipher` (AES-GCM) — https://pkg.go.dev/crypto/cipher

The documentation links were not copied inline on the day itself (no web browsing
while writing): they are references to be re-read, and the claims that depend on
them are marked [source].
