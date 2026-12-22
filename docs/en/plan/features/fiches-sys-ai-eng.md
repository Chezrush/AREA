# Candidate sheets: SYS, AI and ENG domains

> **Selection decided on 2026-12-01**: AI-PROMPT (owner: jerem), SYS-K8S and SYS-OBS (owner: val) are selected (see [`../selection-features.md`](../selection-features.md)). The sheets of the features that were not selected are kept as a record of the exploration.

Working document for the **Plan** milestone (01/12/2026). It does not set the selection: for each candidate feature, it gives what is needed to decide.

- Source: `area-additional_features.pdf` (v6.4.0) and `area-project.pdf`. Verbatims and acceptance criteria are copied **as they are** (in English).
- Everything that is not a quotation is a **proposal** from the team: endpoints, commands, tools, paths, costs and milestones may change.
- Milestones: **MVP** = 14/12/2026 (the subject requires observable progress on at least one third of the selected points), **Final** = 17/01/2027 (every criterion observable).
- Assumed stack: Go server (ADR 0001), PostgreSQL (proposed, not decided yet), web SPA, Android, Docker Compose, GitHub Actions on `Chezrush/AREA`.
- Costs in person-days (p-d), tests and documentation included.
- Owner: given in each sheet (selection decided on 2026-12-01).

---

## AI-GUARD: Prompt injection defense (2 points)

**Client verbatim**: « Text written outside my company must not steer your robot, and my employees' names must not reach the model provider. »

**Reworded need (proposal)**: a "guard" node type is placed before any processing of third-party text (e-mail body, message, issue received by a hook). It pseudonymises personal data (for example names, e-mails, phone numbers) before the outbound request, then restores them in the output. Third-party content stays **data** and never becomes an instruction. Blocked attempts are logged with the date and the originating AREA.

**Acceptance criteria**

1. A committed corpus of at least twenty attack payloads states the effect each one attempts. One command runs it through the node and reports, per payload, that the declared keys are unchanged and that the effect did not happen.
2. Third party content is never treated as an instruction. The evaluator follows one payload to the side of the boundary it lands on.
3. The personal data categories the node removes are a fixed, documented list held in the node configuration.
4. Three planted identifiers of those categories are absent from the outbound request, which the evaluator reads before it leaves.
5. The node output restores the three identifiers byte for byte.
6. Blocked attempts are recorded with their date and originating AREA.
7. Everything is demonstrated on an implementation returning its input unchanged, with no model called. AI-NODE is not required, and a deterministic implementation shared with it counts once.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Corpus `server/testdata/guard/payloads.yaml` (≥ 20 entries, `effect` field); command `make guard-check` (or `go test ./internal/nodes/guard -run Corpus -v`) that prints one line per payload: keys unchanged, effect absent | MVP: corpus and command on 5 to 10 payloads; Final: 20 |
| 2 | The prompt separates instructions from data (delimited block, separate field); the doc `docs/en/features/ai-guard.md` traces one payload from end to end and shows which field it lands in | Final |
| 3 | Fixed list in the node configuration (for example `pii_categories: [person_name, email, phone]`), documented | MVP |
| 4 | "Inspection" mode: the outbound request is written out (debug log without secrets or endpoint `GET /admin/guard/last-request`) before it is sent to the fake provider | Final |
| 5 | Unit test of the pseudonymisation/restoration round trip with a byte-for-byte comparison; demonstration on a real workflow | MVP (test); Final (demo) |
| 6 | Table `guard_events (date, area_id, payload_hash, reason)`; visible through documented SQL or an admin screen | Final |
| 7 | "Echo" implementation of the model provider (returns the input as it is), chosen by configuration | MVP |

**Dependencies and synergies**

- **Does not require AI-NODE**: checked, criterion 7: "AI-NODE is not required". The deterministic implementation (here: an implementation that returns its input unchanged, with no call to the model) **counts only once** if it is shared with AI-NODE: checked, same criterion.
- A **node** still has to be built (criterion 1 says "runs it through the node") together with a model access abstraction, even a fake one.
- Synergy with AI-PROMPT: same provider abstraction, same deterministic implementation. According to the text, it "counts once": the same work cannot be presented twice as effort.
- Synergy with SYS-OBS (criterion 6: blocked attempts can join the execution records) and ENG-ADMIN (consultation).

**Cost**: 4 to 6 p-d. **Risk: medium.** Byte-for-byte reversible pseudonymisation and the corpus of 20 attacks need care. Without AI-NODE, the client need ("the model provider") is demonstrated on a fake provider: a credible use case is needed so that the node does not look added "for the numbers".

**MVP feasibility**: partial (node, echo implementation, category list, first payloads).

**Educational value**: AI and application security, a domain the team has not explored (it has only measured back-end performance). It forces the data/instruction boundary to be formalised, which is also useful for the `{{ ... }}` substitution of the common base.

**Owner**: Not selected (2026-12-01).

---

## AI-PROMPT: Prompt versioning (1 point)

**Client verbatim**: « When a prompt change breaks the sorting, I want the old one back tonight and the two compared. »

**Reworded need (proposal)**: the instructions sent to the model (for example an e-mail sorting prompt) are versioned files kept outside the Go code, with an identifier and a date. The node chooses its version by configuration; a rollback needs neither a recompilation nor an image redeployment. A command compares two versions on a committed set of inputs.

**Acceptance criteria**

1. Every instruction sent to a model lives in a versioned artifact outside the source code, with a version identifier and a date.
2. The version a node uses is configuration, and a rollback takes effect on the next run without touching the source code.
3. One command runs two versions over a committed set of at least ten inputs and prints the same named measure for each, side by side.
4. The command runs with no model available, on a deterministic implementation this requirement carries. Neither AI-NODE nor AI-EVAL is required, and a deterministic implementation shared with them counts once.
5. At least two dated comparisons are committed with the version identifiers they compared.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Directory `prompts/<name>/<version>.yaml` (fields `id`, `date`, `text`), mounted in the container; no prompt in the code (checkable with grep) | MVP |
| 2 | Version in the node configuration (database or variable); demo: change the version through the API or the builder, run again, see the new version in the execution record | Final |
| 3 | `make prompt-compare A=v1 B=v2` on `prompts/<name>/inputs/` (≥ 10 inputs): side-by-side table of a named measure (for example "accuracy" against an expected label) | MVP (command); Final (10 inputs) |
| 4 | The command runs with the deterministic implementation, without network | MVP |
| 5 | `docs/en/features/ai-prompt/comparisons/YYYY-MM-DD-v1-vs-v2.md` (at least two) | Final |

**Dependencies and synergies**

- **Requires neither AI-NODE nor AI-EVAL**: checked (criterion 4). The deterministic implementation is **carried by AI-PROMPT** ("a deterministic implementation this requirement carries") and counts once if it is shared: checked.
- Nuance: criterion 4 says "this requirement carries". The deterministic implementation is therefore part of the AI-PROMPT deliverable, not only of another node.
- With a deterministic implementation, the measure risks being identical for both versions: the deterministic implementation has to be sensitive to the prompt (proposal: rules derived from the prompt file) so that the comparison shows something.
- Synergy with AI-GUARD (same abstraction) and SYS-OBS (prompt version in the execution record).

**Cost**: 2 to 3 p-d. **Risk: low to medium.** The code is simple; the risk is a worthless comparison if the deterministic implementation ignores the prompt.

**MVP feasibility**: yes for 1, 3 and 4; partial for 2 and 5.

**Educational value**: configuration management and reproducibility applied to AI; small cost, a good complement to AI-GUARD.

**Owner**: jerem (R0GW1N).

---

## ENG-ADMIN: Administration area (2 points)

**Client verbatim**: « Support must administer the product without opening the database or stealing user credentials. »

**Reworded need (proposal)**: an `admin` role on the server, an administration section in the web client: list and disable users and services, inspect a user's AREA without ever seeing third-party tokens, and log every administration action.

**Acceptance criteria**

1. An administrator role protects an administration area, and a normal user is refused.
2. Administrators can inspect and disable users and services: a disabled user can no longer authenticate, and AREA depending on a disabled service stop triggering.
3. Administrators can inspect user AREA without learning third party tokens.
4. State changing administrative actions are audited with actor and time.
5. The administration area links to execution records rather than duplicating them when SYS-OBS is also selected.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Endpoints `/admin/*` in OpenAPI; `403` described for a normal user; integration test; "Administration" web screen | MVP |
| 2 | `PATCH /admin/users/{id}` and `PATCH /admin/services/{id}`; demo: login refused after deactivation; the hook of the disabled service no longer triggers (engine test) | Final |
| 3 | `GET /admin/users/{id}/areas`: OpenAPI schema without a token field; test that checks that no token is in the response | MVP |
| 4 | Table `admin_audit (actor_id, action, target, at)`; "Audit log" web screen | Final |
| 5 | If SYS-OBS is selected: links from the admin screen to the SYS-OBS execution records (no copy). Otherwise the criterion does not apply | Final |

**Dependencies and synergies**

- **With SYS-OBS**: checked, criterion 5: the administration area **links to** the SYS-OBS execution records instead of duplicating them.
- With AI-GUARD: blocked attempts can be consulted here.
- Common base: the role relies on local/OIDC authentication; the constraint "secrets never returned to clients" applies (criterion 3).
- Builder and i18n/WCAG: the admin web screens are part of the accessibility audit and must be translated.

**Cost**: 4 to 6 p-d (server + web + tests). **Risk: low to medium.** The delicate point is "AREA depending on a disabled service stop triggering": the hook engine has to check the state of the service.

**MVP feasibility**: partial (role, 403 refusal, inspection without tokens).

**Educational value**: access control, audit and web, far from the back-end performance work already explored. It also prepares the demonstration of the "never trust the client" principle.

**Owner**: Not selected (2026-12-01).

---

## ENG-ADR: Architecture decision records (1 point)

**Client verbatim**: « Leave the reasons behind important architecture choices, not a novel. »

**Reworded need (proposal)**: formalise in `docs/en/adr/` the decisions the project already requires (stack, persistence, hooks, CI/CD, workflow engine) with the same template, a date, a status and replacement links.

**Acceptance criteria**

1. At least three significant architecture decision records are committed, one of them about the workflow engine, each saying why it deserved a record.
2. Each gives context, real alternatives, decision and accepted consequences.
3. Rejected alternatives are rejected for this project, not declared universally bad.
4. Records are dated and carry a status, and superseded decisions point to their replacement.
5. Any group member can say what the product would look like under a rejected option the evaluator picks.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | `docs/en/adr/`: `0001-technologie-serveur.md` already exists; add persistence, hooks and **workflow engine**; "Why an ADR" section in each | Plan/MVP: 3 ADRs; Final: workflow engine ADR finalised |
| 2 | Common template (`docs/en/adr/README.md`): Context, Alternatives, Decision, Consequences | MVP |
| 3 | Cross-review in the PR: each rejected option is rejected "for this project" | MVP |
| 4 | `Date` and `Status` header (proposed / accepted / superseded by ADR-XXXX); at least one real replacement if a decision changes | MVP (headers); Final (possible replacements) |
| 5 | Oral: rehearsal where each member describes the product under a randomly drawn rejected option | Final |

**Dependencies and synergies**

- **ADR on the workflow engine**: checked, exact wording: "one of them about the workflow engine".
- The common base already requires ADRs (three stack comparisons, hooks, CI/CD): the marginal cost is low, but it counts as a point only if the criteria above are met (status, date, replacement, oral defence).

**Cost**: 1 to 2 p-d on top of the ADRs already required. **Risk: low.** The only risk is criterion 5: each member has to master all the rejected options.

**MVP feasibility**: yes (already started with ADR 0001).

**Educational value**: little technical discovery ("comfort" choice), but it strengthens the individual defence required at Final. To be taken as a complement, not as a pillar.

**Owner**: Not selected (2026-12-01).

---

## SYS-BACKUP: Backup and restore (2 points)

**Client verbatim**: « Do not tell me you have backups; restore one. »

**Reworded need (proposal)**: a backup service in Docker Compose makes a timestamped `pg_dump` at a fixed interval to a volume separate from the PostgreSQL container; a single script restores a chosen backup; the maximum loss follows from the interval.

**Acceptance criteria**

1. Timestamped database backups run on a schedule and are stored outside the database container.
2. A single documented command or script restores a backup.
3. The evaluator destroys data and sees a successful restore, with the product working on the previous data.
4. The worst case data loss is stated and follows from the schedule.
5. Third party tokens in backups are encrypted, or the documentation states what protects them.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | `backup` service in `docker-compose.yml` (cron or loop); files `backups/area-YYYYMMDD-HHMMSS.dump` on a volume or a host directory | MVP |
| 2 | `scripts/restore.sh <file>` documented in the README | MVP |
| 3 | Demo: `DROP`/`DELETE` on a table, `scripts/restore.sh`, then login and workflows found again in the web client | MVP (repeated at Final) |
| 4 | `docs/en/ops/backup.md`: "interval N min, maximum loss N min + dump duration" | MVP |
| 5 | If SEC-CRYPTO is selected, tokens are already encrypted in the database, so encrypted in the dump. Otherwise: file encryption (for example `age`/`gpg`) or documentation of the protection | Final |

**Dependencies and synergies**

- **SEC-CRYPTO + SYS-BACKUP**: criterion 5 is met naturally if tokens are encrypted at rest (SEC-CRYPTO criterion 2). Caution: the key must not end up in the backup (SEC-CRYPTO: "The key lives outside the source, the repository and the database").
- Depends on the persistence choice (PostgreSQL proposed).
- Synergy with SYS-K8S if selected (CronJob instead of a Compose service): to be decided.

**Cost**: 2 to 3 p-d. **Risk: low.** Points to watch: restoring while the server is running (open connections), consistency with hooks already processed (a restore must not replay old occurrences as new ones).

**MVP feasibility**: yes, fully observable on 14/12 except possibly criterion 5.

**Educational value**: operations and disaster recovery, a domain not explored; short and convincing demonstration. The interaction with hook deduplication is a real architecture question.

**Owner**: Not selected (2026-12-01).

---

## SYS-HEALTH: Health checks (1 point)

**Client verbatim**: « Tell me which dependency is failing. »

**Reworded need (proposal)**: a machine-readable `GET /health` endpoint that details the database, each OIDC provider and the hook scheduler, answers in less than a second and discloses nothing sensitive.

**Acceptance criteria**

1. A machine readable HTTP health endpoint reports each dependency separately: at least the database, the third party authentication providers and whatever runs the hooks.
2. A required dependency failure turns the answer into a failing status.
3. The evaluator stops the database container and sees it identified.
4. Checks are bounded, so the endpoint answers within one second even when a dependency is unreachable.
5. No secret, connection string or stack trace is exposed.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | `GET /health` described in OpenAPI: `{"status":"fail","checks":{"database":{...},"oidc_google":{...},"hooks_scheduler":{...}}}` | MVP |
| 2 | HTTP `503` and `status: fail` if a required dependency fails; test | MVP |
| 3 | Demo: `docker compose stop db` then `curl -s localhost:8080/health \| jq` | MVP |
| 4 | Go context with a timeout per check, in parallel; test with a dependency that does not answer, measured with `curl -w %{time_total}` | MVP |
| 5 | Generic error messages; test that checks that no DSN is in the response | MVP |

**Dependencies and synergies**

- SYS-K8S and SYS-RELEASE **do not depend on it** (checked: "never requires SYS-HEALTH" in both sheets). The endpoint can still be reused as a probe or as a post-deployment check if both are taken.
- Depends on having an identifiable hook scheduler (hooks ADR).

**Cost**: 1 to 1.5 p-d. **Risk: low.**

**MVP feasibility**: yes, complete.

**Educational value**: a small point, close to the back end already mastered; mainly useful as an operations building block. To be taken to complete a total, not to learn.

**Owner**: Not selected (2026-12-01).

---

## SYS-K8S: Container orchestration (3 points)

**Client verbatim**: « Run the product on an orchestrated cluster and survive the loss of one application instance. »

**Reworded need (proposal)**: versioned Kubernetes manifests (`deploy/k8s/`) for server, web, database and HTTP entry point; a local cluster (kind or k3d) during the defence; the server in several replicas that survives the deletion of a pod.

**Acceptance criteria**

1. The Kubernetes manifests for the whole product are versioned in a dedicated directory, covering deployments, services, entrypoint, configuration and secrets.
2. The product runs on a local or managed cluster during the defense, and the evaluator reaches the web client through its entrypoint.
3. The server runs with multiple replicas and keeps answering when the evaluator deletes one.
4. Configuration and secrets come from cluster objects, not from images or container files. This requirement carries its own minimal probes and secret wiring, and never requires SYS-HEALTH or SYS-SECRETS.
5. The group diagnoses a deliberately broken component with the cluster command line.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | `deploy/k8s/` (Deployments, Services, Ingress, ConfigMap, Secret built from a non-sensitive example); `kubectl apply -k deploy/k8s` | MVP (skeleton); Final |
| 2 | Local `kind`/`k3d`; Ingress URL opened by the evaluator | Final |
| 3 | `replicas: 2+`; `kubectl delete pod <server-xxx>` during a `curl` loop that stays green | Final |
| 4 | `envFrom` ConfigMap/Secret; minimal readiness/liveness probes specific to the manifests | Final |
| 5 | Demo: broken image or missing variable, then `kubectl get pods`, `describe`, `logs` | Final |

**Dependencies and synergies**

- **Independent of SYS-HEALTH and SYS-SECRETS**: checked, criterion 4: "carries its own minimal probes and secret wiring, and never requires SYS-HEALTH or SYS-SECRETS".
- **Strong architecture constraint**: several server replicas mean that hooks must not run twice (database lock, leader election or a separate scheduler). To be settled in the hooks ADR as early as the Plan.
- Docker Compose remains mandatory (common base): two deployment paths to maintain.
- Synergy with SYS-RELEASE (images published by tag consumed by the manifests).

**Cost**: 6 to 9 p-d. **Risk: high.** Local cluster on the defence machines (resources, network, Ingress), instance loss that reveals in-memory state, double execution of hooks, learning time (nobody has recorded experience).

**MVP feasibility**: partial at best (basic manifests, local deployment on one machine); most of it is at Final.

**Educational value**: the most instructive in systems, and it forces a real architecture question (hooks in multi-instance). In return, 3 high-risk points: to be taken only if a member commits to it early.

**Owner**: val.

---

## SYS-OBS: Observability (3 points)

**Client verbatim**: « I need to understand a workflow execution after it happened and see the product's behavior over time. »

**Reworded need (proposal)**: each workflow execution writes an immutable record (AREA, user, duration, inputs/outputs per node, outcome) in a single table; the server exposes `/metrics` in Prometheus format; Prometheus and Grafana are provisioned by Docker Compose; the web client shows the history and the AREA that fail the most.

**Acceptance criteria**

1. Every workflow run writes a persisted record: AREA, user, timing, nodes run with their inputs and outputs, and outcome.
2. Finished runs are never rewritten, and the enforcement is explained.
3. Run count, failure rate and duration are exposed over HTTP in a documented format that a monitoring tool of the market reads without adaptation.
4. A provisioned dashboard comes up with the stack, populated after a few runs, with no manual setup.
5. From the web client alone, the evaluator learns how much the product ran over a period and which AREA fails most.
6. The history, the metrics and the web views read one single store of execution records.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Tables `runs` and `run_nodes`; `GET /runs/{id}` in OpenAPI | MVP |
| 2 | PostgreSQL trigger or SQL permissions that refuse `UPDATE` on a finished run; test that attempts the rewrite; explanation in `doc/` | MVP (mechanism); Final (doc) |
| 3 | `GET /metrics` (Prometheus exposition format) | Final |
| 4 | `prometheus` and `grafana` services in Compose, provisioning through files (`deploy/grafana/`) | Final |
| 5 | "Activity" web screen: number of runs over a period, AREA that fail the most | Final |
| 6 | Metrics and views computed from the `runs` table (no separate in-memory counters); to be justified in an ADR | Final |

**Dependencies and synergies**

- **ENG-ADMIN** links to these records (checked, ENG-ADMIN criterion 5): no duplication.
- The mobile client must "show what workflows did" (common base): it can read the same records.
- Criterion 6: the metrics must be derived from the same store. A classic in-memory Prometheus counter is not enough (separate counters): proposal to compute the metrics through queries on `runs`, which touches performance, a domain already explored.
- Synergy with AI-GUARD (blocked attempts), AI-PROMPT (prompt version in the run).
- Beware of secrets: node inputs/outputs must contain no token (common base; SEC-CRYPTO "No token... appears in the logs").

**Cost**: 6 to 8 p-d. **Risk: medium.** Volume and confidentiality of the stored inputs/outputs; "single store" constraint; Grafana provisioning.

**MVP feasibility**: partial (persisted and immutable records observable as early as 14/12: the MVP workflow produces them).

**Educational value**: covers persistence, operations and web; it is also the backbone of engine debugging. Large product value, covers the mobile need of the base.

**Owner**: val.

---

## SYS-RELEASE: Release automation (2 points)

**Client verbatim**: « I want to know exactly which version is running, and get yesterday's back in minutes when today's breaks. »

The catalogue specifies: "The common base requires automated checks and deployment. This requirement extends it to versioned, traceable and reversible releases."

**Reworded need (proposal)**: GitHub Actions builds the server and web images on every merge to `main`, tags them by SHA, publishes them to GHCR; a `vX.Y.Z` tag creates a GitHub Release with the APK and the changelog; the deployment pulls the published images, checks the result and automatically goes back to the previous version on failure.

**Acceptance criteria**

1. Every integration into the main branch builds the server and web client images once, tags them with the commit they come from, and publishes them to a registry, and the evaluator pulls one by its tag.
2. Pushing a version tag produces a release by automation, referencing its published images, carrying the installable Android application, and listing a changelog generated from the history since the previous release.
3. The deployment runs the published images and never builds on its target, and the evaluator matches the version reported by the running product to a release and its commit.
4. A deployment whose post-deployment check fails is stopped and the previous release is put back without human action, shown in the automation history or provoked live with a deliberately broken release. This check never requires SYS-HEALTH.
5. A single documented command or action redeploys any earlier release, and the evaluator does it.
6. A live status badge in the README.md shows the state of the main branch and leads to its latest run.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | Workflow `.github/workflows/publish.yml` → `ghcr.io/chezrush/area-server:<sha>`; `docker pull` by the evaluator | MVP |
| 2 | Workflow on `v*`: GitHub Release + APK + generated changelog (Conventional Commits) | MVP (tag v0.2.0 at the milestone) |
| 3 | `GET /version` (commit, version) in OpenAPI; deployment Compose with `image:` only, without `build:` | Final |
| 4 | Deployment job with a post-deployment check (for example `curl /version` + minimal journey) then automatic rollback; demo with a deliberately broken release | Final |
| 5 | Manual `workflow_dispatch` action (input: tag) or `scripts/deploy.sh vX.Y.Z` | Final |
| 6 | GitHub Actions badge in `README.md` | MVP |

**Dependencies and synergies**

- **Builds on the CI** required at MVP (lint, tests, build on every contribution): checked in the text ("extends" the common base).
- Post-deployment check **without SYS-HEALTH**: checked ("This check never requires SYS-HEALTH").
- Open question: **deployment target** (server, VM, cluster?). The repository is public: deployment secrets are managed by Chezrush (sole admin).
- Synergy with SYS-K8S (manifests that consume the tagged images) and with the resynchronisation to the Epitech repository.

**Cost**: 4 to 6 p-d. **Risk: medium.** Deployment target to be found; signed APK build in CI; automatic rollback is tricky to demonstrate.

**MVP feasibility**: partial (images published by SHA, badge, first tagged release).

**Educational value**: CI/CD and traceability, a domain not explored, and it extends an obligation of the base (deployment without a manual step at Final): little wasted effort.

**Owner**: Not selected (2026-12-01).

---

## SYS-SECRETS: Secrets management (1 point)

**Client verbatim**: « Prove secrets do not leak through source, images or logs. »

**Reworded need (proposal)**: secret scanning of the content and the history, a complete `.env.example`, startup from a fresh clone, secrets injected through the environment only, logs checked.

**Acceptance criteria**

1. Secret scanning over current content and history is clean, or every historical secret is documented as revoked, with the proof.
2. A complete .env.example documents every required variable with a description and a harmless placeholder.
3. A fresh clone configured from the example file starts a running product, and the evaluator does it.
4. Secrets reach containers through the environment or an orchestrator secret mechanism, never through committed files or baked images.
5. No secret appears in any service log, and the evaluator greps a full run.

**Observability (proposal)**

| # | Where and how | Milestone |
|---|---|---|
| 1 | `gitleaks detect` (full history) as a CI job and as a local command; clean report or revocation sheet | MVP |
| 2 | Commented `.env.example` (already required by CLAUDE.md) | MVP |
| 3 | Demo: `git clone`, `cp .env.example .env`, `docker compose up` | MVP |
| 4 | `env_file`/`environment` in Compose; image inspection (`docker history`, `docker run ... env`) without secrets | MVP |
| 5 | Demo: full run then `docker compose logs \| grep -E '<values from .env>'` with no result; logging that masks sensitive fields | Final |

**Dependencies and synergies**

- **CI**: the catalogue text does not impose it (it requires a scan "over current content and history", without saying where it runs). Wiring it to the CI is a **proposal**, consistent with SEC-DEPS.
- Partly overlaps the common base ("secrets never logged or returned") and SEC-CRYPTO criterion 4 (no token in the logs).
- Point of attention: the history imported from the Epitech repository (#4) must be scanned too.

**Cost**: 1 to 2 p-d. **Risk: low**, unless a secret is found in the imported history (revocation to be proved).

**MVP feasibility**: yes for 1 to 4; 5 at Final when real tokens circulate.

**Educational value**: small cost, covers obligations of the base; training in secret hygiene in a public repository.

**Owner**: Not selected (2026-12-01).

---

## Summary

| ID | Points | Domain | Cost (p-d) | Risk | MVP-able | Dependencies / synergies |
|---|---|---|---|---|---|---|
| AI-GUARD | 2 | AI / security | 4-6 | medium | partial | no prerequisite (not AI-NODE); deterministic implementation shared with AI-PROMPT counted once |
| AI-PROMPT | 1 | AI | 2-3 | low-medium | partial | no prerequisite (neither AI-NODE nor AI-EVAL); carries its deterministic implementation |
| ENG-ADMIN | 2 | software engineering | 4-6 | low-medium | partial | links to SYS-OBS runs if selected |
| ENG-ADR | 1 | software engineering | 1-2 | low | yes | workflow engine ADR; base ADRs |
| SYS-BACKUP | 2 | systems | 2-3 | low | yes | persistence; SEC-CRYPTO for tokens in dumps |
| SYS-HEALTH | 1 | systems | 1-1.5 | low | yes | none (neither K8S nor RELEASE depends on it) |
| SYS-K8S | 3 | systems | 6-9 | high | partial | neither SYS-HEALTH nor SYS-SECRETS; multi-instance hooks; SYS-RELEASE |
| SYS-OBS | 3 | systems | 6-8 | medium | partial | single store; feeds ENG-ADMIN and the mobile client |
| SYS-RELEASE | 2 | systems | 4-6 | medium | partial | base CI; deployment target; not SYS-HEALTH |
| SYS-SECRETS | 1 | systems | 1-2 | low | yes | CI proposed (not imposed); imported history |

Reminder from the subject: the selection is decided at the Plan, revisable once only at the MVP, then frozen. With M = 4, at least 8 points are needed (D ≥ 8). The decided selection amounts to 18 (`../selection-features.md`).
