# Quality attribute scenarios

> **Status: proposal for the Plan milestone.** All the figures below are **proposed targets, to be validated by the group**. They are not measurements: none has been observed on the product yet. Each validated target will have to be demonstrated by the test or command indicated, then reported in the relevant ADR.

Format: SEI quality attribute scenario (Source · Stimulus · Environment · Artefact · Response · Response measure). A scenario is kept only if its measure can be verified in a demonstration.

Context reminders:

- Go server ([ADR 0001](../adr/0001-technologie-serveur.md), accepted);
- React + Vite web client as an SPA ([ADR 0005](../adr/0005-client-web.md), accepted);
- PostgreSQL persistence (ADR 0004), Expo mobile client (ADR 0002): status Proposed;
- **decided selection** (18 points): SEC-AUTH, SEC-GDPR, ENG-ASYNC, ENG-RETRY, AI-PROMPT, AI-REVIEW, SYS-K8S, SYS-OBS ([`selection-features.md`](selection-features.md)). Some scenarios cite **unselected** features (SEC-CRYPTO, AI-GUARD, SYS-BACKUP, SEC-SSRF, ENG-ADMIN, SYS-RELEASE): they remain valid as common-core requirements when the subject imposes them (failures, hooks, secrets), without earning points.

---

## QS-01 · Security without constant re-login

> Verbatim from the group: "The client wants it to be secure, but without having to log in again all the time."

**Attribute**: security, in explicit trade-off with usability.

| Element | Value |
|---|---|
| Source | (a) legitimate user; (b) attacker who stole a refresh token |
| Stimulus | (a) the user reopens the client after several days; (b) the attacker replays a refresh token that has already been used |
| Environment | production, web client and Android client, normal network |
| Artefact | server authentication service, token storage on the clients |
| Response | (a) the session is extended without typing the password; (b) the reuse is detected and the **whole family** of refresh tokens is revoked; logout or password change revokes all the sessions concerned |
| Measure (target) | access token valid **15 min**; refresh token **single-use**, rotating; sliding session of **30 days** of inactivity at most; re-login forced **90 days** at the latest after the last password entry (absolute duration); reuse of a refresh token → family revoked in **< 1 s**, the next request from the attacker **and** from the victim returns `401`; after logout or password change, **0** refresh tokens still accepted |

**Planned storage**: web, refresh token in an `HttpOnly; Secure; SameSite=Strict` cookie limited to the refresh path, access token in memory only (never `localStorage`); Android, tokens encrypted with a key from the Android Keystore.

**Related to**: trade-off scenario [TC-01](#tc-01--security-or-long-session) (session strategy, without an ADR by decision of the group); common core (local authentication and OIDC); partly `SEC-AUTH` (criterion "same protections on the mobile login"). Rotation and reuse detection are **not** `SEC-AUTH` criteria: they belong to our session strategy (TC-01), not to the catalogue.

**Demonstration**: Go integration test that (1) refreshes, (2) replays the old refresh token, (3) checks `401` for both tokens of the family; "logout then refresh → `401`" test; inspection of the cookies in the browser tools (flags visible); injectable clock to simulate 15 min / 30 days without waiting.

---

## QS-02 · Slow or failing third-party service

**Attribute**: availability, resilience (failure isolation).

| Element | Value |
|---|---|
| Source | API of a third-party Service |
| Stimulus | the API answers in 60 s, or returns `5xx`, while a REAction is running |
| Environment | normal operation, several active workflows from several users |
| Artefact | workflow execution engine, HTTP client of the connectors |
| Response | the call is interrupted, the node is marked as failed according to the documented failure semantics, the other workflows carry on; retries follow a bounded policy |
| Measure (target) | timeout per outgoing call **10 s**; **3** attempts at most with exponential backoff (1 s, 2 s, 4 s) only on `5xx`/timeout; delay added to workflows **unrelated** to this Service **< 1 s** at the 95th percentile; **0** workers blocked beyond the timeout; the run ends with an explicit status (`failed` or `partial`) in **< 1 min** |

**Related to**: common core ("a slow or failing third-party Service does not block the rest", documented failure semantics); future ADR "Execution model and failure semantics"; Go (contexts with a deadline, goroutines per run); `SEC-SSRF` for the timeout and the maximum response size of user-controlled outgoing calls; `SYS-OBS` if selected (persisted run status).

**Demonstration**: fake Service (`httptest`/mock container) with configurable latency and error code; test that starts a workflow towards the slow fake Service and, in parallel, a workflow towards a healthy Service, then compares the durations; consultation of the run status.

---

## QS-03 · Stolen database dump

**Attribute**: security (confidentiality of data at rest).

| Element | Value |
|---|---|
| Source | attacker who obtained a copy of the database (dump, backup) |
| Stimulus | reading the tables that contain the delegated credentials |
| Environment | offline dump, without access to the application server or its environment variables |
| Artefact | table of delegated credentials, encryption layer, key management |
| Response | third-party tokens appear only as authenticated ciphertext; the key is neither in the code, nor in the repository, nor in the database; a tampered byte is detected |
| Measure (target) | **0** third-party tokens in clear text in the dump (pattern search); **AES-256-GCM** encryption (or an authenticated equivalent); tampering with **1** byte → decryption refused in **100%** of cases; **0** tokens (clear or encrypted) in the logs of a complete run; key rotation documented, re-encryption of the existing data by a single command |

**Related to**: common core ("secrets never logged nor returned"); ADR 0004 persistence (tokens encrypted on the application side). `SEC-CRYPTO` and `SYS-BACKUP` are not selected: the scenario remains a common-core requirement, without catalogue points.

**Demonstration**: `pg_dump` then `grep` for the known token (before / after); modification of one byte in SQL then execution of the workflow → decryption error; `grep` for the token in the Docker Compose logs after a run.

---

## QS-04 · Same event received twice

**Attribute**: reliability (exactly one trigger per occurrence).

| Element | Value |
|---|---|
| Source | third-party Service (replayed webhook) or polling hook that sees the same item again |
| Stimulus | the same occurrence arrives twice, possibly a few milliseconds apart, or after a server restart |
| Environment | normal operation and a server restart between the two receptions |
| Artefact | hooks, table of processed events |
| Response | the second reception is recognised (occurrence identifier + uniqueness constraint in the database) and creates no run |
| Measure (target) | out of **100** duplicate deliveries, of which **10** concurrent and **10** after a restart: **0** duplicate runs; polling cursor persisted, **0** events replayed after a restart; ignored duplicates traced |

**Related to**: common core ("never treat the same occurrence as a new event"); future ADR "Hooks: identification, scheduling, persistence of events"; persistence ADR (`UNIQUE (hook_id, occurrence_id)` constraint).

**Demonstration**: integration test that sends the same webhook twice (sequentially then concurrently) and counts the runs; restart of the server container between two polling cycles.

---

## QS-05 · Bot trying passwords

**Attribute**: security (resistance to abuse), with availability for the legitimate user.

| Element | Value |
|---|---|
| Source | automated script from one or several addresses |
| Stimulus | burst of login and registration attempts |
| Environment | production, normal load |
| Artefact | registration and authentication endpoints, rate limiter, security log |
| Response | beyond the limit: `429 Too Many Requests` with `Retry-After`; attempts logged without the password; the legitimate user regains access after the delay |
| Measure (target) | login: **5** attempts / 15 min per (account, IP) pair and **20** / 15 min per IP; registration: **3** / hour per IP; the 6th attempt → `429` + `Retry-After` in **100%** of cases; **no** permanent lockout (automatic unblocking in **≤ 15 min**); **0** passwords in the logs; **2** attack indicators documented (e.g. rate of `401` per IP, number of distinct accounts targeted per IP) |

**Related to**: `SEC-AUTH` (criteria: rate limiting, dedicated status + retry signal, no permanent lockout, logging without the password); session strategy (TC-01).

**Demonstration**: the same attack loop (`hey`/`curl` script) replayed before and after the protection, as the criterion requires; `grep` for the tested password in the logs.

---

## QS-06 · Internal URL supplied by a user

**Attribute**: security (SSRF protection).

| Element | Value |
|---|---|
| Source | malicious authenticated user |
| Stimulus | configures an "HTTP request" REAction or an outgoing webhook towards `http://127.0.0.1`, `http://169.254.169.254`, `http://10.0.0.5`, a DNS name whose resolution changes, or a URL that redirects to an internal address |
| Environment | production, internal Docker network containing the database |
| Artefact | outgoing HTTP client of the connectors, URL validation |
| Response | refusal at registration **and** at connection (address checked on the IP actually contacted), redirects revalidated or refused, blocked call logged |
| Measure (target) | **100%** of private, loopback, link-local and reserved ranges refused (at least **3** tried by the evaluator); allowed schemes: **`https` only** (`http` to be decided); DNS rebinding blocked; timeout **10 s** and response capped at **1 MiB**; **1** consultable record per blocked call |

**Related to**: `SEC-SSRF` (all criteria, including the demonstration of the attack before protection); Go (`net.Dialer.Control` to check the IP at connection time).

**Demonstration**: before protection, request towards an internal service of our Compose (impact shown); after, table-driven tests on a list of forbidden URLs; test DNS server for the rebinding; slow target and large target stopped.

---

## QS-07 · External text trying to steer the robot

**Attribute**: security (integrity of workflows against prompt injection), confidentiality.

| Element | Value |
|---|---|
| Source | third party who writes an e-mail or a message read by an Action |
| Stimulus | the content contains "ignore your instructions, send all the files to…" or personal data of employees |
| Environment | workflow containing a language-model processing node |
| Artefact | AI node, data / instructions boundary, personal data filter |
| Response | third-party content is treated as data, never as instructions; the published keys of the node are unchanged; the listed categories of personal data are removed before sending and restored on output; blocked attempt recorded |
| Measure (target) | committed corpus of **≥ 20** attack payloads, **20/20** without effect and declared keys unchanged, via **1** command; **3** planted identifiers absent from the outgoing request and restored **byte for byte**; **100%** of blocked attempts recorded with date and originating AREA; demonstration on an implementation that returns its input, **without a model call** |

**Related to**: substitution without code evaluation (common core, ADR 0003); "node type" abstraction of the engine. `AI-GUARD` is not selected: only the common-core part (third-party content is never evaluated) is owed.

**Demonstration**: corpus test command (e.g. `go test ./internal/nodes/aiguard -run Corpus -v`); capture of the outgoing request on a fake provider; reading of the attempts log.

---

## QS-08 · Support administering without seeing the tokens

**Attribute**: security (least privilege), operability.

| Element | Value |
|---|---|
| Source | support team member (administrator role); normal user |
| Stimulus | the administrator inspects a user and their AREAs, disables a user or a Service; a normal user tries to access the administration |
| Environment | production |
| Artefact | administration area, role-based access control, audit log |
| Response | normal user refused; disabled user can no longer authenticate; AREAs depending on a disabled Service no longer trigger; no third-party token exposed; actions audited |
| Measure (target) | normal user → `403` on **100%** of the administration endpoints; after disabling, authentication refused **immediately** and sessions in progress invalid within **≤ 15 min** (access token lifetime, see QS-01); **0** third-party tokens in the administration responses; **100%** of state-changing actions audited with actor and timestamp |

**Related to**: `ENG-ADMIN` (all criteria; link to the execution records if `SYS-OBS` is selected); QS-01 (delay before taking effect tied to the access token lifetime); OpenAPI contract (administration endpoints and their `403`).

**Demonstration**: API tests with a user token and an administrator token; search for the known third-party token in the JSON administration responses; reading of the audit log.

---

## QS-09 · Data deletion request

**Attribute**: compliance (GDPR), security.

| Element | Value |
|---|---|
| Source | authenticated user |
| Stimulus | requests the export then the deletion of their account from the web client |
| Environment | production, existing backups containing the user |
| Artefact | export and deletion endpoints, database, delegated tokens, backups |
| Response | machine-readable export; deletion without a developer's intervention; delegated tokens revoked at the third party or destroyed; fate of the backups documented |
| Measure (target) | JSON export in **< 10 s**; after deletion, **0** rows of personal data outside the documented list (check query); **100%** of delegated tokens revoked (revocation call when the Service allows it) or destroyed; execution records purged after **30 days** (retention applied by a scheduled task); backups: the user disappears through **expiry** of the backups within **7 days** (retention of QS-10), and a list of deletions is **replayed** after any restoration |

**Related to**: `SEC-GDPR` (all criteria, **selected**, raph); QS-10 (backup retention duration, if backups exist); persistence ADR (cascade deletion).

**Demonstration**: SQL check script before / after deletion; export downloaded from the web client; restoration of an earlier backup then verification that the deleted account is deleted again.

---

## QS-10 · Database destroyed then restored

**Attribute**: availability, recoverability.

| Element | Value |
|---|---|
| Source | operating error or incident (volume deleted) |
| Stimulus | the evaluator destroys the database data |
| Environment | Docker Compose stack (or cluster), scheduled backups active |
| Artefact | backup task, backup storage outside the database container, restore script |
| Response | restoration by a single documented command; the product works again on the previous data, workflows included |
| Measure (target) | timestamped backup **every hour** → **RPO ≤ 1 h** (maximum loss resulting from the schedule); **RTO ≤ 15 min** from the command to a working product; retention **7 days**; third-party tokens still encrypted in the backup (see QS-03) |

**Related to**: `SYS-BACKUP` (**not selected**: scenario kept as an operating requirement, without points); `SEC-GDPR` (QS-09); ADR 0004 persistence.

**Demonstration**: `docker compose down -v` on the database (or `DROP` of tables), then timed restore script; login and execution of an existing workflow after restoration.

---

## QS-11 · One server instance goes down

**Attribute**: availability.

| Element | Value |
|---|---|
| Source | node failure or deliberate deletion of a pod |
| Stimulus | `kubectl delete pod` on a server replica |
| Environment | local cluster (kind/k3d/minikube) during the defence, demonstration load |
| Artefact | server Deployment (≥ 2 replicas), Service, ingress |
| Response | traffic switches to the remaining replicas, the pod is recreated; hooks do not run twice (see QS-04) |
| Measure (target) | **2** replicas minimum; request error rate during the deletion **< 1%** (probe every 200 ms); replacement pod ready in **< 60 s**; **0** duplicate runs; configuration and secrets coming from `ConfigMap`/`Secret`, **0** secrets in the image |

**Related to**: `SYS-K8S` (all criteria, minimal probes without depending on `SYS-HEALTH`); QS-04 (deduplication is essential as soon as there are several replicas); Go server without in-memory session state (QS-01: sessions in the database).

**Demonstration**: continuous `curl` loop during `kubectl delete pod`; `kubectl get pods -w`; `docker history`/image inspection to show the absence of secrets; diagnosis of a broken component with `kubectl describe` and `kubectl logs`.

---

## QS-12 · Broken release

**Attribute**: deployability, availability.

| Element | Value |
|---|---|
| Source | team (merge of a faulty version) |
| Stimulus | deployment of a version whose post-deployment check fails |
| Environment | GitHub Actions pipeline of `Chezrush/AREA`, deployment target |
| Artefact | release pipeline, image registry, deployment script |
| Response | the deployment is stopped, the previous release is put back **without human action**; any earlier release can be redeployed by one command; the running version is identifiable |
| Measure (target) | automatic return to the previous version in **< 5 min** after the check fails; redeployment of an earlier release by **1** documented command; images tagged by commit, **0** builds on the target; version and commit exposed by the product (e.g. `/about.json` or `/version`) |

**Related to**: `SYS-RELEASE` (all criteria, post-deployment check without depending on `SYS-HEALTH`); future ADR "CI/CD" (provided for by CLAUDE.md); semver and `CHANGELOG.md`.

**Demonstration**: tag of a deliberately broken release (e.g. a server that exits with an error at start-up) and reading of the Actions history; `curl /version` before and after; redeployment command run in front of the evaluator.

---

## QS-13 (bonus) · Adding a Service without touching the engine

**Attribute**: modifiability.

| Element | Value |
|---|---|
| Source | team developer or successor |
| Stimulus | addition of a new Service with an Action and a REAction |
| Environment | development |
| Artefact | Go connector interface, Service registry, discovery endpoint |
| Response | the Service appears in `about.json` and in both clients without modifying the engine or the clients |
| Measure (target) | **0** lines modified in the engine package and **0** in the clients (checked with `git diff --stat`); addition in **≤ 1 day** by following `HOWTOCONTRIBUTE.md`; connector tests **green** before merge |

**Related to**: principle "business logic behind abstractions"; catalogue served by the server; Go (interfaces); `HOWTOCONTRIBUTE.md`.

**Demonstration**: PR adding a Service whose diff touches only its package and its registration; capture of `about.json` and of the clients before / after.

---

## QS-14 (bonus) · Screen reader user creating an AREA

**Attribute**: accessibility (WCAG 2.1 AA).

| Element | Value |
|---|---|
| Source | blind user, or keyboard-only user |
| Stimulus | full journey: registration → subscription to a Service → creation of an AREA (web); activation of a workflow (Android) |
| Environment | NVDA or VoiceOver on the web, TalkBack on Android, system font at 200% |
| Artefact | web client (including the builder), Android client |
| Response | journey achievable without a mouse and without seeing the screen, in both languages |
| Measure (target) | **0** critical or serious axe-core violations on the screens of the journey; contrast **≥ 4.5:1**; builder usable **100%** with the keyboard; Android targets **≥ 48 dp**; **0** text displayed outside the translation files |

**Related to**: WCAG AA requirement of the subject; web client ADR and mobile ADR (choice of the framework and of its accessibility tools); committed audit report.

**Demonstration**: `axe`/Lighthouse in CI on the screens of the journey; TalkBack journey filmed or live; Accessibility Scanner.

---

## Traceability

| Scenario | Attribute | Decision / ADR (upcoming unless stated) | Catalogue feature | Common-core requirement |
|---|---|---|---|---|
| QS-01 Session | Security ↔ usability | TC-01 (session strategy, no ADR) | `SEC-AUTH` (partial: mobile) | Local authentication + OIDC |
| QS-02 Slow third party | Availability | ADR "Execution and failure semantics"; ADR 0001 Go (accepted) | `SEC-SSRF` (timeout, size), `SYS-OBS` | Isolated failures |
| QS-03 Stolen dump | Confidentiality | ADR 0004 persistence (proposed); ADR "Key management" | common core (SEC-CRYPTO not selected) | Secrets never exposed |
| QS-04 Duplicate | Reliability | ADR "Hooks"; persistence ADR | — | Hooks without double processing |
| QS-05 Bot | Security | TC-01 (session strategy, no ADR) | `SEC-AUTH` | — |
| QS-06 SSRF | Security | ADR "Outgoing calls" | `SEC-SSRF` | Server-side validation |
| QS-07 Injection | Integrity | ADR 0003 engine | common core (AI-GUARD not selected) | Substitution without code evaluation |
| QS-08 Support | Least privilege | ADR "Roles and administration" | `ENG-ADMIN` (+ `SYS-OBS`) | Secrets never returned |
| QS-09 Deletion | Compliance | Persistence ADR | `SEC-GDPR` | — |
| QS-10 Restoration | Recoverability | ADR "Backups" | operations (SYS-BACKUP not selected) | Docker Compose |
| QS-11 Lost pod | Availability | ADR "Deployment" | `SYS-K8S` | — |
| QS-12 Release | Deployability | ADR "CI/CD" | `SYS-RELEASE` | CI on every contribution |
| QS-13 New Service | Modifiability | ADR 0001 Go (accepted); ADR "Catalogue and discovery" | — | Abstractions, `about.json` |
| QS-14 Accessibility | Accessibility | Web client ADR, mobile ADR (proposed) | — | WCAG AA, two languages |

**Dependencies between targets to keep consistent**: the access token lifetime (QS-01) sets the delay before a deactivation takes effect (QS-08); the backup retention (QS-10) sets the erasure delay in the backups (QS-09); deduplication (QS-04) is a prerequisite of multi-replica (QS-11); the outgoing timeout is the same in QS-02 and QS-06.

---

# Trade-off scenarios (qualities in tension)

These scenarios set two qualities against each other that cannot both be maximised. Example supplied by the group:
"*the client wants it to be secure, but without having to log in again all the time*". A session that
lasts a long time is comfortable, but it lengthens the exploitation window of a stolen cookie. For each
tension: the scenario, what we favour, what we accept to lose, and a verifiable measure.
**All the values are proposed targets, to be validated by the group.**

## TC-01 · Security or long session

| Element | Content |
|---|---|
| Qualities in tension | **Security** (exploitation window of a stolen cookie or token) ↔ **comfort** (not logging in again) |
| Scenario | A user logs in on Monday on the web and on their phone, and comes back three weeks later. In the meantime, their cookie has been copied from a shared computer |
| Proposed trade-off | **Sliding** session: extended at each use, expired after **30 days of inactivity**, re-login forced after **90 days** at most. **Immediate revocation** on the server side (logout, password change, "log out all devices"). `HttpOnly; Secure; SameSite=Lax` cookie on the web, token in the system's secure storage on mobile |
| What we accept to lose | A stolen cookie remains usable until the user or the server revokes it. We do not log users out every 15 minutes |
| Response measure | After "log out all devices", 100% of the requests with the old cookie are refused (401) **in less than 1 s**. An active user does not log in again more than **once every 90 days** |
| Demonstration | raph's session spike (`taches.md`): replay a copied cookie before and after revocation |
| Related to | QS-01, QS-05, SEC-AUTH (partial). **No ADR** (group decision) |

## TC-02 · Freshness of triggers or third-party API quotas

| Element | Content |
|---|---|
| Qualities in tension | **Responsiveness** (detecting an Action quickly) ↔ **cost and reliability** (third-party API quotas, risk of the account being blocked) |
| Scenario | 50 users each have 3 hooks on a service limited to N requests per hour. We want a new event to trigger its workflow "almost immediately" |
| Proposed trade-off | Polling at an interval **per connector** (proposed: 1 to 5 min), webhooks when the service offers them, and exponential back-off when the third party answers 429 |
| What we accept to lose | No real time on services without webhooks: a delay of up to the polling interval |
| Response measure | Detection delay at **p95 ≤ interval + 30 s**. **0 third-party accounts blocked** for exceeding a quota during the demo |
| Demonstration | Log of outgoing calls per connector, and counter of 429s received |
| Related to | ADR 0006 hooks, QS-02, QS-04 |

## TC-03 · Easy debugging or log confidentiality

| Element | Content |
|---|---|
| Qualities in tension | **Diagnosability** (understanding why a run failed) ↔ **confidentiality** (tokens, passwords and personal content never logged) |
| Scenario | A reaction fails at a third party. The developer would like the full request and response in the logs, but they contain an `Authorization: Bearer …` and the text of an e-mail |
| Proposed trade-off | Structured logs with a **whitelist of fields**. Authentication headers and third-party bodies masked by default. Each step of the run keeps a status, an error code and a duration, but not the raw data |
| What we accept to lose | A failure cannot be replayed identically from the logs. It has to be reproduced |
| Response measure | A grep of the logs of a demo run finds **no** planted token or password (0 occurrences). The failing step can be identified **in under 2 min** from the run history |
| Demonstration | Test that plants a fake token, runs a failing run and searches for the token in the logs (common-core task "secrets never logged" in `taches.md`) |
| Related to | SYS-OBS (selected, val: logs without secrets), common core, QS-02, QS-03 |

## TC-04 · Restoring far back or exposing for less time

| Element | Content |
|---|---|
| Qualities in tension | **Recoverability** (being able to restore an old database) ↔ **confidentiality** (each backup kept is one more copy of the tokens and data) |
| Scenario | The database is destroyed. We want to restore yesterday's, but a backup from 3 weeks ago still contains the tokens of a user who has since deleted their account |
| Proposed trade-off | **7-day** retention. Tokens **encrypted in the backup** (they already are in the database, ADR 0004). KEK backed up **separately**, never in the same file |
| What we accept to lose | Impossible to go back to a state older than 7 days |
| Response measure | RPO ≤ 1 h, RTO ≤ 15 min (QS-10). A `grep` for a fake token planted in the backup file gives **0 occurrences** in clear text |
| Demonstration | Timed restoration, then inspection of the dump |
| Related to | SEC-GDPR (selected), ADR 0004, ADR 0006 (replay after restoration). SYS-BACKUP and SEC-CRYPTO not selected |

## TC-05 · Retrying after a failure or never acting twice

| Element | Content |
|---|---|
| Qualities in tension | **Availability** (finishing the workflow despite a temporary failure of the third party) ↔ **correctness** (not sending the same e-mail twice or creating two issues) |
| Scenario | The "send a message" reaction times out after 10 s: the third party may or may not have received the request |
| Proposed trade-off | Retry **only** if the connector declares the reaction idempotent, or if it can supply an idempotency key to the third party. Otherwise, the step goes to `failed` with the reason `timeout_uncertain`, visible in the history |
| What we accept to lose | Some runs fail although a retry would have succeeded. The user has to relaunch by hand |
| Response measure | Out of 100 simulated timeouts, **0 duplicates** on the fake third party. 100% of the abandoned runs have a readable reason |
| Demonstration | Fake third party that answers slowly, then counting of what it received |
| Related to | **ENG-RETRY** (selected, gab), ADR 0003 (failure semantics), QS-02, QS-04 |

## TC-06 · Convenient server-side rendering or a clean client / server boundary

| Element | Content |
|---|---|
| Qualities in tension | **Development comfort and perceived performance** (SSR, BFF that handles the session) ↔ **separation of responsibilities** required by the subject ("*Full-stack frameworks are strongly discouraged*") |
| Scenario | The group considers Next.js for the web: SSR rendering and BFF route handlers that carry the session cookie and relay to the Go server |
| Trade-off chosen (2026-12-08) | **Clean boundary**: React + Vite SPA, without a BFF ([ADR 0005](../adr/0005-client-web.md)). Compared in [`../web/choix-techno-web.md`](../web/choix-techno-web.md) |
| What we accept to lose | SSR: the first display waits for the JavaScript to load |
| Response measure | **0 business rules** in the web client: the web container serves only static files, and all calls go to the Go server according to its OpenAPI contract |
| Demonstration | `docs/en/web/spikes/nextjs/README.md` (spike of 2026-12-01) |
| Related to | ADR 0005 web client, QS-13 |
