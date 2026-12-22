# ADR 0018: Back-office on a separate site

- **Status**: Accepted
- **Date**: 2026-12-19
- **Deciders**: the group
- **Milestone**: after the MVP (nothing of the back-office is built)
- **Supersedes**: -
- **Superseded by**: -

## Context

The team needs to operate the product once it runs for real users: find an account, pause a workflow
that loops, answer a GDPR request, declare an incident, send a notification to everyone. Today the only
tools are `psql`, Grafana and GlitchTip. The design hand-over (`design/back-office/`, 2026-12-20) draws a
complete back-office on its own address (`admin.area.example` in the mock-ups): sign-in with an AREA
account, a second step with a 6-digit code or a security key, a page for an account without a role, a
staging variant, six roles with a permission matrix, a queue of pending approvals and an audit log.

What the repository offers today:

- `identity` stores `users`, `email_confirmations` and `sessions` (`server/internal/identity/store/migrations/`).
  There is no role, no second factor and no list of redirect targets: one confirmation URL
  (`IDENTITY_CONFIRMATION_URL`) and one page after OAuth (`GATEWAY_SERVICES_PAGE_URL`). A session lasts
  168 hours by default (`IDENTITY_SESSION_TTL`).
- `gateway` sets the session in the `__Host-area_session` cookie, bound to the host that set it
  (`server/internal/gateway/httpapi/session.go`). The internal token names the user only (`sub`), no role
  (`server/internal/platform/authtoken/token.go`).
- Traefik routes by path only: `/api` and `/hooks` to `gateway`, everything else to `web`
  (`deploy/traefik/dynamic.yml`). In a deployment the host proxy sends `AREA_HOST` to the project's proxy
  (`compose.prod.yaml`). Staging and production are two Compose projects with their own databases, and
  run the same image bytes ([ADR 0008](0008-image-publication-and-deployment.md)).
- `web` is served by nginx with one strict CSP (`web/nginx/security-headers.conf`).

## Why this decision deserves an ADR

It adds a client to invariant 1 of the [code contract](../CODE_CONTRACT.md), a container, a host and a
new class of users with powers over other users' data. It is hard to undo once routes and roles exist.

## Options considered

| Option | For | Against, for this project |
|---|---|---|
| **A. A role-gated section of the web app** | No new container; one build | Admin code and route names ship to every user. Any XSS in `web` and any stolen `__Host-area_session` cookie reach the admin screens. The 168-hour user session is far too long for staff. The CSP of `web` must loosen for both |
| **B. A separate service with its own API** | Clean separation | Breaks invariant 2 (only Traefik and `gateway` exposed). Invariant 4 forbids reading other schemas, so it calls every service over gRPC anyway, and must redo the session check, rate limits, OpenAPI validation and token signing that `gateway` already does (only `gateway` holds the private key) |
| **C. No back-office** (`psql`, Grafana, scripts) | Nothing to build | Each operator needs the database URL of each service role. No two-person rule, no audit of who did what, and no repeatable procedure for GDPR requests (SEC-GDPR is retained) |
| **D. A third-party admin tool** (a low-code admin builder) | Fast screens | It connects to the database, so it bypasses the per-service roles and the checks the services run. It has its own accounts outside `identity`, one more stateful product on the single host, and does not use our components or design tokens |
| **E. A separate web application on its own address** (chosen) | Own cookie, own CSP, own bundle; reuses `gateway` and the web stack | One more container, host and redirect target |

## Decision

1. **E.** The back-office is a separate SPA on its own address. It appears nowhere in the AREA
   application: no link, no route, no string in the `web` bundle. It uses the same stack and the same
   component library as `web` (contract section 11).
2. **Sign-in** uses an AREA account, then a **second verification step**. An account without a role is
   refused (the "access refused" screen).
3. **Six fixed roles**: read-only, support, ops, privacy, product, administrator. The permission matrix
   of the design (`v3/V3BOEquipeMatrice.dc.html`) is the reference. Roles are stored by `identity`, which
   is the authority on them; `gateway` checks the permission of each back-office route.
4. **Serious actions need a second person.** A request stays pending until another member with the right
   to approve (the administrator role in the matrix) accepts it; nobody approves their own request. The most serious actions (deleting an
   account, for example) also make the person retype the target. The reason is optional, except for
   access to a user's account, where a reason and a support ticket are required; that access is
   read-only by default, limited to 15 minutes to 1 hour, and announced to the user by e-mail.
5. **How it reaches the server.** Only `gateway` serves it, under a dedicated prefix, `/v1/admin/...`
   (public `/api/v1/admin/...`), described in `server/api/openapi.yaml` with its error responses like
   any other route (contract section 7). Traefik routes the back-office host to the new container, and
   only `/api/v1/admin` on that host to `gateway`. Calls are same-origin, so the session cookie is a
   separate `__Host-` cookie of the back-office host. `gateway` must still refuse an ordinary user session
   on these routes, because `/api` of the main host also reaches it.
6. **Staging.** Each environment has its own back-office host and its own accounts, since each has its
   own `identity` database. The environment badge of the design cannot be fixed at build time (same
   bytes in both): the back-office reads it from the server at run time.

## Consequences

**Positive**

- A flaw in `web` or a stolen user session does not open the back-office.
- No new service: `gateway`, `identity` and the existing gRPC contracts stay the only path to data.

**Negative and accepted costs**

- One more client in invariant 1 (contract 1.3.0, already amended), one more Compose service, one more
  host in `compose.yaml`, `deploy/traefik/dynamic.yml` (rules gain a `Host` match) and `compose.prod.yaml`.
- Its own CSP, in its own nginx configuration.
- One more redirect target in the list that `identity` accepts. That list does not exist yet: it is
  created with OIDC and the back-office is one of its entries from the start.
- The back-office routes appear in the public API reference. Nothing relies on hiding them.

**Open**

- **The second step.** None is built: no TOTP, no e-mail code, no WebAuthn. The design shows a 6-digit
  code from an authenticator app and a security key. The choice belongs to [ADR 0024](0024-authentication-built-by-the-team.md) (authentication).
- **The back-office session**: its lifetime, and whether `identity` marks it as "second step passed".
- **Carrying roles**: in the internal token (so a callee can check them too) or by a call from `gateway`
  to `identity` on each request.
- **Where pending approvals live** (a table in `identity`, or elsewhere), and the **audit log** of serious
  actions, which belongs to [ADR 0021](0021-assisted-account-access.md).
- **Custom roles**: the design also draws "create a role". This ADR fixes six roles; adding custom roles
  needs a new decision.
- The local address of the back-office in development (a `Host` rule such as `admin.localhost`, or a
  second port) is chosen when it is built.

## Related ADRs

- [ADR 0008](0008-image-publication-and-deployment.md): staging and production, same images.
- [ADR 0011](0011-architecture-microservices-grpc.md): `gateway` as the only public entry point.
- [ADR 0012](0012-api-http-openapi-scalar.md): the OpenAPI contract that the new routes join.
- [ADR 0017](0017-service-identity-and-webhooks.md): trust between services, which role checks rely on.
- ADR 0021 (audit log of serious actions) and ADR 0024 (authentication), written in parallel.
