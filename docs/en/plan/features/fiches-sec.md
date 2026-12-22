# Candidate SEC feature sheets

> **Selection decided on 2026-12-01**: SEC-AUTH and SEC-GDPR (owner: raph) are selected (see [`../selection-features.md`](../selection-features.md)); the sheets of the features that were not selected are kept as a record of the exploration.

> **Plan** milestone (01/12/2026). Working document for the selection of the additional features.
> Source: `area-additional_features.pdf` (criteria), `area-security_evidence.pdf` (evidence model), `area-project.pdf` (milestones, selection rules).

## Reading conventions

- **Client verbatim** and **acceptance criteria**: copied as they are from the PDF (English), without rewording.
- Everything else (restated need, locations, commands, costs, technical choices) is a **proposal** from the team, to be confirmed by the ADRs and the rest of the work.
- Milestones: **MVP = 14/12/2026**, **Final = 17/01/2027**. At the MVP, the subject requires observable progress on at least one third of the selected points.
- Paths (`server/internal/...`), endpoints and commands are **indicative**: the server stack is Go (ADR 0001), persistence (PostgreSQL) is proposed, not yet settled.
- The evidence sheet outlines are **planned, not yet done**. None of them is evidence today.
- Owner: given in each sheet (selection decided on 2026-12-01, `../selection-features.md`).

## Why look at security (common justification)

The subject asks us to "choose against the group's weaknesses". So far the team has only explored **back-end performance** (server benchmark, `docs/en/server/benchmark/`). No application security exploration has been done yet. SEC is therefore the domain where we will learn the most. It also forces us to follow the approach asked for in the defence: attack scenario, observation, protection, verification.

---

## SEC-AUTH: Authentication hardening (2 points)

### Client verbatim

> "Nobody must abuse our login callback, and a bot must not try passwords all night without resistance or evidence."

### Restated need (proposal)

Two AREA surfaces need protecting:

1. **The redirect callbacks**: the OIDC return (login through an external provider) and the OAuth 2.0 return (subscribing to a Service), on the web **and** on Android. What is at stake: the local account and the delegated Service tokens.
2. **The credential endpoints**: registration, local login, and probably account confirmation and password reset. What is at stake: the users' accounts, attacked by brute force or credential stuffing.

Mechanisms considered: exact allowlist of `redirect_uri` values, single-use `state` bound to the session, PKCE (S256) on web and mobile, OIDC `nonce`, rate limiting by IP address and by identifier, a log of refused attempts.

### Acceptance criteria (verbatim)

1. Accepted redirect targets follow an exact allowlist, documented with who controls it, and a close but invalid target is rejected.
2. An unsolicited or replayed callback is rejected, and the group explains what distinguishes the second attempt.
3. Authorization code interception is mitigated, and the group explains the mechanism and its limits rather than naming it.
4. The same protections are demonstrated on the mobile login, not only in the browser.
5. Registration and authentication are rate limited with documented limits.
6. Exceeding a limit returns the dedicated HTTP status and a retry signal, observed by replaying the attack loop used before the limit existed.
7. A legitimate user is never locked out permanently, and the recovery behavior is stated.
8. Limited attempts are recorded with address and time but never with passwords, and at least two indicators of such an attack are documented.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | Allowlist in the server configuration (environment variable documented in `.env.example`) and in `docs/en/security/sec-auth.md` with its owner. Go test: `redirect_uri=https://app.example.com.evil.tld/cb` → `400`. `curl` demo. | MVP |
| 2 | Test: callback without `state` → refused. Same `state` replayed a second time → refused (state consumed and deleted on the server). Written explanation. | MVP |
| 3 | PKCE S256: `code_verifier` kept on the client side, `code_challenge` sent. Test: exchanging an intercepted code without the right verifier → refused. Limits documented (compromised device, hijacked custom URL scheme on Android). | Final |
| 4 | Android flow: redirect through Custom Tabs, App Link or scheme, PKCE. Demo on a device or emulator + capture of the refusals on the server side. | Final |
| 5 | Limiting middleware on `POST /auth/register` and `POST /auth/login`. Limits given as numbers in the doc and the OpenAPI. | MVP |
| 6 | Script `scripts/attack/bruteforce-login.sh` (`curl` loop) run before/after: `429 Too Many Requests` + `Retry-After` header. `429` response described in the OpenAPI. | MVP (script), Final (before/after documented) |
| 7 | Sliding window that expires (no permanent lock). Test: after `Retry-After` has expired, the legitimate login succeeds. Recovery behaviour written down. | MVP |
| 8 | Structured log `auth.rate_limited` {ip, timestamp, identifier possibly hashed, never the password}. Test that checks the password is absent from the logs. 2 indicators documented (e.g. N refusals/min from one IP, many distinct identifiers from one IP). | Final |

### Evidence sheet outline (planned, not yet done)

- **Feature / claim**: SEC-AUTH. An attacker can neither hijack the login callback nor test passwords without limit and without leaving traces.
- **Attack scenario**: (a) an unauthenticated attacker forges an authorisation link with a `redirect_uri` close to the legitimate one to steal the code; (b) a bot runs a login loop against a known account. Impact without protection: account takeover, theft of the Service tokens.
- **Planned reproduction**: `scripts/attack/bruteforce-login.sh`; `curl` on the authorisation endpoint with a modified `redirect_uri`; replay of a captured callback URL; Go tests `go test ./internal/auth/...`.
- **Expected observation**: before the protection, the loop gets `401` endlessly. After it, `429` + `Retry-After`, `400` on the invalid target, refusal of the replayed callback, cleaned log lines.
- **Protection (planned location)**: `server/internal/auth/` (allowlist, state, PKCE, nonce), limiting middleware `server/internal/http/middleware/ratelimit.go`, on Android the login module.
- **Verification**: replay the same script against the protected product and compare the dated outputs.
- **Limits (to be specified)**: per-IP limiting can be bypassed by a distributed botnet; the limiting state held in memory is lost on restart if not persisted; PKCE does not protect a compromised device.

### Dependencies and synergies

- Relies on the common base (OIDC + OAuth 2.0 must exist): no catalogue dependency.
- **SEC-THREAT**: the attack chain can start with initial access to the account, and the indicators of criterion 8 can count as SEC-THREAT detection indicators.
- **SYS-OBS** (if selected): the refusal counters can be exposed as metrics.

### Cost, risk, feasibility

- **Estimated cost**: 4 to 6 person-days (web + mobile + tests + doc).
- **Risk: medium**. Criterion 4 (mobile) depends on the Android framework, not yet chosen, and on Android-specific redirects. The rest is well documented (RFC 6749, 7636, 9700).
- **MVP feasibility: partial**. Criteria 1, 2, 5, 6, 7 observable on 14/12 on the web; 3, 4, 8 at the Final.

### Educational justification

It is the most exposed entry point of the product. It forces us to really understand OAuth 2.0 / OIDC (state, PKCE, nonce) instead of using a black-box library, on two clients. This is exactly what the defence asks for: "explain the mechanism and its limits rather than naming it".

**Owner**: raph (gigabyteZ390).

---

## SEC-CRYPTO: Encryption at rest (2 points)

### Client verbatim

> "Assume an attacker obtains the database. Limit what the dump reveals."

### Restated need (proposal)

The AREA server stores the **delegated tokens** (OAuth 2.0 access/refresh tokens) that the hooks need to act without an open client. A database leak (dump, stolen backup) would give the attacker direct access to every user's third-party accounts. We want a PostgreSQL dump to show only authenticated ciphertext for these tokens, the key to be supplied to the server by the environment, and a tampered token to be refused.

Technical proposal: AES-256-GCM (`crypto/cipher` from the Go standard library) with a random nonce per value, a key identifier (`key_id`) stored with the ciphertext to allow rotation, and the key injected through an environment variable or a Docker Compose secret. Passwords are already hashed (argon2id/bcrypt, common base) and are not covered by the encryption.

### Acceptance criteria (verbatim)

1. The group shows what a database dump exposed before encryption and identifies the sensitive data.
2. Third party tokens are encrypted at rest with an authenticated cipher, and the evaluator reads ciphertext in the database.
3. The key lives outside the source, the repository and the database, and its provisioning is documented.
4. No token, in clear or encrypted, appears in the logs of a full AREA run.
5. Key rotation is documented, including what happens to data encrypted with the previous key.
6. A tampered token is detected and refused when the evaluator alters one byte.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | Dated `pg_dump`, **cleaned** (fake tokens of a test account) before encryption, and list of the sensitive data in `docs/en/security/sec-crypto.md`. | MVP |
| 2 | `docker compose exec db psql -c "select key_id, encode(token_ct,'base64') from service_tokens limit 1"` shows ciphertext. Unit tests of the encryption module. | MVP |
| 3 | Key in `AREA_TOKEN_KEY` (or a Compose secret), harmless placeholder in `.env.example`, generation procedure (`openssl rand -base64 32`) documented. Test: the server refuses to start without a valid key. | MVP |
| 4 | Run of a complete AREA, then `docker compose logs server \| grep -E "<token pattern>"` → no result. Automated test that captures the logs of a run. | Final |
| 5 | Rotation doc: new key active for writing, old one kept for reading, re-encryption command `area-cli rotate-keys`, then removal of the old one. Demo of the re-encryption. | Final |
| 6 | `update service_tokens set token_ct = overlay(...)` on one byte, then trigger the hook → GCM authentication failure, token refused, error logged without the token. Dedicated Go test. | MVP |

### Evidence sheet outline (planned, not yet done)

- **Feature / claim**: SEC-CRYPTO. A database dump reveals no usable third-party token, and tampering is detected.
- **Attack scenario**: the attacker has obtained a copy of the database (access to the volume, backup, read-only SQL injection). Target: `service_tokens`. Action: read the tokens and reuse them at the Service, or modify one. Impact without protection: access to all the linked third-party accounts.
- **Planned reproduction**: `scripts/attack/dump-tokens.sh` (pg_dump + grep), then an SQL query that alters one byte and triggers the workflow.
- **Expected observation**: before, tokens readable in the dump. After, unreadable base64 ciphertext; tampering → refusal + `token.decrypt_failed` log without the value.
- **Protection (planned location)**: `server/internal/crypto/` (AES-GCM seal/open, `key_id` management), used only by the token repository `server/internal/store/tokens.go`. Log filtering (a `Secret` type that masks itself as `[REDACTED]`).
- **Verification**: rerun the same dump and the same tampering, compare.
- **Limits (to be specified)**: an attacker who controls the running server reads the key in memory; the key in an environment variable is visible through `docker inspect` to anyone with access to the host; the other personal data (e-mail, workflows) stay in clear unless decided otherwise.

### Dependencies and synergies

- **SYS-BACKUP** (if selected): the criterion "Third party tokens in backups are encrypted, or the documentation states what protects them" is met directly, since the backup contains the ciphertext and not the key.
- **SYS-SECRETS** (if selected): same discipline on the key (`.env.example`, secret scanning).
- **SEC-GDPR**: destroying the key or the ciphertext serves the deletion of the delegated tokens.
- **SEC-THREAT**: protects the "exfiltration / credential collection" step of the chain.

### Cost, risk, feasibility

- **Estimated cost**: 3 to 4 person-days.
- **Risk: low**. The Go standard library is enough, and the scope is limited to one table. Points of attention: rotation (criterion 5) and the log test (criterion 4).
- **MVP feasibility: yes for the most part**. Criteria 1, 2, 3, 6 observable on 14/12 if the encryption is in place from the creation of the token table; 4 and 5 at the Final.

### Educational justification

Low cost for real learning: authenticated encryption, key management and rotation, log discipline. Doing it **from the start** costs less than migrating clear-text tokens later.

**Owner**: Not selected (2026-12-01).

---

## SEC-DEPS: Dependency scanning (1 point)

### Client verbatim

> "Show that vulnerable dependencies become visible and actionable."

### Restated need (proposal)

Three code bases have dependencies: the Go server, the web client (npm), the Android client (Gradle, or that of the chosen framework). We want an automatic scan on every PR in GitHub Actions (`Chezrush/AREA`), a threshold that blocks the merge, a report that can be consulted, a register of accepted exceptions, and monitoring of newly disclosed vulnerabilities.

Tools considered (to be compared): `govulncheck` (Go, only alerts on code that is actually called), `npm audit` / OSV-Scanner (web), OSV-Scanner or Trivy (Android lockfiles and Docker image), Dependabot alerts for monitoring.

### Acceptance criteria (verbatim)

1. Dependency vulnerability scanning runs automatically on every contribution across the server and both clients, through a pipeline, a commit hook or a scheduled job.
2. A stated severity threshold blocks contributions, shown in the automation history or provoked live with a known vulnerable dependency.
3. The current report is reachable, and the group explains its most severe open finding.
4. Accepted findings record rationale and compensating measures.
5. The group explains how a newly disclosed vulnerability reaches its attention.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | `deps-scan` job in `.github/workflows/ci.yml` with three steps (server, web, mobile), visible on every PR. | MVP (server + web), Final (mobile) |
| 2 | Threshold stated in `docs/en/security/sec-deps.md` (proposal: `HIGH` and above block). Demonstration PR that adds a known vulnerable version → red check in the Actions history. Check marked as required on `main` (to be done by Chezrush). | MVP |
| 3 | SARIF/JSON report as a CI artefact and/or GitHub Security tab. Written explanation of the most severe open flaw. | Final |
| 4 | Versioned exceptions file (e.g. `osv-scanner.toml` / `.trivyignore`): identifier, rationale, compensating measure, review date. | Final |
| 5 | Dependabot alerts + weekly scheduled scan (`schedule:` cron) on `main` that opens an issue; written process (who triages, within what time). | MVP |

### Evidence sheet outline (planned, not yet done)

SEC-DEPS is mostly evidence of a process. The model's format still applies:

- **Feature / claim**: SEC-DEPS. A vulnerable dependency above the threshold cannot enter `main` without a traced decision.
- **Attack scenario**: a contributor (or an automatic update) introduces a library with a known CVE. Target: the server and the clients in production. Impact without protection: exploitation of a public flaw.
- **Planned reproduction**: branch `test/deps-vulnerable` that pins a known vulnerable version (to be chosen); opening a PR.
- **Expected observation**: red `deps-scan` check with the CVE/GHSA identifier, merge blocked.
- **Protection (planned location)**: `.github/workflows/ci.yml`, scanner configuration, branch protection.
- **Verification**: removing the vulnerable version → green check.
- **Limits (to be specified)**: vulnerabilities not yet published (0-day); false positives; a malicious dependency without a CVE is not detected; depends on the quality of the vulnerability databases.

### Dependencies and synergies

- Relies on the **CI** required at the MVP (lint, tests, build on every contribution): adding a job costs little.
- **SYS-RELEASE** / **SYS-SECRETS** (if selected): same pipeline.
- **SEC-THREAT**: covers the "supply chain" entry of the threat model.

### Cost, risk, feasibility

- **Estimated cost**: 1.5 to 2.5 person-days.
- **Risk: low**. Mature tools. Points of attention: coverage of the Android client depending on the framework, and a threshold that is too strict and blocks the CI for flaws that cannot be exploited (hence the exceptions register).
- **MVP feasibility: yes** for server + web; mobile as soon as its project exists.

### Educational justification

A small point (1), but it teaches the team to **triage** a vulnerability (is it reachable? which compensating measure?) instead of enduring a report. Setting it up is almost free since the CI is mandatory.

**Owner**: Not selected (2026-12-01).

---

## SEC-GDPR: Personal data compliance (2 points)

### Client verbatim

> "A user must be able to know what personal data we hold, export it and have it deleted without a developer."

### Restated need (proposal)

AREA holds: the account's e-mail and name, the password hash, the linked external OIDC identities, the Services' delegated tokens, workflows and their parameters (which may contain personal data), the execution history (node inputs/outputs: e-mail subjects, file names...), technical logs (IP). The following are needed:

- a versioned **inventory** (data → purpose → location → retention period);
- a web "My data" screen: JSON export + self-service account deletion;
- a deletion that purges the database and **revokes** the tokens at the Services (OAuth revocation endpoint when there is one), then destroys them;
- an automatic purge of the execution history;
- a written policy for backups.

### Acceptance criteria (verbatim)

1. A committed data inventory maps personal data to purpose, storage location and retention.
2. An authenticated user exports their data from the web client in a machine readable file.
3. Account deletion leaves no personal data in the database beyond what is documented as deliberately kept, with its justification.
4. Account deletion revokes or destroys delegated third party tokens.
5. Retention of execution records is stated and technically enforced.
6. What deletion means for backups is documented: rewritten, expired within a stated delay, or replayed on restore.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | `docs/en/security/data-inventory.md`, kept up to date with the schema (reviewed at every migration). | MVP (first version), Final (complete) |
| 2 | Web "My data" screen → `GET /me/export` (described in the OpenAPI) → downloaded JSON file. Translated labels, accessible screen. | Final |
| 3 | `DELETE /me` + script `scripts/gdpr/check-deleted.sql` that searches for the user's id/e-mail in all the tables → no row outside the documented exceptions. Integration test. | Final |
| 4 | Cleaned log of the revocation call per Service + no row left in `service_tokens`. Test with a fake Service. | Final |
| 5 | Period stated (proposal: 30 days); scheduled purge job on the server; test that inserts an old run and checks that it is deleted. | MVP (job), Final (doc + demo) |
| 6 | "Backups" section of the inventory: proposed choice "expired within a stated delay" (backup rotation) or "replayed on restore" (deletion log reapplied). | Final |

### Evidence sheet outline (planned, not yet done)

SEC-GDPR is mostly a compliance requirement. We still keep the shape of the model:

- **Feature / claim**: SEC-GDPR. After deleting their account, no personal data of the user is left in the database outside justified exceptions, and their delegated tokens are unusable.
- **Scenario**: a user deletes their account. Later, someone with access to the database, or the product itself through a hook that stayed active, finds or uses their data. What is at stake: personal data, tokens.
- **Planned reproduction**: create a test account, link a Service, run an AREA, `DELETE /me`, run `check-deleted.sql`, then try to use the old token at the Service.
- **Expected observation**: 0 rows found; the Service answers "token revoked"; no hook runs.
- **Protection (planned location)**: `server/internal/account/delete.go` (cascade deletion transaction + revocation), `server/internal/jobs/retention.go`.
- **Verification**: replay on a populated database, compare before/after.
- **Limits (to be specified)**: some Services have no revocation endpoint (local destruction only); the data already sent to third-party Services by the REActions is outside our control; backups keep the data until they expire.

### Dependencies and synergies

- **SYS-BACKUP**: criterion 6 depends on the backup policy. Without SYS-BACKUP, we document the absence of backups or the planned policy.
- **SYS-OBS**: the purge applies to the same run storage as SYS-OBS. Note that SYS-OBS asks that "Finished runs are never rewritten": deletion is not a rewrite, but this has to be explained.
- **SEC-CRYPTO**: destroying the ciphertext (or a per-user key) makes the tokens unusable, including in backups.
- **ENG-TEMPLATES** (if selected): the data export must not contain tokens, like the export of a template.

### Cost, risk, feasibility

- **Estimated cost**: 4 to 5 person-days.
- **Risk: medium**. A complete deletion touches every table (risk of forgetting one when the schema evolves), revocation depends on each Service, and the backup criterion depends on other choices.
- **MVP feasibility: partial**. Inventory and retention job observable on 14/12; export, deletion and revocation at the Final.

### Educational justification

Forces the team to **know its own data model** from a privacy angle. This directly joins the "persistence model" deliverable. A completely new domain for us.

**Owner**: raph (gigabyteZ390).

---

## SEC-SSRF: SSRF protection (2 points)

### Client verbatim

> "User controlled outbound requests must not reach internal targets."

### Restated need (proposal)

In AREA, the user supplies addresses that the **server** will call: for example an "HTTP request / outgoing webhook" REAction or a "new RSS feed/URL" Action (**proposed** connectors, to be confirmed in the Service catalogue). Without a check, a user can make the server call `http://db:5432`, `http://localhost:8080/admin`, or `169.254.169.254` (cloud metadata). A single hardened outbound HTTP client is needed, used by every node that takes a user URL.

Technical proposal (Go): `http.Transport` with a `net.Dialer.Control` that checks the IP **actually connected to** (against DNS rebinding), a `CheckRedirect` that revalidates or refuses, `https` schemes (and `http` depending on the decision), `Timeout` and `io.LimitReader`.

### Acceptance criteria (verbatim)

1. Before the protection exists, the group demonstrates the attack against a target it controls and states the potential impact.
2. User supplied addresses in private, loopback and reserved ranges are rejected, and the evaluator tries at least three.
3. A target resolving differently at check time and at connection time is blocked, and the mechanism and its limits are documented.
4. Redirects are not followed, or are revalidated with the same rules, and the choice is documented.
5. Accepted schemes follow a documented allowlist.
6. A blocked call leaves a record an operator can inspect.
7. Outbound calls are bounded by a stated timeout and maximum response size, and the evaluator sees a slow or oversized target stopped.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | Target container `ssrf-target` (internal Compose service, `security` profile); workflow that reaches it before protection; dated capture + written impact. **To be done before writing the protection.** | MVP |
| 2 | Go table-driven tests (`127.0.0.1`, `10.0.0.1`, `192.168.1.1`, `169.254.169.254`, `[::1]`, `0.0.0.0`, decimal/octal forms); demo from the builder: saving or running is refused. | MVP |
| 3 | Test domain that alternates between public and private IP (or a test resolver in the Compose); check in `Dialer.Control` on the final IP; test. Mechanism and limits in `docs/en/security/sec-ssrf.md`. | Final |
| 4 | Target that returns `302 → http://ssrf-target`; refusal observed; choice documented. | Final |
| 5 | Scheme allowlist in config + doc; `file://`, `gopher://`, `ftp://` refused (test). | MVP |
| 6 | Structured log `outbound.blocked` {workflow, node, normalised target, reason, timestamp} + run status visible in the history. | MVP |
| 7 | Test targets `slow` (answers after 60 s) and `huge` (infinite stream); stop observed at the stated limit (proposal: 10 s, 1 MiB). | Final |

### Evidence sheet outline (planned, not yet done)

- **Feature / claim**: SEC-SSRF. A user-supplied URL does not let the server reach an internal target.
- **Attack scenario**: an ordinary authenticated user creates a workflow with an HTTP REAction to `http://ssrf-target/secret` (or `http://db:5432`). Target: internal services of the Compose network, cloud metadata. Impact without protection: reading of internal data, scan of the internal network, calls to administration interfaces.
- **Planned reproduction**: `scripts/attack/ssrf.sh` that creates the workflow through the API and triggers it; tests `go test ./internal/outbound/...`.
- **Expected observation**: before, the content of `ssrf-target` comes back in the node output. After, node failed with reason `blocked_private_address`, `outbound.blocked` line in the logs.
- **Protection (planned location)**: `server/internal/outbound/` (single HTTP client imposed on every connector that takes a user URL), validation also when the workflow is saved.
- **Verification**: same script, same target, output compared.
- **Limits (to be specified)**: only covers the calls that go through this client (a connector that created its own `http.Client` would bypass the protection: review rule + test or lint); IPv6 and exotic encodings to be tested; requests to legitimate public targets remain possible (abuse of third parties).

### Dependencies and synergies

- **Strong dependency (catalogue proposal)**: at least one node that accepts a user URL is needed. Without it, SEC-SSRF has no object and must not be selected.
- **SEC-THREAT**: the model must cover "workflow execution and outbound calls". SSRF provides its main mitigation and a credible attack chain.
- **ENG-RETRY / failures**: the timeout and maximum size also serve the requirement "a slow third-party Service does not block the rest".

### Cost, risk, feasibility

- **Estimated cost**: 3 to 5 person-days.
- **Risk: medium**. Criterion 3 (DNS rebinding) is subtle and needs a reproducible test environment; we must also guarantee that every connector goes through the hardened client.
- **MVP feasibility: partial**. Criteria 1, 2, 5, 6 on 14/12 if the HTTP node exists; 3, 4, 7 at the Final.

### Educational justification

The attack most specific to an automation product: AREA **is** an engine that makes outbound requests on behalf of users. It teaches the networking underneath (DNS resolution, TCP connection, redirects), which the team has never looked at from the attack angle.

**Owner**: Not selected (2026-12-01).

---

## SEC-THREAT: Threat modeling (3 points)

### Client verbatim

> "Explain a credible attack chain, what we would observe, and what stops it."

### Restated need (proposal)

Produce a threat model of the whole of AREA, not only the login: assets (accounts, delegated tokens, encryption key, workflows, history), entry points (REST API, OAuth/OIDC callbacks, incoming webhooks from the Services, outbound nodes, mobile client), trust boundaries (Internet ↔ server, server ↔ third-party Services, server ↔ database, engine ↔ data coming from the Services). Proposed method: **STRIDE** on a data flow diagram (DFD). Attack chain described with **MITRE ATT&CK** (named tactics/techniques). Example of a candidate chain (proposal): credential stuffing → account takeover → malicious HTTP workflow (SSRF) → collection of internal data → exfiltration through a REAction.

### Acceptance criteria (verbatim)

1. A threat model covers workflow execution and outbound calls, not only login, with a stated method naming assets, entry points and trust boundaries.
2. One plausible attack chain is documented step by step, from initial access to impact, in the vocabulary of a recognized attack framework.
3. Each step states its mitigation and whether it is implemented today.
4. Each step identifies at least one detection opportunity: what an operator sees, and where.
5. The group plays the whole chain against its controlled environment and keeps evidence of each step.
6. At least two detection indicators are implemented, and replaying the chain raises them where documented.

### Planned observability

| # | Where and how it is observed (proposal) | Milestone |
|---|---|---|
| 1 | `docs/en/security/threat-model.md` + DFD (Mermaid); STRIDE table per boundary, including the execution engine and outbound calls. | MVP (v1), Final (revised) |
| 2 | "Attack chain" section: one step per line, ATT&CK technique (ID + name). | MVP |
| 3 | Column "Mitigation / implemented today? (yes/no/partial, link to code or SEC sheet)", updated at every milestone. | MVP then Final |
| 4 | Column "Detection: what the operator sees, where (log X, metric Y, screen Z)". | MVP |
| 5 | Script `scripts/attack/chain.sh` that plays the chain on the local Compose; folder `docs/en/security/evidence/threat-chain/` (cleaned, timestamped outputs, one per step). | Final |
| 6 | Two coded indicators (proposal: `auth.rate_limited` spike; `outbound.blocked` on a single account); replay of the chain → both appear at the documented locations. | Final |

### Evidence sheet outline (planned, not yet done)

- **Feature / claim**: SEC-THREAT. The documented chain can be played on our environment, and each step is stopped or detected where the document says so.
- **Attack scenario**: the external attacker starts from the Internet without an account; final target: delegated tokens / internal data; actions: the steps of the chain above; impact without protection: compromise of the users' third-party accounts.
- **Planned reproduction**: `scripts/attack/chain.sh` (chains the SEC-AUTH, SEC-SSRF, etc. scripts) against `docker compose --profile security up`.
- **Expected observation**: for each step, the server response + the matching log line / indicator, kept in `evidence/`.
- **Protection (planned location)**: references to the protections specific to each step (SEC-AUTH, SEC-SSRF, SEC-CRYPTO sheets...).
- **Verification**: full replay, comparison of the evidence before/after mitigation.
- **Limits (to be specified)**: only one chain played; insider threats (host administrator) and compromised third-party Services handled on paper only; the model ages if it is not revised.

### Dependencies and synergies

- **Framework for the other SEC features**: serves as the common thread. Every selected SEC-* sheet becomes the mitigation of a step, which makes the defence coherent.
- **SEC-AUTH** (initial access, indicator no. 1), **SEC-SSRF** (discovery/collection), **SEC-CRYPTO** (credential collection), **SEC-DEPS** (supply chain).
- **SYS-OBS** (if selected): the indicators can be exposed as metrics and shown on the dashboard.
- Without SEC-AUTH or SEC-SSRF, mitigations and indicators specific to SEC-THREAT must be implemented, hence a higher cost.

### Cost, risk, feasibility

- **Estimated cost**: 5 to 8 person-days (model + chain script + 2 indicators + evidence), less if SEC-AUTH and SEC-SSRF are selected (reuse).
- **Risk: high**. Category 3: criterion 5 requires playing the **whole** chain and keeping evidence per step; the steps depend on features delivered late; ATT&CK has to be mastered and nobody knows it yet.
- **MVP feasibility: partial**. Criteria 1 to 4 (document) observable on 14/12; 5 and 6 at the Final.

### Educational justification

It is the feature furthest from our experience: it forces us to reason like an attacker about the **whole** product, and to link design, detection and exploitation. It also structures the other SEC choices and directly prepares the individual defence ("explain a credible attack chain").

**Owner**: Not selected (2026-12-01).

---

## Summary table

| ID | Points | Estimated cost (p-d) | Risk | MVP-able | Main dependencies / synergies |
|---|---|---|---|---|---|
| SEC-AUTH | 2 | 4 to 6 | Medium (mobile) | Partial (1, 2, 5, 6, 7) | OIDC/OAuth base; feeds SEC-THREAT; SYS-OBS |
| SEC-CRYPTO | 2 | 3 to 4 | Low | Yes for the most part (1, 2, 3, 6) | SYS-BACKUP (encrypted tokens in backups); SYS-SECRETS; SEC-GDPR |
| SEC-DEPS | 1 | 1.5 to 2.5 | Low | Yes (server + web) | Mandatory GitHub Actions CI; SEC-THREAT (supply chain) |
| SEC-GDPR | 2 | 4 to 5 | Medium | Partial (1, 5) | SYS-BACKUP (criterion 6); SYS-OBS (run retention); SEC-CRYPTO |
| SEC-SSRF | 2 | 3 to 5 | Medium (rebinding) | Partial (1, 2, 5, 6) | **Requires a node with a user URL**; SEC-THREAT; failure handling |
| SEC-THREAT | 3 | 5 to 8 | High | Partial (1 to 4, doc) | Framework for the other SEC; reuses SEC-AUTH / SEC-SSRF; SYS-OBS |
| **Total if all selected** | **12** | **20.5 to 30.5** | | | |

Reminder from the subject: a feature only counts if **all** its criteria are observable; D ≥ 8 for M = 4; observable progress on at least one third of the selected points at the MVP.
