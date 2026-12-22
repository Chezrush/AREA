# ADR 0020: Ownership of AREAs, and teams

- **Status**: Accepted
- **Date**: 2026-12-21
- **Deciders**: the group
- **Milestone**: after the MVP (the code for teams comes later; the ownership model is decided now)
- **Supersedes**: -
- **Superseded by**: -

## Context

Every row that belongs to someone names a user today, with no foreign key because accounts live in
the `identity` schema (code contract section 1.4). Read from the migrations and sqlc queries:

| Schema | Table | Owner today | Needs an owner? |
|---|---|---|---|
| `workflow` | `workflows` | `user_id` | Yes |
| `workflow` | `workflow_versions` | through `workflow_id` (FK, cascade) | No, inherits |
| `workflow` | `idempotency_keys` | `user_id`, unique `(user_id, key)` | No: the key belongs to the caller who sent it |
| `connector` | `connections` | `user_id`, unique `(user_id, provider_id)` | Yes |
| `connector` | `connection_tokens` | through `connection_id` (FK, cascade) | No, inherits |
| `connector` | `oauth_states` | `user_id`, checked by `ConsumeOAuthState` | Yes, and keeps `user_id` (who started the flow) |
| `connector` | `executions` | `user_id`, checked by `ClaimExecution` | Yes |
| `engine` | `hooks` | `user_id`, copied from `SetHook` | Yes |
| `engine` | `hook_events`, `run_steps` | through `hook_id`, `run_id` (FK) | No, inherit |
| `engine` | `runs` | `user_id`, index `(user_id, created_at, id)` | Yes |
| `identity` | `users`, `sessions`, `email_confirmations` | are the user | No |

Seven tables in three schemas carry `user_id`, read or written by 25 sqlc queries (9 in `workflow`,
8 in `connector`, 8 in `engine`). Two triggers matter: `trg_runs_refuse_finished_change` refuses any
`UPDATE` or `DELETE` of a run in a terminal state (contract section 9), and
`trg_workflow_versions_refuse_change` refuses any `UPDATE` of a version.

`gateway` signs a 60-second Ed25519 token whose only claim about the caller is `sub`, the user
(`server/internal/platform/authtoken`). Services read it with `authtoken.User`. Background calls
(`Poll`, `Execute`, `Subscribe`, `Unsubscribe`, `GetVersion`, `SetHook`) carry no token and take a
`user_id` field asserted by the calling service ([ADR 0017](0017-service-identity-and-webhooks.md)).
Rate limits exist only on the authentication endpoints (keys per IP, account and email, in Redis);
there is no quota per user.

The design handover (`design/design-system/passation/README.md` and the "10. Web, équipes" boards)
asks for teams in the style of Better Auth organisations, with four roles, shared connections whose
tokens are never shown, and invitations valid 7 days (marked "to decide"). It also says that a
member's personal AREAs stay invisible to the team.

## Why this decision deserves an ADR

Ownership is a column in seven tables and a field in six gRPC messages. Choosing it after more code
and more run history exist means a larger backfill against an immutability trigger. Deciding the
model now lets the next migrations add the right columns once.

## Options considered

| Option | For | Against, for this project |
|---|---|---|
| **A. Ownership by user only** (today) | No work now | Teams are in the design. Adding them later touches the same 7 tables and 25 queries, plus a backfill of every finished run, which needs the run trigger disabled; the longer we wait, the more runs and code assume `user_id` |
| **B. Share AREAs by link, no teams** | No membership model | No roles, so no reader; a shared connection would act for whoever holds the link; revoking access means rotating links |
| **C. One schema or database per team** | Strong isolation | Migrations run per tenant through `<service> migrate`; a user's personal space and their teams sit in different databases, so "my AREAs" becomes a fan-out; nothing in our load asks for it |
| **D. An external organisation service, or the Better Auth library** | Ready-made invitations and roles | Authentication stays coded by the team (decision of 2026-12-08, [ADR 0024](0024-authentication-built-by-the-team.md)); Better Auth is a TypeScript library and our server is Go (ADR 0001), so it would add a Node service holding identity data next to `identity` |
| **E. Owner = user or team, organisation model coded in `identity`** | One pair of columns per table; fits the design; no new service | Membership checks to build; a team deletion must reach three schemas without foreign keys |

## Decision

**E.** Every AREA (workflow), every service connection and every run belongs to an **owner**: a user or
a team. We copy the data model of Better Auth organisations without the library.

**Entities, in the `identity` schema.** `organisations` (name, slug); `organisation_members`
(organisation, user); `teams` (organisation, name); `team_members` (team, user, `role`);
`invitations` (organisation, team, email, role, inviter, `expires_at`, status). The role lives on the
team membership, as the design says ("the roles are those of the team"). Each team has exactly one
owner. Until the product needs several teams per organisation, creating a team creates its
organisation, and the clients show only the team.

**Roles and permissions** (from the design board "Rôles et permissions"):

| Permission | Owner | Admin | Member | Reader |
|---|---|---|---|---|
| See the team's AREAs, runs and connections (never tokens) | Yes | Yes | Yes | Yes |
| Create, edit, enable, disable its AREAs | Yes | Yes | Yes | No |
| Delete an AREA created by another member | Yes | Yes | No | No |
| Use a shared connection in an AREA | Yes | Yes | Yes | No |
| Add, reconnect or remove a connection | Yes | Yes | No | No |
| Invite and remove members, change roles, rename the team | Yes | Yes | No | No |
| Transfer ownership, delete the team | Yes | No | No | No |

**Columns.** `workflows`, `connections`, `oauth_states`, `executions`, `hooks` and `runs` get
`owner_type text NOT NULL CHECK (owner_type IN ('user', 'team'))` and `owner_id uuid NOT NULL`, with no
foreign key. `workflows` gets `created_by uuid` (nullable) for the "delete another member's AREA"
rule. Unique and list keys move to the owner: `uq_connections_owner_type_owner_id_provider_id`,
`idx_workflows_owner_type_owner_id_created_at_id`, `idx_runs_owner_type_owner_id_created_at_id`.
`idempotency_keys` keeps `user_id`, and the owner enters its request digest.

**Who may act on an owner.** For a request, `gateway` asks `identity` for the caller's role on the
owner named by the request and signs it into the internal token, next to `sub` (claims `own` and
`role`). Services check the role in the token and filter by owner. A user who is not a member gets
`404` as today; a member whose role is too low gets `403` with a new code `auth.forbidden`.
Background calls replace `user_id` by the owner (`owner_type`, `owner_id`): the hook and the run carry
it, so a run never depends on the member who created the AREA. `connector` uses a connection only if
its owner equals the owner in the call, so a team AREA never uses a member's personal connection, and
the reverse.

| Option | Freshness | Cost | Verdict |
|---|---|---|---|
| Each service calls `identity` with a short cache | Cache lifetime | A call or cache in three services; `identity` on every hot path | Rejected |
| Token lists every team and role of the user | Token lifetime (60 s) | Token grows with the teams; leaks the list to every service | Rejected |
| **`gateway` signs the role for the one owner of the call** | Re-read on every request | One `identity` call per team request, in `gateway`, which already calls `ValidateSession` each time | **Chosen**; fits contract section 17 |

**Integrity without foreign keys.** An owner is valid because `identity` vouched for it when the row was
written: no service accepts an owner that is not in its token. Deleting a team or a user is a
hard delete (contract section 9, GDPR): `identity` removes its rows, then a queue job asks `workflow`,
`connector` and `engine` to delete everything of that owner, retried until all three confirm
(idempotent, contract section 18). `connector` revokes the tokens at the provider where it can.
Finished runs are refused by the trigger, so they are purged by the retention role named in
section 9, which does not exist yet. The 30-day delay drawn by the design is "to decide". A user who
owns a team cannot delete their account before transferring or deleting it; their `created_by`
values become `NULL`.

**Transfer.** Transferring team ownership changes only `team_members` (the design asks the new owner
to accept within 7 days). Moving an AREA to another owner updates `workflows` and, through `SetHook`,
`hooks`, and saves a new version whose connections belong to the new owner. Runs keep the owner they
had when created: finished ones cannot change, and earlier personal runs may hold personal data.

**Shared connections and `needs_reauth`.** A team connection is listed to all members with its
status, label and who connected it, never its tokens. When it becomes `needs_reauth`, every team AREA
that uses it fails its steps with `connection.needs_reauth`; only an owner or admin can reconnect.

## Consequences

**Positive**

- One owner pair per table, no join or foreign key across schemas; runs and hooks keep working when
  the member who built an AREA leaves.

**Negative and accepted costs**

- `runs` backfill needs the trigger disabled inside the migration; its down migration needs it too.
- A shared connection spends one provider quota for the whole team.
- `gateway` gains one call to `identity` per team request.

**Migration plan with goose** (each file has up and down; a merged migration is never edited):

1. `identity`: create the five tables (additive).
2. `connector`, `workflow`, `engine`, in any order: add `owner_type` (default `'user'`) and a nullable
   `owner_id`; in a second file, backfill `owner_id = user_id`, disabling the run trigger for `runs` only.
3. Deploy code that writes both `user_id` and the owner, and reads the owner; add owner fields to the
   gRPC messages (`buf breaking` allows added fields).
4. Constrain: `owner_id NOT NULL`, swap unique keys and indexes, drop the default.
5. Open team endpoints; later, drop `user_id` where the owner replaces it and reserve the proto fields.

**OpenAPI**: new `/v1/teams` paths (members, invitations, roles, transfer); `owner` on workflows,
connections and runs; list and create operations take an optional `owner`, absent meaning the
caller's personal space, so current clients keep working; `403 auth.forbidden` documented.

## Related ADRs

- [ADR 0003](0003-modele-moteur-workflows.md) (workflow model) and [ADR 0004](0004-persistance-postgresql.md) (PostgreSQL, one schema per service).
- [ADR 0011](0011-architecture-microservices-grpc.md): services and trust between them.
- [ADR 0017](0017-service-identity-and-webhooks.md): identity of background calls.
- ADR 0024 (authentication coded by the team).
