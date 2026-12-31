# Audit log

The append-only log of the back-office actions ([ADR 0021](adr/0021-assisted-account-access.md), point 8,
[ADR 0027](adr/0027-identity-library.md)): who did what, to whom, when and with what result.

**What exists today**: the package `authkit/audit`, the table `identity.audit_events` and the database
role that may purge it. **Nothing writes to it yet**: the gRPC methods of `identity`, the recording of the
administrative routes and `GET /v1/admin/audit-events` come with the back-office routes (#425, after
#423). Nothing purges it either: the retention period is set with the GDPR register.

## An entry

| Field | Content |
| --- | --- |
| `occurred_at` | When, in UTC |
| `actor_id` | The account that acted. Empty for the server command line and for a failed sign-in |
| `subject_id` | The account acted upon, if any |
| `assisted_session_id` | The assisted session, if any |
| `operation` | Such as `admin.users.disable` |
| `target` | What was acted upon when it is not an account, such as `service:discord` |
| `outcome` | `succeeded`, `denied` or `failed` |
| `request_id` | The `X-Request-ID` of the request |
| `approver_id` | The second person, for a serious action |
| `reason` | Typed by the actor, 1,000 characters at most |

No request or response body is stored, and no column holds a password, a token or a second factor:
two tests fail when a field or a column is added. `operation`, `target` and `request_id` accept no space
and no `@`. `reason` is free text, so nothing can check that nobody typed a secret into it.

No foreign key links an entry to an account: it is written even when the action failed on an unknown
account, and it is never removed or changed by a cascade.

## Append-only

A trigger of the database refuses `UPDATE` and `TRUNCATE` for everyone, and `DELETE` for every role but
`identity_retention`. That role cannot log in. `deploy/compose/db-init.sh` creates it at every start, so
an existing database gets it before the migration runs. `identity` is a member without inheriting its
privileges: a purge has to take the role on purpose, in its transaction:

```sql
SET LOCAL ROLE identity_retention;
DELETE FROM audit_events WHERE subject_id = $1;
```

**Limit**: `identity` owns the table, since it runs the migrations. The trigger protects the log against
the statements of the application, including a faulty one, not against someone who holds the
credentials of `identity` and drops the trigger or takes the retention role. A PostgreSQL superuser can
also disable the triggers or take that role. Restoring an older [backup](backups.md) replaces the whole
database: the entries written after that copy are no longer in the log.

## Reading

`audit.Log` offers three operations. It does not check who calls: the caller asks `authkit/access` for
`audit.read` first.

- `Record` writes an entry. To write it in the transaction of the change it reports,
  `postgres.AppendAuditTx` does the same: the entry exists only if the change commits.
- `List` returns the most recent entries first, by pages of 20 (100 at most) with a cursor. The filters
  combine: actor, subject, assisted session, operation, target and period. Without a start, the period is
  the 30 days before its end, and the cursor keeps that start for the next pages. A malformed filter or
  cursor is refused.
- `Export` writes the same entries as CSV, 500 at a time. It first records the operation `audit.export`,
  writes nothing if that fails, and leaves its own entry out of the file. Its `succeeded` means that the
  export was authorised and started, not that the whole file was delivered. A `'` is put before what a
  spreadsheet would run as a formula: `=`, `+`, `-` or `@` at the start of a value, or after a `;`, a tab
  or a new line, even behind spaces or quotes.

## Trying it

```sh
make -C authkit test
```

`TestAuditEventsIsAppendOnly` runs the migrations as the `identity` role and shows each refusal. On a
running stack, the same refusal can be shown with `psql`, once an entry exists:

```sql
UPDATE identity.audit_events SET reason = 'x';  -- ERROR: audit_events is append-only: UPDATE refused
```
