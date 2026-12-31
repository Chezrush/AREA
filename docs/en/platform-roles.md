# Platform roles

What the AREA staff may do on the product ([ADR 0027](adr/0027-identity-library.md)). A user of the
product holds no platform role. Team roles ([ADR 0020](adr/0020-ownership-and-teams.md)) are another
type, stored in another table: the owner of a team is nothing on the platform.

**What exists today**: the types (`authkit/principal`), the rules (`authkit/access`), the
`identity.staff_roles` table and the command line below. A role changes the sign-in: the account gets a
session only with a confirmed TOTP, which it enrolls at sign-in ([second factor](second-factor.md)), and its
sessions of one step end. Only a staff account can have a back-office session
([second factor](second-factor.md#back-office-sign-in)). No route checks a role yet: the guard of
`gateway` and the back-office routes come with their own tickets (#423).

## Roles

Roles are cumulative: an account holds any number of them.

| Role | Who |
| --- | --- |
| `owner` | The account holder. At most one. Every permission |
| `admin` | Every permission except the developer tools |
| `support`, `ops`, `privacy`, `product`, `read_only` | The business roles |
| `dev` | The developer tools only, on development data |

## Permission matrix

`owner` has every line. The test `TestMatrix` of `authkit/access` checks every cell.

| Permission | admin | support | ops | privacy | product | read_only | dev |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `overview.read`: overview and incidents | Yes | Yes | Yes | Yes | Yes | Yes | |
| `incidents.manage`: declare an incident, maintenance mode | Yes | | Yes | | | | |
| `approvals.decide`: approve a request | Yes | | | | | | |
| `accounts.read`: users, AREAs, runs | Yes | Yes | | Yes | | Yes | |
| `accounts.assist`: assisted access, read-only | Yes | Yes | | | | | |
| `accounts.assist_write`: assisted access with changes | Yes | Yes | | | | | |
| `accounts.moderate`: disable, close sessions, pause, restart | Yes | Yes | | | | | |
| `accounts.erase`: delete an account, export its data | Yes | | | Yes | | | |
| `accounts.reset_second_factor` | Yes | | | | | | |
| `services.configure`: intervals and quotas | Yes | | Yes | | | | |
| `features.manage`: feature flags, beta, store | Yes | | | | Yes | | |
| `notifications.send` | Yes | | | | Yes | | |
| `gdpr.manage`: GDPR requests and register | Yes | | | Yes | | | |
| `audit.read` | Yes | | Yes | Yes | | Yes | |
| `infrastructure.read` | Yes | | Yes | | | Yes | |
| `infrastructure.manage`: change infrastructure or configuration | Yes | | Yes | | | | |
| `staff.manage`: team, roles, links | Yes | | | | | | |
| `devtools.use` | | | | | | | Yes |

The lines follow the matrix of the back-office design ([ADR 0018](adr/0018-back-office-separate-site.md)),
with these differences:

- `support` has assisted access with changes, without a second validation (ADR 0027);
- "infrastructure and configuration" is split in two, so that `read_only` cannot change anything;
- the second factor reset and the developer tools come from ADR 0027.

## Who may act on whom

- The `owner` role is set and transferred from the server command line only.
- The owner gives and removes every other role.
- An admin gives and removes business roles only, never on the owner or on another admin.
- Only the owner acts on the account of an owner or of an admin (disable, reset, erase, assisted
  access). An admin cannot do it to their own account either.
- The second factor of the owner is reset from the server command line only.
- Acting on the account of another member of the staff needs `admin`.

The database keeps at most one owner (`uq_staff_roles_owner`). Deleting an account deletes its roles,
the owner included.

## Command line

It runs inside the `identity` container, which already has the database URL. The account must exist
and have confirmed its address.

```sh
docker compose exec identity /service staff set-owner you@example.org
docker compose exec identity /service staff grant colleague@example.org admin
docker compose exec identity /service staff revoke colleague@example.org admin
docker compose exec identity /service staff transfer-owner colleague@example.org
```

| Command | Effect |
| --- | --- |
| `set-owner <email>` | Makes the account the owner. Refused while another account is |
| `transfer-owner <email>` | Moves `owner` to the account, in one statement. The former owner keeps the other roles |
| `grant <email> <role>` | Gives `admin`, `support`, `ops`, `privacy`, `product`, `read_only` or `dev` |
| `revoke <email> <role>` | Takes one of those roles away |

Each command prints the roles that the account then holds, and what it removed.

A new role ends the sessions of the account. **A first role also removes its authenticator application,
recovery codes, passkeys and pending sign-ins**: they may have been registered with the password alone, so the
account enrolls again, guarded by a code sent by e-mail ([second factor](second-factor.md)). This includes the
first owner (`set-owner`, `transfer-owner`): run it, then sign in and enroll. Outside development, the server
must be able to send e-mail.

```
you@example.org holds: [owner]
removed: the authenticator application, 10 recovery codes, 1 passkeys, 2 sessions
```

Nothing records these changes yet: the audit log is a later ticket.
