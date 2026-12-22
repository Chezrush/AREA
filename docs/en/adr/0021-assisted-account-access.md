# ADR 0021: Assisted access to a user's account

- **Status**: Accepted
- **Date**: 2026-12-21
- **Deciders**: the group
- **Milestone**: after the MVP (nothing is implemented)
- **Supersedes**: -
- **Superseded by**: -

## Context

A user writes to support: "my Twitch lives no longer arrive". To answer, a support team member must see
the account, its connected services and its AREAs, and sometimes fix one. The back-office ([ADR 0018](0018-back-office-separate-site.md)) is
where the team works. This ADR decides how it reaches a user's account without ever reading a secret.

What the code gives today:

- **Sessions** (`identity`). A session is an opaque random token. The client gets it once, in the
  `__Host-area_session` cookie or as a bearer token; the `sessions` table keeps only its SHA-256 hash, a
  user and an expiry (168 h by default, not extended by use). Rows are hard deleted
  ([`identity_init.sql`](../../../server/internal/identity/store/migrations/20261213090000_identity_init.sql)).
- **Internal token** ([`authtoken`](../../../server/internal/platform/authtoken/token.go)). For each
  request, `gateway` asks `identity` for the user of the session, then signs a 60-second Ed25519 token
  whose only claims are `iss`, `sub` (the user), `iat` and `exp`. Services hold the public key and
  accept a user from nothing else (code contract section 17). There is no notion of *who acts*.
- **OAuth flows** ([`connections.go`](../../../server/internal/gateway/httpapi/connections.go),
  [`authorize.go`](../../../server/internal/connector/app/authorize.go)). `POST /v1/connections` makes
  `connector` store a single-use `state` bound to the user and return the provider URL. The callback
  `GET /v1/oauth/callback` is public, reads the session cookie itself, and `connector` links the tokens
  to that session's user. Whoever completes the consent screen chooses the third-party account.
- **E-mail** ([`identity/mail`](../../../server/internal/identity/mail/mail.go)). `identity` sends over
  SMTP: Mailpit in development (nothing leaves the machine), Resend in `compose.prod.yaml`. Only the
  confirmation e-mail exists, in English and French.
- **No audit log** and **no administrator role** exist. Background calls (polling, steps) carry no
  token at all; [ADR 0017](0017-service-identity-and-webhooks.md) (Proposed) plans one per service.

The design handover (`design/design-system/passation/README.md`, "Decisions"; back-office screens
`V3BOUserAcces*`) fixes the product: read-only by default, changes only after a second administrator
approves, a duration of 15 minutes, 30 minutes or 1 hour, a banner with the time left, an e-mail on
opening and on closing, and a mandatory reason and support ticket. Password, second step, tokens,
e-mail change, account deletion, and sending a message or running an AREA in the user's place are
always closed.

## Why this decision deserves an ADR

It adds a second person to a session that so far had one, which changes the internal token, the trust
rules of every service and code contract section 17. A mistake here gives a staff member the user's
third-party accounts, or links the staff member's own account to the user's. It is also the place
where the GDPR (hard deletes) meets an audit log that must not be altered.

## Options considered

| Option | For | Against, for this project |
|---|---|---|
| **A. No assisted access**: the user does everything, support only advises | Nothing to build or secure | Many issues ("a step is wrong", "nothing runs") cannot be diagnosed without seeing the AREA; support guesses from screenshots |
| **B. Impersonation**: the agent gets a session of the user | Simple: one extra `Login` path | The agent can do all the user can, OAuth included; nothing in a call says that someone else acted, so no audit and no limit |
| **C. Database queries and scripts** | No product code | Exactly what the ENG-ADMIN verbatim forbids ("without opening the database"); needs production database access, bypasses validation and leaves no trace in the product |
| **D. A shared support account** with wide rights | One account to manage | No individual author in the log, one leaked password exposes every user, no second-person approval possible |
| **E. A "support code"** the user reads to the agent, who then enters the account | Explicit consent at each access | The code acts as a password said over chat or phone, so it can be phished; it still needs everything of the chosen option for scope and audit, and gives no way to refuse OAuth by itself |
| **F. Assisted session**: a separate session that names the subject and the actor, limited in time and scope, audited | Every call says who acts; refusals can be enforced by each service | A new claim, a new session kind, an approval flow and an audit store to build |

## Decision

**F.** From the back-office, a support team member opens an *assisted session* on one user. In it they
see the account, its connected services (account name only) and its AREAs. **No secret is ever
visible**: no token, even masked, no password, no second-step data.

1. **Opening.** The request carries the user, a mandatory reason and support ticket, a duration
   (15 min, 30 min or 1 h) and a mode. **Read-only** opens at once. **With changes** opens at once too, but
   **each modification is validated by a second administrator before it takes effect**: the agent
   proposes it, it is stored as pending with its target and its reason, and a second administrator
   approves or refuses it. The only modifications allowed are pausing or resuming an AREA and correcting a
   step. An agent cannot validate their own modification. (The design handover approves the whole session
   instead; this ADR records the stricter rule, and the handover must be aligned with it.)
2. **Separate session kind.** `identity` stores assisted sessions apart from user sessions: hash of the
   token, subject, actor, mode, reason, ticket, start and a hard expiry. It is never extended
   and ends at expiry even if the tab stays open. The user's own sessions are untouched.
3. **Actor claim.** `gateway` stays the only signer. For a request in an assisted session, the
   internal token gains `act` (the administrator, following RFC 8693), `aas` (the assisted session) and
   `mode`. `authtoken` returns a principal (user, actor, session, mode) instead of a string; a service
   reads it from the context and keeps using `sub` for data ownership. A token with `act` is refused by
   every method not marked as allowed in assisted access, so the default for a new method is closed.
4. **Read-only is enforced twice**: `gateway` refuses any state-changing operation in a read-only
   session, and each service refuses the closed operations whatever the mode (identity: password,
   second step, e-mail, deletion; no operation runs an AREA in the user's place).
5. **No OAuth flow in an assisted session.** `connector` refuses `StartConnection` and
   `CompleteConnection` when the token carries `act`, with a dedicated error code; `gateway` also
   answers `403` on `POST /v1/connections` and on the callback, for a clear message. The authority is
   `connector`: it owns the `state` and is the only service that talks to providers, so a future route
   or back-office API that forgets the check in `gateway` is still refused. The reason: the person who
   completes the consent screen chooses the account, so an administrator would link *their own*
   third-party account to the user. Instead, the "Reconnect" button makes `identity` e-mail the user a
   link to the services page of the web client. It never signs the user in: they log in normally and
   reconnect themselves.
6. **Background calls never carry an actor.** Runs started by hooks act for the user alone, as they do
   now (and with the service token of ADR 0017 once built). An actor is never written into a queued
   job, so an assisted session cannot schedule work that outlives it.
7. **The user is told.** An e-mail on opening (first name of the agent, reason, duration) and on
   closing (with the changes made, if any), sent by `identity` through the existing SMTP sender; the access,
   active or past, is listed in the user's account. These e-mails contain no sign-in link.
8. **Audit log.** `gateway` sees every request of an assisted session and sends one event per request to
   `identity`, which appends it to an `audit_events` table in the `identity` schema: time, actor,
   subject, assisted session, operation, target, outcome, request id, approver and reason. No request or
   response body is stored. A trigger refuses `UPDATE` and `DELETE`, as for finished runs; only a
   retention role purges, after a period set in the SEC-GDPR register. Deleting an account deletes its
   audit rows through that role, and the export of a user's data includes them.

## Consequences

**Positive**

- Each internal call says who acts and for whom; logs and traces (ADR 0013) can carry the actor.
- The OAuth refusal is checked by a test on `connector` alone, without a browser.
- It matches [ENG-ADMIN](../plan/features/fiches-sys-ai-eng.md) criteria 3 (AREAs seen without tokens) and 4 (changes audited with actor and
  time), and keeps the SEC-AUTH rule that a callback belongs to the session that started it.

**Negative and accepted costs**

- **ENG-ADMIN is not among the eight retained features** ([selection](../plan/selection-features.md): SEC-AUTH,
  SEC-GDPR, ENG-ASYNC, ENG-RETRY, AI-PROMPT, AI-REVIEW, SYS-K8S, SYS-OBS). No catalogue point pays
  for this design today; it is built only if the group adds ENG-ADMIN or for the product itself.
- Code contract section 17 must say that a token may carry an actor, and section 1 that the audit
  log lives in `identity`.
- The audit log disappears with the account it concerns: a right-to-erasure request removes the proof
  of past access to it. Accepted, since hard deletes are a rule of the project.
- `identity` gains three e-mails, an approval flow and a table that grows with every request.

**Next**

- The administrator accounts and roles of ADR 0018 must exist first.
- Mark each OpenAPI operation as read, change or closed for assisted access, and test that a token with
  `act` is refused on every closed one.

## Related ADRs

- [ADR 0011](0011-architecture-microservices-grpc.md): services, gateway as the only entry point.
- [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md): observability, which must not hold secrets.
- [ADR 0017](0017-service-identity-and-webhooks.md): service identity for background calls.
- ADR 0018: the back-office (written at the same time).
