# Project management method and tools

> **Status: Proposed, to be validated by the group** (Plan milestone, 2026-12-01).
> What is marked "in place" can be verified in the repository; what is marked "proposed" or "to be specified" is not yet adopted.

## 1. Context that constrains the choice

| Constraint | Value |
| --- | --- |
| Team | 4 members: raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush, sole administrator of the repository) |
| Duration | ~8 weeks: start ~2026-11-23, final delivery 2027-01-17 |
| Fixed milestones | Plan 2026-12-01 · MVP week of 2026-12-14 · Final Product 2027-01-17 · defence 18–20/01/2027 |
| Break | Christmas holidays, dates **to be confirmed** (assumption ~19/12–04/01): reduced and irregular availability |
| Availability | Part time (other projects and courses in parallel) |
| Technical organisation | Parallel work on server / web / mobile, decoupled by the OpenAPI contract and the discovery endpoint (`about.json`) |

The schedule is therefore dictated by three external dates, not by an internal cadence. The method must above all make progress towards each milestone visible and absorb a two-week break.

## 2. Methods compared

### Options

- **Light Scrum**: one-week sprints, planning, review and retrospective at each sprint, backlog prioritised by a rotating Product Owner.
- **Kanban with WIP limits**: continuous flow on a board, number of tasks in progress capped per person, prioritisation as we go, one periodic review.
- **Shape Up (adapted)**: long cycles (here, one cycle per milestone) with a shaping phase ("shaping") and a fixed budget ("appetite"); the scope adjusts, not the date.

### Criteria for our context

| Criterion | Light Scrum (1-week sprints) | Kanban + WIP | Adapted Shape Up |
| --- | --- | --- | --- |
| Alignment with 3 fixed milestones | Medium: sprints do not land exactly on the milestones | Good: the board is cut by milestone | Good: one cycle = one milestone |
| Overhead of ceremonies | High for 4 part-time people (≈ 3 meetings / week) | Low (one weekly review) | Medium (shaping at the start of the cycle) |
| Handling of holidays | Poor: empty or overrunning sprints, distorted velocity | Good: the flow slows down without breaking the method | Medium: the MVP → Final cycle is long and blurry |
| Visibility of progress | Good (burndown) but costly to maintain | Good: board + columns + GitHub milestones | Low day to day |
| Parallel client / server work | Neutral | Good: everyone pulls their column, the OpenAPI contract decouples | Neutral |
| Suited to 4 part-time people | Medium | Good | Medium (designed for full-time teams) |
| Main risk | Rituals abandoned after 2 weeks | Drift without a deadline if nobody prioritises | Late discovery of a scope that is too large |

An option is not rejected because it would be bad in general: Scrum assumes a regular availability that we do not have during the holidays, and Shape Up assumes full-time cycles.

### Proposed conclusion

**Kanban with WIP limits, paced by a weekly review and aligned on the three milestones**, with one borrowing from Shape Up: at the start of each milestone, we fix the scope (the "appetite") and we cut scope rather than move the date. Main reason: an unfinished feature is worth 0 points (`CLAUDE.md`, Quantities section), so it is better to finish a few than to start many, which the WIP limit enforces.

## 3. Concrete operation (proposed)

### Board (GitHub Project "Area Main" no. 19)

| Column | Entry | Exit |
| --- | --- | --- |
| Backlog | Issue created from a template | Meets the definition of "ready" |
| Ready | Ready, prioritised, milestone set | A member assigns it to themselves and creates their branch |
| In progress | Branch `<type>/<N>-<description>` created | PR opened with `Closes #N` |
| In review | PR opened, reviewer assigned | PR approved by another member, checks green |
| Done | PR merged, issue closed automatically | — |

The statuses `In progress` and `In review` are already those of `CONTRIBUTING.md`. The exact presence of the other columns on the Project is **to be verified**.

**WIP limits**: at most **2 issues `In progress` per person**; at most **4 PRs `In review`** for the whole team (beyond that, we review before starting anything else).

### Rituals

| Ritual | When | Duration | Content |
| --- | --- | --- | --- |
| Asynchronous check-in | Every working day, in writing | 2 min | Done / in progress / blocked, on the team channel (tool to be specified) |
| Weekly review | Monday (day to be confirmed) | 30 min | Walk through the board from right to left, progress towards the milestone, re-prioritisation, assignment |
| Milestone scoping | The day after each milestone | 45 min | Scope of the next milestone, issues created, what we cut if needed |
| Retrospective | After each milestone (Plan, MVP, Final) | 20 min | What worked, what we change; decisions noted |
| PR review | Continuously, within 24 working hours | — | A member other than the author |

### Definition of "ready" (Ready)

- Issue created from a template in `.github/ISSUE_TEMPLATE/`;
- an owner, at least one `type:*` label and one `area:*` label, a milestone;
- verifiable acceptance criterion, dependencies indicated;
- if the issue touches the API: endpoint and responses (errors included) described or to be described in the OpenAPI.

### Definition of "done" (Done)

Takes up the checklist of `.github/pull_request_template.md`:

- lint, tests and build green; tests added for the success **and** failure paths;
- inputs validated on the server side;
- OpenAPI description up to date (errors included) and contract test green;
- no hard-coded catalogue in a client;
- visible feature available on web **and** mobile, or an issue opened for the other client;
- WCAG AA and texts translated into all languages on the screens touched;
- documentation up to date (README, HOWTOCONTRIBUTE, `doc/`, ADR, `SEC-*` sheet where relevant), `CHANGELOG.md` entry;
- no secret, variables documented in `.env.example`;
- PR reviewed and approved by another member, then merged.

As long as the lint/test/build CI does not exist, the first line is checked by hand by the author and the reviewer.

## 4. Tools

| Tool | Usage | Justification | Alternative rejected for this project | State |
| --- | --- | --- | --- | --- |
| GitHub Project "Area Main" no. 19 (user `Chezrush`) | Kanban board, statuses, milestones | Natively linked to issues and PRs: the status follows the PR without double entry | Trello, Jira: tool separate from the code, double entry | In place |
| GitHub Issues + forms | One task = one issue; templates `fonctionnalite.yml`, `bug.yml`, `tache.yml` (labels `type:feature`, `type:bug`, `type:chore` set automatically) | Uniform mandatory fields, issue → PR traceability | Task list in a shared document: no link with the code | In place (`.github/ISSUE_TEMPLATE/`) |
| Short branches + PR + Conventional Commits | Trunk-based: `main` the only durable branch, branch `<type>/<N>-<description>`, reviewed PR `Closes #N` | Readable history for the individual defence, basis for the CHANGELOG and semver | Git Flow (`develop`, `release/*`): too heavy for 4 people and 8 weeks | In place (`CONTRIBUTING.md`, `.github/pull_request_template.md`) |
| `CHANGELOG.md` + semver tags | One tagged version per milestone | Required by the subject; makes each milestone reproducible | — | File in place, tags **to do** |
| GitHub Actions | Mirror of `main` to the Epitech repository on every push | The working repository `Chezrush/AREA` is public, Actions is available there | Manual mirror: likely to be forgotten at delivery time | In place (`.github/workflows/mirror.yml`) |
| GitHub Actions (CI) | Lint, tests, build and OpenAPI contract test on every PR; automatic deployment at the Final Product | Blocks the merge if a check fails | External CI (GitLab CI, CircleCI): one more tool and more secrets | Server in place (`.github/workflows/ci.yml`); web, mobile and ADR 0008 **to do** |
| Docker Compose | Build and launch server, web and the APK build | Requirement of the foundation: reproducible build | Documented manual installation: not reproducible | Server in place (`compose.yaml`, ADR 0011); web and APK **to create** |
| OpenAPI + Scalar interface served by the server | Client ↔ server contract, decoupling of parallel work | The contract is authoritative: code generated by oapi-codegen, and a test fails if it diverges | Hand-written API documentation: diverges from the code; Swagger UI: replaced by Scalar (ADR 0012) | In place (`server/api/openapi.yaml`, `/api/docs`) |
| Markdown in `doc/` (+ ADRs in `docs/en/adr/`) | Documentation versioned with the code, reviewed in PRs | Documentation is part of the deliverable and is written in the same PR | GitHub wiki, Notion: outside PR review, outside history | In place (`docs/en/adr/0001-technologie-serveur.md`, `docs/en/server/`) |
| Claude Code | Writing documentation and templates, tooling, issues; skills `/issue`, `verif-jalon`, `a11y-area`; hook `garde-git.sh` that blocks forced push and push to `main`, `deny` rules on `git commit` / `git push` | Speeds up writing without removing responsibility: the members commit, review and defend | — | In place (`.claude/`), declared in the "Use of AI" section of `README.md` |
| Team communication | Daily asynchronous check-in, quick questions | — | — | **To be specified by the group** (tool not documented in the repository) |

### Observable traces (as of 2026-12-01)

- History (`git log --format='%an %ad %s' --date=short`): 26 commits from 2026-11-23 to 2026-12-01, in Conventional Commits format, merges via PRs #5 to #10 (e.g. `Merge pull request #10 from Chezrush/feat/benchmark-server`).
- Issues #1 to #4 and branches named after them (`chore/1-claude-code`, `chore/2-organisation-github`, `docs/3-fichiers-depot`, `chore/4-import-historique`).
- Gaps already visible, to be corrected: a few commits carry an inaccurate type (`fix: change arborecence for doc` belongs to `docs:` or `refactor:`); two CI commits landed directly on `main` (`chore(ci): add mirroring…`, `chore(ci): fix mirroring…`) whereas the rule requires a PR; `CLAUDE.md` mentions `/docs`, the repository uses `doc/`.

## 5. Main risks

| # | Risk | Probability / impact | Mitigation |
| --- | --- | --- | --- |
| 1 | **Christmas holidays**: two weeks of low capacity between MVP and Final | High / high | A really working MVP before departure; everyone announces their availability in review; issues of the period small and independent; no structuring work (stack change, engine overhaul) started just before |
| 2 | **Bus factor**: a component known by only one person (engine, OAuth, mobile) | Medium / high | Mandatory review by another member; ADR and documentation in the same PR; rotation of reviewers on critical areas; everyone must be able to demonstrate a component that is not theirs |
| 3 | **Dependence on third-party APIs** (quotas, OAuth application validation, outage on demo day) | Medium / high | Choose the services early and have the OAuth applications validated from the MVP; tests with simulated responses; **backup video recording** of the demos; a replacement service identified for each OAuth service |
| 4 | **Unfinished feature = 0 points** (quantities counted on the least complete client) | High / high | WIP limit; a feature is "done" only on web **and** mobile; aim for a margin above the minimums (S ≥ 4, A + R ≥ 8, D ≥ 6); run `verif-jalon` before each milestone |
| 5 | **Chezrush sole administrator** of `Chezrush/AREA` (protection of `main`, secrets, environments, mirror SSH key) | Medium / medium | Protect `main` now (PR + 1 approval + green checks); document the necessary secrets (without value); consider a second administrator; know how to resynchronise the Epitech repository by hand if the mirror fails |

## 6. To be validated by the group

- Adoption of the method (section 2) and of the WIP limits;
- day and time of the weekly review;
- communication tool;
- everyone's holiday dates;
- identity of the 4th member and update of `CLAUDE.md` (M = 4);
- protection of `main` by Chezrush.
