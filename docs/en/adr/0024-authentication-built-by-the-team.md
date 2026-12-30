# ADR 0024: Authentication built by the team

- **Status**: Accepted
- **Date**: 2026-12-21
- **Decided**: 2026-12-08, recorded here on 2026-12-21
- **Deciders**: the group
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

The subject requires account creation and confirmation, local authentication (identifier and password)
**and** sign-in through an external identity provider in OpenID Connect (summary in `CLAUDE.md`,
"Socle commun"). OIDC says *who* the user is; OAuth 2.0 says *what* the product may do for them at a
service. The two are not mixed: sign-in belongs to `identity`, delegated access to `connector`
([ADR 0011](0011-architecture-microservices-grpc.md), table of services).

On 2026-12-08 the group decided to start the code again from scratch
([`mvp-update.md`](../plan/mvp-update.md), section 2). The same day it decided that authentication
would be written by the team, with proven libraries for the cryptography, and that the Better Auth
library would not be used. No ADR recorded that choice until now.

Since #670 (2026-12-27), the accounts, the confirmation, the password rules and the storage live in
`authkit/password`, `authkit/verification` and `authkit/storage/postgres`; the paths below are those of
the day this record was written.

What `identity` implements on `main` today:

| Capability | Where it is observed |
|---|---|
| Registration, email confirmation, login, logout, session check | `server/internal/identity/grpcapi/grpcapi.go:40-87`; public routes `/v1/auth/register`, `confirm`, `login`, `logout`, `me` in `server/api/openapi.yaml:110-238` |
| Passwords hashed with argon2id, 19 MiB, 2 passes, fresh salt | `server/internal/platform/crypto/password.go:16-37` |
| Password length 12 to 128 characters, no other rule | `server/internal/identity/app/validate.go:13-17`, `60-67` |
| Opaque session tokens of 32 random bytes; only their SHA-256 hash is stored | `server/internal/platform/crypto/token.go:9-23`; `server/internal/identity/app/session.go:60-66` |
| Session lifetime 7 days by default, not extended by use | `server/internal/identity/config.go:28-29` |
| Session in a `__Host-area_session` cookie (Secure, HttpOnly, SameSite=Lax) or a bearer token | `server/internal/gateway/httpapi/session.go:18-20`, `54-55`, `137-141` |
| Same error and same hashing work for an unknown email and a wrong password | `server/internal/identity/app/session.go:37-58` |
| Login and registration attempts limited in the gateway, counters in Redis | `server/internal/gateway/httpapi/ratelimit.go:25-49`; limits in [`architecture/README.md`](../architecture/README.md), "Login and registration attempts" |
| Confirmation email sent over SMTP; the account is removed if it cannot be sent | `server/internal/identity/mail/mail.go:1`; `server/internal/identity/app/app.go:218-231` |

What is **not** built: sign-in with an external OIDC provider (`coreos/go-oidc` is approved by the code
contract, section 6, but is not in `server/go.mod`), password reset, account deletion and export
(SEC-GDPR), and any second factor. [`architecture/README.md`](../architecture/README.md) marks OIDC as
**Planned**; [ADR 0011](0011-architecture-microservices-grpc.md) lists "OIDC; account deletion and
export" as missing from `identity`.

## Why this decision deserves an ADR

Authentication carries two catalogue features, SEC-AUTH and SEC-GDPR
([`fiches-sec.md`](../plan/features/fiches-sec.md)), and every later account feature depends on it.
Adopting an identity product later would change the session model, the database schema of `identity`
and the security evidence. An evaluator can ask why the team did not take an existing product.

## Options considered

| Option | What it would give | Why it is rejected for this project |
|---|---|---|
| **A. Self-hosted identity provider** (Keycloak, Ory Kratos, Zitadel, Authentik) | Login, confirmation, reset, second factor and OIDC federation already written | One more product to run in Compose, the reference runtime, and later in Kubernetes, with its own database or schema, upgrades and configuration; memory use per product is *to be verified*. The team would configure flows instead of writing them, so SEC-AUTH would be defended on a product's internals that no member wrote. The session model would follow the product's, not the `__Host-` cookie and bearer token already in the contract |
| **B. Hosted service** (Auth0, Clerk, or similar) | No identity code to run or patch | User accounts and password hashes would be held by a third party: the location of that data for SEC-GDPR and the terms of each offer are *to be verified*. The product would no longer start with Compose alone, offline, and demos would depend on an external account and its free-tier limits (*to be verified*) |
| **C. Better Auth library** | Sessions, email and password, OIDC, organisations, as a library | It is a TypeScript library; the server is Go ([ADR 0001](0001-technologie-serveur.md)). Using it means a Node service inside the Go stack, a second toolchain for the server, and business logic split across two languages |
| **D. Written by the team in Go, cryptography from libraries** | Flows, sessions and rules written and understood by the team | Retained |

## Decision

**D.** Authentication stays written by the team inside the `identity` service: local accounts with
email confirmation, opaque sessions, and, when it is built, sign-in with an external OIDC provider.
No authentication library or identity product is adopted.

"Written by the team" covers the flows, the sessions, the rules and the storage. It does not cover
cryptography: password hashing uses `golang.org/x/crypto/argon2`, randomness and hashing come from the
Go standard library, all through `platform/crypto`; OIDC will use `coreos/go-oidc/v3` and
`golang.org/x/oauth2` (code contract, section 6). A library outside that list needs a contract change.

The data model for organisations and teams ([ADR 0020](0020-ownership-and-teams.md)) takes inspiration from the Better Auth model
without adopting the library.

## Consequences

**Positive**

- Every member can read the whole login path, from the gateway route to the SQL table, and defend it.
- No extra product to run: `identity` uses the shared PostgreSQL, in its own schema
  ([ADR 0004](0004-persistance-postgresql.md)), and the gateway's Redis for the counters.
- Account data stays in the deployment's own database, which SEC-GDPR needs for its inventory.

**Negative and accepted costs**

- The team owns password storage, session security and their tests. A mistake there is ours to find:
  no vendor publishes a fix for it.
- The team writes and keeps the SEC-AUTH evidence file. Its acceptance criteria on redirect targets,
  callbacks and code interception ([`fiches-sec.md`](../plan/features/fiches-sec.md), SEC-AUTH) can be
  shown on sign-in only once OIDC sign-in exists.
- **Accepted risk: account enumeration.** Registration answers `auth.email_taken` on the `/email`
  field when an address has an account (`server/internal/identity/app/app.go:280-282`,
  `server/internal/platform/apperr/apperr.go:60`). Login hides it; registration does not. The
  registration limit of the gateway slows a scan but does not stop it.
- **Accepted risk: password policy.** The only rule is a length of 12 to 128 characters; there is no
  check against known leaked passwords.
- Every later feature is built by us, at our cost: OIDC sign-in and the link between an external
  identity and a local account, password reset, account deletion and export (SEC-GDPR), a second factor
  for the back-office ([ADR 0018](0018-back-office-separate-site.md)), teams and roles (ADR 0020), and assisted access ([ADR 0021](0021-assisted-account-access.md)).
- Sessions cannot be listed or revoked by the user except by logging out on each device.

**What must be done next**

- Build OIDC sign-in with Google and Microsoft, with `state`, `nonce` and PKCE, and document how an
  external identity is linked to a local account.
- Decide whether registration keeps `auth.email_taken` or answers the same way for a known address,
  and record the choice in the SEC-AUTH evidence file.
- Revisit this ADR if the cost of those features is no longer bearable before the Final Product: a new
  ADR would then replace it.

## Related ADRs

- [ADR 0004](0004-persistance-postgresql.md): PostgreSQL, one schema per service.
- [ADR 0011](0011-architecture-microservices-grpc.md): the `identity` service and its scope.
- [ADR 0017](0017-service-identity-and-webhooks.md): identity of background callers, distinct from
  user sign-in.
- ADR 0018 (back-office), ADR 0020 (organisations and teams), ADR 0021 (assisted access): features that
  build on this decision.
