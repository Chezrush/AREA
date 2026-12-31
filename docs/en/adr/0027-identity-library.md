# ADR 0027: Identity library, second factor and platform roles

- **Status**: Proposed
- **Date**: 2026-12-26
- **Deciders**: Chezrush; the group still has to confirm
- **Milestone**: Final Product (implemented: the module, #669; accounts, confirmation and passwords, #670; sessions, #671; platform roles, #672; sign-in providers without their flows, #674; events, #675; TOTP and recovery codes with their routes, #500 and #501; the first staff sign-in, #673)
- **Supersedes**: on acceptance, parts of [0018](0018-back-office-separate-site.md) (decisions 3 and 4) and [0021](0021-assisted-account-access.md) (second validation of changes)
- **Superseded by**: in part, [0028](0028-mobile-passkeys.md) (mobile passkeys are built)

## Context

The back-office and the developer tools need what `identity` does not have: platform roles, a second
factor, sessions that record how they were opened, and an audit log. Sign-in with an external provider
is still to be built. [ADR 0024](0024-authentication-built-by-the-team.md) stays valid: the team writes
authentication and takes cryptography from libraries. This ADR says where that code lives and settles
the points that change the schema and the contracts.

The feature list was compared with the official documentation of Better Auth 1.7. We take ideas from it,
not the library (ADR 0024, option C).

## Where the code lives

| Option | For | Against, for this project |
|---|---|---|
| A. Reorganise `server/internal/identity` | No new module | Other services cannot import it (contract section 6) |
| B. A package `server/pkg/authkit` in the server module | No build change | Not separate: it can grow imports of the server, held back only by a lint rule |
| C. **A separate Go module, `authkit/`** (chosen) | The compiler and `go.mod` keep it independent; every service can import it | Docker build context, CI change detection, `Makefile` and contract layout change |
| D. Another repository | Fully independent, versioned | One change needs two pull requests and a release; the evaluation reads one repository |

**Decision: C.** `authkit/` sits at the repository root and imports nothing from `server/`.

It has two levels of use:

- `identity` imports the whole library. It is **the only service that reaches the identity data**
  (invariant 4).
- `gateway`, `workflow`, `engine` and `connector` import only `authkit/principal` and `authkit/access`:
  who calls, with which roles and permissions. These packages need no database.

What the server gives the library, through small interfaces: storage, password hashing, randomness and
encryption (implemented by `platform/crypto`, so contract section 6 keeps one place for cryptography), a
clock, an outbound HTTP client (`platform/egress`), and an e-mail sender. The library returns Go values;
`gateway` stays the only HTTP surface and `openapi.yaml` stays the contract. There is no plugin system.

```
authkit/
  principal/  access/                       caller, platform roles, permissions (any service)
  password/  verification/  session/        accounts, one-time tokens, sessions
  secondfactor/{totp,recovery,passkey}/     second factor
  federation/ providers/{google,microsoft}/ sign-in with an external provider
  team/  admin/  apikey/  lifecycle/        later steps
  protect/  audit/  events/                 lockout, audit log, outbox
  storage/ postgres/                        interfaces and their sqlc implementation
```

## External providers

Like the `socialProviders` of Better Auth, the library is initialised with the providers it must use and
their secrets; it then builds the authorisation request, exchanges the code and verifies the ID token.

```go
authkit.New(authkit.Config{
    Providers: []authkit.Provider{google.New(id, secret), microsoft.New(id, secret, tenant)},
})
```

The server reads the secrets from the environment. They never reach a client or a log.

| Point | Options | Choice and reason |
|---|---|---|
| Being a provider ourselves ("Sign in with AREA") | Build an OAuth 2.1 / OIDC provider; do not | **Do not**: no third-party application needs it, and it is the largest attack surface of the list |
| Delegated access to Services | Move it into the library; keep it in `connector` | **Keep in `connector`**: OIDC says who the user is, OAuth 2.0 what the product may do; only `connector` reads third-party tokens |
| Who exchanges the code | `gateway`; `identity` | **`identity`**, behind `gateway` |
| Binding the flow to the browser | `state` alone; `state`, `nonce`, PKCE and a short `__Host-` cookie | **The second**: a stolen callback URL is useless in another browser |
| Account with the same e-mail address | Link automatically when verified; refuse and link from the settings | **Never automatic.** The user adds a provider from their settings, signed in |
| Account without a password | Forbid; allow | **Allow**; the last sign-in method cannot be removed |
| Key of an external identity | E-mail address; issuer and `sub` | **Issuer and `sub`**; for Microsoft, the tenant (`tid`) is checked |
| Mobile | Token in the redirect; one-time code with PKCE | **One-time code**, returned to an exact app link, exchanged with the app's verifier |

Google and Microsoft come first. An identity used to sign in (identity schema) and a connection to a
Service (connector schema) stay separate, even for the same Google account.

## Platform roles

Platform roles and team roles ([ADR 0020](0020-ownership-and-teams.md)) both have an `owner` and an
`admin`. They are **two different types in two different tables**, so that the owner of a team can never
be taken for the owner of the platform.

| Option | For | Against |
|---|---|---|
| One role per staff member, six roles (ADR 0018) | Simple | Cannot express an owner, a developer, or someone with two jobs |
| Custom roles edited at run time | Flexible | A permission editor to build and secure |
| **Cumulative fixed roles** (chosen) | Covers small-team cases; the matrix is tested cell by cell | More combinations to test |

Roles: `owner`, `admin`, `support`, `ops`, `privacy`, `product`, `read_only`, `dev`.

- `owner` is the account holder. There is exactly one, set and transferred only from the server command
  line. The owner may do everything and needs nobody's approval.
- `admin` holds every business role (`support`, `ops`, `privacy`, `product`, `read_only`), not `dev`.
  An admin can give or remove business roles only, never `owner`, `admin` or `dev`, and cannot disable or
  reset another admin or the owner.
- `dev` opens the developer tools. They use **a dedicated database with development data only**; no
  production data is reachable through this role.
- Serious actions (ADR 0018) still need a second person, another `admin` or the `owner`, except when the
  `owner` acts.

**Assisted access** (ADR 0021): `support`, `admin` and `owner` no longer need a second administrator to
validate each change. The reason is mandatory, a report of the session is written and the user is
notified. The other limits of ADR 0021 stay: separate session, limited duration, read-only by default,
no secret visible, no OAuth flow, audit log.

## Second factor

| Method | Choice |
|---|---|
| TOTP (authenticator application) | **Built.** Mandatory for every staff role from the first sign-in; optional for users |
| Passkey (WebAuthn) as second factor | **Built**, in addition to TOTP. Whoever has no passkey at hand uses the TOTP |
| Passkey without a password | Later, for users only |
| Code sent by e-mail | **Not a second factor**: the mailbox already resets the password. Used only to guard the first enrolment |

**First enrolment of a staff member**: password, then a 6-digit code sent by e-mail, then enrolment of the
TOTP. Nothing else is reachable before the TOTP is confirmed. Enrolling with the password alone would let
whoever stole it register their own phone.

| Point | Options | Choice and reason |
|---|---|---|
| Between password and second step | A half-authenticated session; a separate challenge | **Challenge**: single use, 5 minutes, 5 attempts; no session exists before the second step |
| What the session records | Nothing; level and time of the second step | **`aal`, time and method**, so that `gateway` can require them |
| Sensitive actions | Trust the session; ask again | **Ask again** after 10 minutes |
| "Remember this device" | Yes; no | **No** for staff; to decide later for users |
| TOTP | Write RFC 6238 ourselves; `pquerna/otp` | **Library**, as ADR 0024 asks for proven ones. A used time step is refused |
| WebAuthn | Write it; `go-webauthn/webauthn` | **Library**. Both libraries need the contract justification (section 6) |
| Passkey domain (RP ID) | Shared parent domain; one per host | **One per host** (application, back-office, staging, localhost): a flaw in one does not open the other. Android origins are set when mobile passkeys are built |
| TOTP seeds at rest | Plain; encrypted | **Encrypted** with a key of `identity` (`IDENTITY_TOTP_KEY`, 32 bytes from the environment), its identifier stored with each seed |

**Loss of every factor.** Ten single-use recovery codes of 16 characters
(80 random bits), stored as SHA-256 hashes, shown once; for staff they only open a new
TOTP enrolment. Without them: an `admin` resets a user or a staff member, only the `owner` resets an
`admin`, and the `owner` is reset from the server command line. Every reset is audited and e-mailed. A
staff member cannot remove their last factor.

## Sessions

Opaque tokens stored as hashes, as today (ADR 0024); no session cache in a cookie, so a revoked session
stops at the next request. Users: 30 days, sliding, 90 days at most (before #671: 7 days, fixed). Back-office
and developer tools: 8 hours at most, 30 minutes without activity.

## Consequences

**Positive**

- One place for accounts, sessions and roles, readable and testable without the services.
- The services check permissions with the same types and the same matrix.

**Negative and accepted costs**

- A second Go module: build, CI and lint configuration change.
- The [code contract](../CODE_CONTRACT.md) must be amended in its own pull request, with two approvals:
  sections 1 and 2 (the module), 6 (libraries, boundaries), 17 (roles and actor in the internal token) and
  18 (sign-in providers live in `authkit/providers`).
- Without a second validation, one `support` member can change a user's AREA alone. The control comes
  afterwards: report, audit log and e-mail to the user.
- Mandatory TOTP makes a lost phone a support case.
- Someone holding both the password and the mailbox of a new staff member can enrol in their place.
- The library overlaps features SEC-AUTH and SEC-GDPR and their tickets. The group must agree on who
  builds and defends what.

**Open**

- How the work is split into pull requests and between members.
- What the developer tools are, where they run and where their accounts live.
- Rotation of the TOTP encryption key.

**Not planned**: being an OAuth provider, SAML and SCIM, magic links, user names, phone numbers, anonymous
accounts, automatic account linking. Personal access tokens, teams, assisted access, export and deletion
come after the first step.

## Related ADRs

- [ADR 0011](0011-architecture-microservices-grpc.md): services and `gateway` as the only entry point.
- [ADR 0018](0018-back-office-separate-site.md), [ADR 0020](0020-ownership-and-teams.md),
  [ADR 0021](0021-assisted-account-access.md), [ADR 0024](0024-authentication-built-by-the-team.md).
