# Breakdown of the project into tasks (Plan → Final)

- **Status**: Proposed, to be validated by the group in review (task T002). The split of the foundation work is a **proposal**: everyone corrects it according to what they know.
- **Date**: 2026-12-01
- **Importable source**: [`taches.csv`](taches.csv) (109 tasks, one row = one issue of the Area Main Project; dependencies separated by `;`).
- **Links**: [`selection-features.md`](selection-features.md) (decided selection, 18 points), [`questions-architecture.md`](questions-architecture.md), [`methode-et-outils.md`](methode-et-outils.md) (Kanban, WIP ≤ 2 per person), [`features/`](features/) sheets, [ADR 0003](../adr/0003-modele-moteur-workflows.md).

**Mapping of owners** (`responsable` column):

| First name | GitHub handle | Features |
|---|---|---|
| raph | gigabyteZ390 | SEC-AUTH (2), SEC-GDPR (2) |
| gab | unknown to date | ENG-ASYNC (3), ENG-RETRY (2) |
| jerem | R0GW1N | AI-PROMPT (1), AI-REVIEW (2) |
| val | Chezrush (sole administrator of the repository: CI, secrets, Epitech mirror) | SYS-K8S (3), SYS-OBS (3) |

## 1. Summary

| | |
|---|---|
| Tasks | 109 (Plan 6, MVP 43, Final 60) |
| Estimated workload | 100.75 pd (person-days), i.e. 24.5 to 25.75 pd per member |
| MVP critical path | 13 tasks then the demo, from 01/12 to 15/12, carried mostly by the workflow engine (jerem) |
| MVP margin | **1 day** (end-to-end test finished on 13/12, preparation on 14/12, demo on 15/12) |
| Points with observable progress at the MVP | ENG-RETRY 2 + AI-PROMPT 1 + SEC-AUTH 2 + SYS-OBS 3 + ENG-ASYNC 3 = 11 points touched. Minimum required: 18 / 3 = **6** |

Each task has a verb and a verifiable result, an owner, dates, an estimate and its dependencies. Feature tasks cite the acceptance criteria they make observable. Unit tests, the OpenAPI update and the documentation are part of each task (definition of "done", `methode-et-outils.md`): they are not duplicated as separate tasks, except for cross-cutting tests (OpenAPI conformance, functional tests, audits).

## 2. Assumptions (to be confirmed)

1. **MVP demo date: 15/12/2026** (week of 14/12, exact date on My not verified).
2. **Christmas holidays: 19/12 → 04/01**, to be confirmed. Capacity **reduced, not zero**: 2.4 to 3.5 pd per member, on small and independent tasks (services 3 to 6, K8S manifests, `/metrics`, SEC-GDPR retention, mobile screen). No task of the critical path is placed there.
3. **Capacity**: about 10 pd per member between 01/12 and 15/12 (calendar days, weekends included). This is **heavy**: 10 to 11 pd planned per member over this period. If the 07/12 review shows a delay, we cut from the list in section 4 rather than postpone the demo.
4. Dates are in calendar days; a task may start the day its dependency ends (hand-over within the day).
5. **Selection decided** on 01/12 (18 points, [`selection-features.md`](selection-features.md)), revisable only once, in T044; after 15/12, the Final tasks only complete the criteria of the 8 selected features.
6. **Selected providers**: Google, Discord, Spotify, GitHub, Twitch, Microsoft (6 services over OAuth2, S = 6 ≥ 5) on a shared **connector library** (T017). T005 fixes the Actions/REActions (A + R ≥ 10) and the 2 MVP services (T028, T029); the other 4 arrive in the Final (T049, T050, T051, T097).
7. **Stack**: Go server (ADR 0001 Accepted), Expo mobile (ADR 0002 Proposed, group comparison in `docs/en/mobile/`: remaining are the review T008, the APK-in-container proof T009, the acceptance T010), engine ADR 0003, PostgreSQL ADR 0004 (T006), web React + Vite ADR 0005 (Accepted on 08/12, Next.js rejected, T007), hooks ADR 0006.
8. **ADR 0006 to be revised**: ENG-ASYNC requires "*an existing broker or job queue*". T034 (gab, 02-04/12) compares a PostgreSQL-backed queue (River type) and Redis/NATS with a spike, revises ADR 0006 and writes ADR 0010. The hooks (T023, T024) depend on it.
9. **No session ADR** (group decision): the session strategy is settled by the spike T025.
10. **Foundation without a feature**: token encryption (ADR 0007, T015, T016, T066) and dependency scanning in CI (T035, T061) remain owed by the foundation (secrets never exposed, CI on every contribution) and earn no points. The ADRs remain owed by the foundation (ADR 0008 CI/CD in T072, 0009 storage of executions in T103, 0010 work queue in T034).
11. **SYS estimates**: the SYS-K8S + SYS-OBS tasks total 8.75 pd, below the range of the sheets (12 to 17 pd). This is why val carries the least foundation work in the Final: the gap is absorbed by his remaining capacity.
12. The sheets ENG-ASYNC, ENG-RETRY (T092) and AI-REVIEW (T093) are being written on 01/12, planned to be finished on 02/12.

## 3. Workload per member and per milestone (pd)

| Member | Plan | MVP | Final | **Total** | of which features | of which foundation |
|---|---|---|---|---|---|---|
| raph | 0.5 | 10 | 14.75 | **25.25** | 8.75 | 16.5 |
| gab | 0.5 | 9.5 | 15.25 | **25.25** | 8.25 | 17 |
| jerem | 0.25 | 10.5 | 15 | **25.75** | 8.75 | 17 |
| val | 1.25 | 9.75 | 13.5 | **24.5** | 8.75 | 15.75 |
| **Team** | 2.5 | 39.75 | 58.5 | **100.75** | 34.5 | 66.25 |

"Features" counts the feature tasks, their sheets and their documentation (including the spike T034, which serves ENG-ASYNC). Distribution over time (planned pd, spread uniformly over the duration of each task):

| Member | 01-15/12 | 16-18/12 | Holidays 19/12-04/01 | 05-17/01 |
|---|---|---|---|---|
| raph | 10.5 | 2.35 | 2.4 | 10 |
| gab | 10 | 2 | 3.5 | 9.75 |
| jerem | 10.75 | 2.5 | 3.25 | 9.25 |
| val | 11 | 2 | 3.5 | 8 |

**Logic of the split of the foundation work (proposed)**, aligned with each person's features:

- **raph**: selected services and their components (T005), session (T025), accounts, confirmation by email, OIDC, token lifecycle, web client and builder, web a11y audit, presentation. The OAuth callbacks and the login belong to SEC-AUTH; account export and deletion to SEC-GDPR.
- **gab**: work queue (revised ADR 0006, ADR 0010), hooks and deduplication, hook → queue → engine wiring, initial OpenAPI, mobile client (ADR 0002 review, APK proof, screens), mobile a11y audit, services no. 4 and no. 5, README, post-mortem. ENG-ASYNC and ENG-RETRY touch the same executor as the hooks.
- **jerem**: persistence (ADR 0004), token storage (ADR 0007), catalogue and `about.json`, engine (validation, substitution, executor, run history), functional tests, web list/history screens, i18n, HOWTOCONTRIBUTE, service no. 3. AI-PROMPT and AI-REVIEW are engine node types. More foundation work, because his features are the lightest (3 points).
- **val**: Go skeleton + Compose, PostgreSQL, CI and dependency scanning, Project issues, OAuth2 of the services and MVP services no. 1-2, OpenAPI conformance test, ADR 0008 and automatic deployment, APK in Compose, service no. 6, delivery. Less foundation work in the Final: SYS-K8S and SYS-OBS (6 points) are the heaviest features.

One feature task leaves its owner, for technical coherence: T065 (SEC-AUTH on the mobile login, by gab who builds the mobile client). The mobile screen for pending reviews (T098) stays with jerem and relies on gab's list screen (T058).

## 4. Critical path to the MVP

Chain that fixes the date (each task waits for the previous one):

| # | ID | Task | Owner | Dates |
|---|---|---|---|---|
| 1 | T001 | Present the plan | val | 01/12 |
| 2 | T002 | Validate selection, owners and breakdown | raph | 02/12 |
| 3 | T011 | Go server skeleton + Docker Compose | val | 02-03/12 |
| 4 | T013 | PostgreSQL + migrations | val | 04/12 |
| 5 | T017 | Service/Action/REAction abstraction, connector library, registry | jerem | 05/12 |
| 6 | T019 | `GET /about.json` schema v1 | jerem | 06/12 |
| 7 | T020 | Workflow model + validation at save time | jerem | 07-08/12 |
| 8 | T021 | `{{ }}` substitution | jerem | 09/12 |
| 9 | T022 | Executor, run history, timeouts | jerem | 10-11/12 |
| 10 | T036 | ENG-ASYNC: queue + separate worker | gab | 11/12 |
| 11 | T030 | Hook → queue → engine | gab | 12/12 |
| 12 | T041 | End-to-end workflow (1 trigger + condition + 2 reactions) tested in CI | jerem | 13/12 |
| 13 | T045 | Prepare the demo, verif-jalon, backup recording, tag v0.2.0 | jerem | 14/12 |
| — | T046 | **MVP demo** | val | **15/12** |

**Branches that converge without a margin of their own** (marked `critique = oui` in the CSV):

- queue and hooks: T034 work-queue spike (02-04/12) → T023 deduplication spike (05-07/12) → T024 hooks (08-10/12) → T036;
- authentication and delegated access: T025 session (03-04/12) → T026 accounts (05-07/12) → T027 OAuth2 + encrypted tokens (08-09/12) → T028/T029 MVP services (10-11/12) → T030;
- builder: T033 minimal web builder (10-12/12) → T041;
- choice of services: T005 (02-03/12) → T017.

**Margin: 1 day.** jerem carries 7 of the 13 tasks of the chain: this is the first risk of the MVP. Planned countermeasures:

- T020 to T022 follow the already written ADR 0003, so no design time to add;
- if T022 slips, we cut first (in this order): T039 (idempotency, ENG-RETRY stays in progress), T040 (AI-PROMPT), T094 (SYS-OBS immutability), visual confirmation of the builder (workflow saved through the documented API). Without these tasks, ENG-ASYNC (T036), SEC-AUTH (T095, T096) and ENG-RETRY (T037, T038) keep at least 7 points in observable progress (10 with SYS-OBS criterion 1, carried by T022), above the 6 required;
- checkpoints: the review of **07/12** (T020 started? T026 and T023 finished?) and of **11/12** (T022 and T024 finished?).

## 5. Catalogue points observable at the MVP

"Observable progress on at least one third of the selected catalogue points" (`area-project.pdf`): 6 points out of 18 are needed. The tasks that count are marked ✔ in the "MVP point" column of section 8.

| Feature (pts) | Criteria observable on 14/12 | Tasks | Complete at the MVP? |
|---|---|---|---|
| ENG-RETRY (2) | 1 to 7 | T037, T038, T039 | yes (targeted) |
| AI-PROMPT (1) | 1, 3, 4 | T040 | no (2, 5 in the Final) |
| SEC-AUTH (2) | 1, 2, 5, 6, 7 | T095, T096 | no (3, 4, 8 in the Final) |
| SYS-OBS (3) | 1, 2 | T022, T094 | no (3 to 6 in the Final) |
| ENG-ASYNC (3) | 1, 2 | T034, T036 | no (3, 4, 5 in the Final) |
| SEC-GDPR, AI-REVIEW, SYS-K8S | none | — | Final |

## 6. Overview (work packages and milestones)

```mermaid
gantt
    title AREA: work packages and milestones (assumptions: MVP 15/12, holidays 19/12-04/01)
    dateFormat YYYY-MM-DD
    axisFormat %d/%m
    section Milestones
    Plan                         :milestone, m1, 2026-12-01, 0d
    MVP demo (feature freeze)    :milestone, m2, 2026-12-15, 0d
    Final delivery               :milestone, m3, 2027-01-17, 0d
    Defence                      :crit, 2027-01-18, 3d
    section Decisions
    Sheets, services, ADRs, queue/session/hooks spikes :2026-12-01, 7d
    section Server foundation
    Skeleton, database, catalogue, auth, OAuth2   :crit, 2026-12-02, 8d
    Engine, hooks, queue, services 1-2          :crit, 2026-12-07, 7d
    Accounts (mail, OIDC), services 3-6         :2026-12-16, 20d
    section Web
    Pages, catalogue, minimal builder          :2026-12-04, 9d
    Full builder, history, tests         :2027-01-05, 5d
    section Mobile
    ADR 0002 review, APK proof        :2026-12-02, 17d
    Mobile client, APK                         :2026-12-19, 23d
    section Features
    ENG-RETRY, AI-PROMPT, SEC-AUTH, SYS-OBS, ENG-ASYNC (MVP) :2026-12-11, 4d
    AI-REVIEW, SEC-GDPR, SYS-K8S, SYS-OBS, ENG-ASYNC, SEC-AUTH :2026-12-16, 27d
    section Documentation and verification
    CI, scan, OpenAPI, conformance test      :2026-12-03, 10d
    MVP preparation                            :crit, 2026-12-14, 1d
    a11y audits, documentation, SEC sheets               :2027-01-10, 6d
    Post-mortem, backup demo, presentation :2027-01-15, 3d
```

## 7. Coverage of the requirements

| Requirement of the subject | Tasks |
|---|---|
| Foundation: accounts, confirmation, local auth, OIDC | T025, T026, T031, T047, T048 |
| Delegated access, encrypted tokens, lifecycle, secrets never exposed | T015, T016, T027, T052, T066 |
| Catalogue + versioned `about.json`, connector library | T017, T019, T032 |
| Engine, validation, substitution, ≥ 4 reactions | T020, T021, T022, T041, T053 |
| Hooks + deduplication + work queue (ADR) | T034, T023, T024, T036, T030 |
| 6 OAuth2 services, A + R ≥ 10 | T005, T028, T029, T049, T050, T051, T097 |
| Web builder, web client | T014, T031-T033, T054, T055 |
| Mobile client, configurable URL, APK via Compose | T008-T010, T057-T061 |
| Served OpenAPI + conformance test | T018, T042 |
| i18n and WCAG AA of both clients, audit report | T014, T057, T074-T077 |
| 8 selected features | SEC-AUTH T095, T096, T062, T065, T082 ; SEC-GDPR T063, T064, T067, T068, T083 ; ENG-ASYNC T034, T036, T100 ; ENG-RETRY T037-T039 ; AI-PROMPT T040, T099 ; AI-REVIEW T069-T071, T098 ; SYS-K8S T105-T108 ; SYS-OBS T022, T094, T101-T104 ; documentation T109, T110, T081 |
| ADRs | 0003 engine (written), 0004 persistence T006, 0005 web T007, 0006 hooks revised + 0010 work queue T034/T023, 0002 mobile T008-T010, 0007 tokens T015, 0008 CI/CD T072, 0009 single storage of executions T103 |
| Documentation | T043, T052, T078-T083, T104, T109, T110 |
| Verification (CI from week 1, dependency scanning, tests, automatic deployment) | T012, T035, T041, T042, T053, T056, T061, T073, T085 |
| Milestones (demo, updated plan, backup, post-mortem, presentation) | T044-T046, T086-T091 |

## 8. Plan and MVP tasks

| ID | Task | Owner | pd | Start | End | Depends on | Crit. | MVP point |
|---|---|---|---|---|---|---|---|---|
| T001 | Present the plan at the defence and record the feedback in an issue | val | 0.5 | 01/12 | 01/12 | — | **yes** |  |
| T002 | Validate in review the selection of the 18 points, the owners, the architecture questions and this breakdown | raph | 0.5 | 02/12 | 02/12 | T001 | **yes** |  |
| T003 | Update CLAUDE.md (M=4, members raph/gab/jerem/val, stack, features, next milestone MVP) | val | 0.25 | 02/12 | 02/12 | T002 |  |  |
| T004 | Create the issues of the breakdown in the AREA Project with milestones Plan/MVP/Final | val | 0.5 | 05/12 | 05/12 | T002 |  |  |
| T092 | Write the ENG-ASYNC and ENG-RETRY sheets (verbatim criteria, observability per criterion, milestone) | gab | 0.5 | 01/12 | 02/12 | — |  |  |
| T093 | Write the AI-REVIEW sheet (verbatim criteria, observability per criterion, milestone) | jerem | 0.25 | 01/12 | 02/12 | — |  |  |
| T005 | Define the Actions/REActions of the 6 selected services on real needs (A+R≥10) | raph | 1 | 02/12 | 03/12 | T002 | **yes** |  |
| T006 | Accept ADR 0004 PostgreSQL persistence after cross-review | jerem | 0.5 | 02/12 | 02/12 | T002 |  |  |
| T007 | Accept ADR 0005 React + Vite web client after cross-review | raph | 0.25 | 02/12 | 02/12 | T002 |  |  |
| T008 | Cross-review the group's mobile comparison and ADR 0002 (Expo, Proposed) | gab | 0.5 | 02/12 | 03/12 | T002 |  |  |
| T011 | Create the Go server skeleton (config by env, structured logs without secrets) launched by docker compose up | val | 1 | 02/12 | 03/12 | T002 | **yes** |  |
| T012 | Set up the GitHub Actions CI lint + test + build on every PR | val | 0.75 | 03/12 | 03/12 | T011 |  |  |
| T013 | Add PostgreSQL to Compose with versioned migrations and initial schema | val | 1 | 04/12 | 04/12 | T011, T006 | **yes** |  |
| T014 | Initialise the React + Vite + TS web client with FR/EN i18n and lint, served by Compose | raph | 0.75 | 04/12 | 04/12 | T007, T012 |  |  |
| T015 | Write ADR 0007 token storage (authenticated encryption, key_id, rotation) | jerem | 0.5 | 03/12 | 03/12 | T006 |  |  |
| T016 | Implement the authenticated token encryption module; refuse to start without AREA_TOKEN_KEY | jerem | 1 | 04/12 | 05/12 | T015, T011 |  |  |
| T017 | Define the Service/Action/REAction abstraction, the connector library (shared OAuth2 client) and the registry | jerem | 0.75 | 05/12 | 05/12 | T013, T005 | **yes** |  |
| T018 | Write the initial OpenAPI description and serve it with a browsable interface (Scalar, ADR 0012) | gab | 0.75 | 04/12 | 05/12 | T011 |  |  |
| T019 | Expose GET /about.json conforming to schema v1, generated from the registry and tested | jerem | 0.5 | 06/12 | 06/12 | T017, T018 | **yes** |  |
| T020 | Implement the workflow model and structural validation at save time (CRUD /workflows) | jerem | 2 | 07/12 | 08/12 | T019, T013 | **yes** |  |
| T021 | Implement the {{ }} substitution: declared keys, refusal outside declaration, deterministic missing value | jerem | 1 | 09/12 | 09/12 | T020 | **yes** |  |
| T022 | Implement the executor (linear chain + condition), the run history (runs, run_nodes) and the per-service timeouts | jerem | 1.5 | 10/12 | 11/12 | T021 | **yes** | SYS-OBS ✔ |
| T023 | Validate the hook deduplication (revised ADR 0006) with a spike (replayed occurrence, restart) | gab | 1 | 05/12 | 07/12 | T013, T034 | **yes** |  |
| T024 | Implement the hooks (scheduled polling + webhooks) with deduplication by persisted occurrence key | gab | 2 | 08/12 | 10/12 | T023, T017 | **yes** |  |
| T025 | Choose the session strategy (opaque session or JWT + rotating refresh) with a spike measuring revocation | raph | 0.75 | 03/12 | 04/12 | T002 | **yes** |  |
| T026 | Implement registration, local login and session according to the strategy chosen in T025 | raph | 1.5 | 05/12 | 07/12 | T025, T013, T018 | **yes** |  |
| T027 | Implement the OAuth2 flow to connect a service and the encrypted token storage (with refresh) | val | 1.5 | 08/12 | 09/12 | T026, T016, T017 | **yes** |  |
| T028 | Implement MVP service no. 1 (among the 6, OAuth2) via the library: one Action and one REAction | val | 1 | 10/12 | 11/12 | T027, T024 | **yes** |  |
| T029 | Implement MVP service no. 2 (among the 6, OAuth2) via the library: two REActions | val | 1 | 10/12 | 11/12 | T027 | **yes** |  |
| T030 | Wire the hooks to the engine through the queue: an event starts the workflow without an open client | gab | 0.5 | 12/12 | 12/12 | T036, T028 | **yes** |  |
| T031 | Build the web pages registration, login and logout (i18n, errors tied to the field) | raph | 1 | 08/12 | 08/12 | T026, T014 |  |  |
| T032 | Build the web pages catalogue (from /about.json) and service connection | raph | 0.75 | 09/12 | 09/12 | T019, T031 |  |  |
| T033 | Build the minimal web builder: trigger, condition, reactions, key mapping | raph | 2 | 10/12 | 12/12 | T020, T021, T032 | **yes** |  |
| T034 | Choose the work queue (PostgreSQL-backed queue River type vs Redis/NATS) with a spike, revise ADR 0006 and write ADR 0010 | gab | 1 | 02/12 | 04/12 | T002 | **yes** | ENG-ASYNC ✔ |
| T035 | Add to CI a scan of server + web dependencies and a weekly scan (foundation, light) | val | 0.5 | 05/12 | 05/12 | T012 |  |  |
| T036 | ENG-ASYNC: enqueue the work and run it in a separate worker; the triggering request answers before the end | gab | 1 | 11/12 | 11/12 | T022, T024, T034 | **yes** | ENG-ASYNC ✔ |
| T037 | ENG-RETRY: automatically retry failed nodes, bounded count and increasing delays, policy in configuration | gab | 1 | 12/12 | 13/12 | T022 |  | ENG-RETRY ✔ |
| T038 | ENG-RETRY: keep exhausted work in a consultable and replayable dead letter store | gab | 1 | 13/12 | 14/12 | T037 |  | ENG-RETRY ✔ |
| T039 | ENG-RETRY: protect a REAction with a side effect by an idempotency key and explain retry/persistence/idempotency | gab | 0.75 | 14/12 | 14/12 | T037, T028 |  | ENG-RETRY ✔ |
| T040 | AI-PROMPT: version the instructions in prompts/<name>/<version>.yaml and provide make prompt-compare on a deterministic implementation | jerem | 1 | 12/12 | 12/12 | T017 |  | AI-PROMPT ✔ |
| T041 | Demonstrate a workflow 1 trigger + condition + 2 reactions end to end, covered by a functional test in CI | jerem | 1 | 13/12 | 13/12 | T030, T033, T029 | **yes** |  |
| T042 | Complete the OpenAPI of the MVP endpoints and add the conformance test in CI | val | 0.75 | 12/12 | 12/12 | T018, T026, T020 |  |  |
| T043 | Write the first technical documentation (README install/launch, workflow model, persistence) | val | 0.5 | 14/12 | 14/12 | T041 |  |  |
| T044 | Update the plan and write the analysis of the changes (+ decision on revising the selection) | val | 0.75 | 14/12 | 14/12 | T041 |  |  |
| T045 | Prepare the MVP demo: run verif-jalon, demo script, backup recording, tag v0.2.0 | jerem | 0.75 | 14/12 | 14/12 | T041, T042, T035, T036, T038, T039, T040, T094, T095, T096 | **yes** |  |
| T046 | Defend the MVP milestone (live demo) | val | 0.25 | 15/12 | 15/12 | T043, T044, T045 | **yes** |  |
| T094 | SYS-OBS: make completed runs immutable (UPDATE refused in the database, rewrite test) and expose GET /runs/{id} | val | 0.75 | 13/12 | 13/12 | T022 |  | SYS-OBS ✔ |
| T095 | SEC-AUTH: apply an exact allowlist of redirects and refuse an unsolicited or replayed callback | raph | 1 | 13/12 | 13/12 | T027 |  | SEC-AUTH ✔ |
| T096 | SEC-AUTH: rate-limit registration/login (429 + Retry-After, window that expires, no permanent lockout) | raph | 1 | 14/12 | 14/12 | T026 |  | SEC-AUTH ✔ |

## 9. Final tasks

| ID | Task | Owner | pd | Start | End | Depends on | Crit. |
|---|---|---|---|---|---|---|---|
| T009 | Prove on the Expo PoC: list from the API, configurable server URL, TalkBack, APK built in a container | gab | 1.5 | 16/12 | 17/12 | T008, T046 |  |
| T010 | Move ADR 0002 mobile client to Accepted (or replace it) according to the proof T009 | gab | 0.5 | 18/12 | 18/12 | T009 |  |
| T047 | Implement account confirmation by email (single-use token, expiry, dev SMTP in Compose) | raph | 1 | 16/12 | 17/12 | T046 |  |
| T048 | Implement the OIDC login and the documented link external identity ↔ local account | raph | 1.5 | 17/12 | 21/12 | T047 |  |
| T049 | Implement service no. 3 (among the 6) via the library: two components | jerem | 1 | 22/12 | 04/01 | T046 |  |
| T050 | Implement service no. 4 (among the 6) via the library: two components | gab | 1 | 19/12 | 04/01 | T046 |  |
| T051 | Implement service no. 5 (among the 6) via the library: two components | gab | 1 | 19/12 | 04/01 | T046 |  |
| T052 | Document and test the lifecycle of delegated tokens (refresh, revocation, expiry) | raph | 0.75 | 22/12 | 04/01 | T046 |  |
| T053 | Demonstrate a useful workflow with 4 or more reactions, covered by a functional test | jerem | 1 | 05/01 | 06/01 | T049, T050, T051, T097 |  |
| T054 | Complete the web builder: guided data mapping, condition with two branches, free number of reactions | raph | 2 | 05/01 | 07/01 | T046 |  |
| T055 | Build the web screens list, activation and history of workflows | jerem | 1 | 16/12 | 18/12 | T046 |  |
| T056 | Add the functional tests of the main web journey (registration → creation of an AREA) | jerem | 1 | 08/01 | 09/01 | T054, T047 |  |
| T057 | Create the Android skeleton with configurable server URL, FR/EN i18n and login | gab | 1.5 | 19/12 | 04/01 | T010, T046 |  |
| T058 | Build the mobile screen workflow list with activation/deactivation | gab | 1.5 | 05/01 | 06/01 | T057 |  |
| T059 | Build the mobile screen execution history | gab | 1 | 09/01 | 10/01 | T058, T055 |  |
| T060 | Produce the installable APK via Docker Compose and expose it to the web client | val | 1 | 05/01 | 05/01 | T057 |  |
| T061 | Add mobile lint, tests and build to the CI (+ mobile dependency scan) | val | 0.5 | 06/01 | 06/01 | T060, T035 |  |
| T062 | SEC-AUTH: protect the authorisation code with PKCE (web) and log rate-limited attempts without passwords | raph | 1 | 05/01 | 06/01 | T095, T096, T048 |  |
| T063 | SEC-GDPR: commit the inventory of personal data (purpose, storage, retention) and the backup policy | raph | 0.75 | 18/12 | 18/12 | T046 |  |
| T064 | SEC-GDPR: set the retention of execution records and apply it with a tested purge job | raph | 0.75 | 22/12 | 04/01 | T094 |  |
| T065 | SEC-AUTH: demonstrate the same protections on the mobile login (PKCE, redirect, replay) | gab | 1 | 09/01 | 10/01 | T062, T057 |  |
| T066 | Test the absence of tokens in the logs of a complete run and equip key rotation (re-encryption) | jerem | 1.5 | 07/01 | 08/01 | T053 |  |
| T067 | SEC-GDPR: export one's data from the web (GET /me/export, JSON) including SYS-OBS traces and AI-REVIEW suspended runs | raph | 1.25 | 07/01 | 08/01 | T069, T102, T063 |  |
| T068 | SEC-GDPR: delete the account (DELETE /me) with SYS-OBS traces, suspended reviews and delegated tokens revoked or destroyed | raph | 1.5 | 09/01 | 10/01 | T067 |  |
| T069 | AI-REVIEW: review node that suspends the run (nothing after it runs), persistent across restarts, without a model call | jerem | 1.5 | 16/12 | 18/12 | T046 |  |
| T070 | AI-REVIEW: list pending reviews on the web with the produced value; approval resumes the chain with the edited value | jerem | 1.5 | 05/01 | 06/01 | T069, T055 |  |
| T071 | AI-REVIEW: end as "rejected" (distinct from "failed") and apply the terminal state after the configured delay | jerem | 1 | 19/12 | 04/01 | T069 |  |
| T072 | Write ADR 0008 CI/CD and automatic deployment | val | 0.5 | 16/12 | 16/12 | T046 |  |
| T073 | Set up automatic deployment from main | val | 1.5 | 17/12 | 18/12 | T072 |  |
| T074 | Audit the web client against WCAG AA (axe, Lighthouse, keyboard) and fix | raph | 1 | 10/01 | 11/01 | T054, T055 |  |
| T075 | Audit the Android client (Accessibility Scanner, TalkBack, 48 dp, font size) and fix | gab | 1 | 12/01 | 12/01 | T059 |  |
| T076 | Write the accessibility audit report of both clients | gab | 0.5 | 14/01 | 14/01 | T074, T075 |  |
| T077 | Check both languages on the whole main journey (web and mobile) | jerem | 0.5 | 12/01 | 12/01 | T056, T059 |  |
| T078 | Write HOWTOCONTRIBUTE: add a Service, an Action, a REAction, a node type | jerem | 1 | 12/01 | 13/01 | T053 |  |
| T079 | Finalise the documentation of the workflow model, the failure semantics and the persistence model | jerem | 1 | 11/01 | 11/01 | T053 |  |
| T080 | Complete the README (installation, public API, commands, artefacts, use of AI) | gab | 1 | 13/01 | 13/01 | T060, T073, T079 |  |
| T081 | Assemble the documentation of the 8 features: one link or command per acceptance criterion | gab | 0.75 | 14/01 | 14/01 | T062, T065, T068, T104, T108, T109, T110 |  |
| T082 | Write the SEC-AUTH evidence sheet | raph | 0.75 | 13/01 | 13/01 | T062, T065 |  |
| T083 | Write the SEC-GDPR evidence sheet | raph | 0.75 | 12/01 | 12/01 | T068 |  |
| T085 | Run verif-jalon Final and fix the gaps (quantities on the least complete client) | raph | 0.75 | 15/01 | 15/01 | T081, T077, T076, T082, T083 |  |
| T086 | Write the post-mortem (successes, failures, changes, proofs that changed our minds) | gab | 1 | 16/01 | 16/01 | T085 |  |
| T087 | Update the final planning artefacts (planned vs actual, real workload) | val | 0.5 | 16/01 | 16/01 | T085 |  |
| T088 | Record the backup demo of the final product | jerem | 0.5 | 16/01 | 16/01 | T085 |  |
| T089 | Prepare the final presentation and rehearse it | raph | 1 | 16/01 | 16/01 | T085 |  |
| T090 | Deliver: tag v1.0.0, CHANGELOG, resynchronisation of the Epitech repository | val | 0.25 | 17/01 | 17/01 | T086, T087, T088, T089, T080 |  |
| T091 | Defend the Final milestone (presentation and live demo) | val | 0.25 | 18/01 | 20/01 | T090 |  |
| T097 | Implement service no. 6 (among the 6) via the library: two components | val | 1 | 19/12 | 04/01 | T046 |  |
| T098 | AI-REVIEW: show pending reviews on mobile, read-only (action reserved to the web) | jerem | 0.75 | 09/01 | 09/01 | T070, T058 |  |
| T099 | AI-PROMPT: choose the version by node configuration (rollback on the next run) and commit 10 entries + 2 dated comparisons | jerem | 1.25 | 19/12 | 04/01 | T040 |  |
| T100 | ENG-ASYNC: stop the worker, enqueue, restart without loss; capacity by configuration; documented bounded third-party timeouts | gab | 1.5 | 07/01 | 08/01 | T036 |  |
| T101 | SYS-OBS: expose GET /metrics (Prometheus format: number of runs, failure rate, duration) computed from the runs table | val | 1 | 19/12 | 04/01 | T094 |  |
| T102 | SYS-OBS: provision Prometheus and Grafana in Compose, dashboard populated after a few runs without manual tuning | val | 1 | 06/01 | 07/01 | T101 |  |
| T103 | SYS-OBS: web "Activity" screen (runs over a period, AREAs failing the most) and ADR 0009 single storage of executions | val | 1.5 | 07/01 | 08/01 | T102, T055 |  |
| T104 | SYS-OBS: write docs/en/features/sys-obs.md (observable location of each criterion) | val | 0.25 | 13/01 | 13/01 | T103 |  |
| T105 | SYS-K8S: version the manifests (deployments, services, ingress, ConfigMap, Secret from example) with minimal probes | val | 1.5 | 19/12 | 04/01 | T046 |  |
| T106 | SYS-K8S: run the product on a local cluster (kind or k3d), web reachable through the Ingress | val | 1 | 09/01 | 09/01 | T105, T060 |  |
| T107 | SYS-K8S: scale server and worker to 2 replicas; delete a pod during a curl loop that stays green | val | 1 | 10/01 | 10/01 | T106, T100 |  |
| T108 | SYS-K8S: rehearse the diagnosis of a deliberately broken component (get, describe, logs) and document it | val | 0.75 | 11/01 | 11/01 | T107 |  |
| T109 | ENG-RETRY/ENG-ASYNC: write docs/en/features (observable location of each criterion) | gab | 0.5 | 11/01 | 11/01 | T100, T039 |  |
| T110 | AI-PROMPT/AI-REVIEW: write docs/en/features (observable location of each criterion) | jerem | 0.5 | 10/01 | 10/01 | T098, T099, T071 |  |

## 10. Consistency check

A check script (outside the repository) verifies: owner ∈ {raph, gab, jerem, val}, start ≤ end, each dependency exists and ends at the latest on the start day of the task, no MVP task after 15/12, no task after 17/01 except the defence (T091), and computes workloads and critical path. Result on 01/12: **no error**. The highest daily peak is 1.3 pd (raph, 07/01).

At each weekly review, the status of the issues in the Area Main Project is authoritative; this file is updated at the MVP (T044) and at the Final (T087).
