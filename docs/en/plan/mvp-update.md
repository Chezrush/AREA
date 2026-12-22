# MVP: updated plan and analysis of changes

- **Status**: Proposed, to be validated by the group in review
- **Date**: 2026-12-11, three days before the MVP commit (Monday 14 December, 23:42); section 8 added on
  14 December
- **Compares with**: the plan presented on 1 December ([`taches.md`](taches.md))

## 1. Summary

- The plan of 1 December was not followed. Between 2 and 9 December, the only change merged into
  `main` was the acceptance of ADR 0005.
- On 8 December the group decided to start the code again from scratch; work resumed on 10 December.
- The architecture changed: one server became a gateway and several gRPC services, and the work queue
  is River.
- **The MVP, as ticketed today, does not fit before 14 December.** The tickets of the MVP milestone
  still hold about 54 person-days; four members have at most 16 between 11 and 14 December.
- The end-to-end workflow cannot be reached on the planned path: its longest chain of dependent
  tickets is 9 person-days.
- **Decision of 11 December**: the plan and the scope do not change; every MVP ticket is still to be
  done (section 5).
- **14 December**: the end-to-end workflow runs on `main`; the state at the MVP commit is in section 8.

## 2. The restart

**Decision (8 December)**: start the code again from scratch, and keep the documents as the base.

**Why**: the first tests and decisions had been made in a hurry, without enough thought. Starting again
properly was judged better than building on them. The plan was also late: it had the server skeleton for
2 and 3 December and the workflow model for 7 and 8 December, and neither was on `main`.

| | Before | From 10 December |
|---|---|---|
| Code on `main` | comparisons and spikes, no product code | `gateway` and `identity` skeleton, Compose stack, server CI |
| Task list | 109 tasks in `taches.csv`, 43 for the MVP | GitHub Project with epics, stories and tasks |
| Rules | in `CLAUDE.md` and `CONTRIBUTING.md` | code contract, code owners, one-line commits, squash and merge |
| Language of new content | French | English |

Evidence: `git log main`, dates of 1 to 11 December.

Cost: little code was at stake, only a small skeleton (service start-up and the Scalar API reference).
The dates of the plan of 1 December are void, and the 60 tasks it had for the final product are
only partly recreated on the board (the Final Product milestone holds ten tickets, two of them epics).

## 3. What changed, why, and what it costs

| Change | Plan of 1 December | Now | Evidence for the change | Cost |
|---|---|---|---|---|
| Shape of the server | One Go server | Gateway and gRPC services ([ADR 0011](../adr/0011-architecture-microservices-grpc.md), proposed) | Comparison of four options: failures stay isolated, the worker scales alone, each member owns a service. Verified: stopping `identity` makes `/health` answer 503 | Protocol files and their tooling: five tickets, 2.25 person-days a monolith would not need. More containers, and every internal call can fail |
| Work queue | To be chosen by a spike; ADR 0011 then picked Asynq on Redis | River on PostgreSQL ([ADR 0010](../adr/0010-work-queue-river.md), accepted) | The event, the run and its first job are written in one transaction. **Reasoned, not measured**: the spike was not run | River is still `0.x`; more load on PostgreSQL. No code lost: no queue had been written |
| Providers for the MVP | Two services among six | GitHub, Discord, Google and Spotify | Decision of 10 December: a provider is a declaration and a fake server. **Not measured** | Two more providers to write and test, on an OAuth flow that does not exist yet |
| Web client | ADR to accept on 2 December | Accepted on 8 December ([ADR 0005](../adr/0005-client-web.md)) | Four spikes in `docs/en/web/` | Client started late; in a pull request, not merged |
| Mobile client | ADR 0002 proposed | Accepted ([ADR 0002](../adr/0002-technologie-client-mobile.md)) | Comparison in `docs/en/mobile/` | No application yet |

## 4. State on 11 December against the MVP requirements

| Requirement of the milestone | State | What can be shown |
|---|---|---|
| Reproducible deployment | Partial | `docker compose up --build` starts Traefik, `gateway`, `identity`, PostgreSQL and Redis. No web client, no deployment to a server |
| End-to-end workflow: one trigger, two reactions, one condition | **Not started** | No `workflow`, `engine` or `connector` service |
| First architecture documentation | Written | [`../architecture/`](../architecture/README.md) |
| Updated plan and analysis of changes | This document | |
| Progress on a third of the catalogue points (6 of 18) | **Nothing to show** | No criterion of a selected feature is observable |
| Tests and CI on each contribution | Partial | Server tests and CI; the workflow only runs when server files change |
| Served OpenAPI description | Partial | Served and tested; it only describes `/health` |

## 5. Decision: the plan stays

Decided on 11 December: the scope and the tickets of the MVP stay as they are, and all of them are to be
done.

**Accepted risk**: with the figures of section 1, part of the MVP may not be on `main` at the MVP
commit, and the end-to-end workflow is the first thing at risk.

**Order of work that limits this risk**, without changing any ticket: the tickets of the chain that
leads to the end-to-end workflow come first, then the criteria of SYS-OBS and ENG-ASYNC, which give the
6 catalogue points required.

## 6. After the MVP

- Complete the tickets of the final product from `taches.md`, with the new architecture.
- Re-date the open tickets from what exists on 15 December, with a review of the workload per member.
- Decide the open points of the [architecture overview](../architecture/README.md).
- As soon as there is time, revisit the ADRs with new spikes on the new architecture, measured as
  Milestone 1 asks; a new ADR supersedes the old one, which stays in the repository.

## 7. How the figures were obtained

- Tickets: GitHub Project of the repository, milestone `MVP`, read on 11 December. The sum takes the
  `Estimate` field of the open tasks and stories, without epics and without the three stories that are
  split into sub-tickets.
- Longest chain: the "Blocked by" lines of the tickets, followed back from the end-to-end test.
- Capacity: four members, four calendar days, one person-day each. It is an upper bound.

## 8. State on 14 December

| Requirement of the milestone | State | What can be shown |
|---|---|---|
| Reproducible deployment | Done locally | `docker compose up --build` starts Traefik, the web client, `gateway`, `identity`, `connector`, `workflow`, the three `engine` processes, PostgreSQL, Redis and Mailpit; `make apk` builds the Android APK. The images of `main` are published, and a script deploys them over SSH ([deployment](../deployment.md)); it is run by hand |
| End-to-end workflow: one trigger, two reactions, one condition | Done | [MVP demo](../demo/mvp-demo.md): a GitHub issue, a condition, a Discord message and an issue comment, built in the web builder. The branch where the condition holds was observed with the real providers on 14 December, with a workflow created through the API. `server/internal/e2e` runs both branches in CI against fake providers |
| First architecture documentation | Written | [`../architecture/`](../architecture/README.md) |
| Updated plan and analysis of changes | This document | |
| Progress on a third of the catalogue points (6 of 18) | Partial progress, **no feature complete** | SEC-AUTH: registration with email confirmation, login, logout, and a limit on registration and login attempts. ENG-ASYNC: runs executed by a separate worker from a PostgreSQL queue; a test stops the worker, queues work and restarts it without losing any. ENG-RETRY: a failed step is retried with growing, configurable delays, and a reaction runs once per idempotency key; no dead letter store, so nothing can be replayed. Nothing yet for the five others |
| Tests and CI on each contribution | Done | Lint, tests and build on every pull request ([`../ci.md`](../ci.md)) |
| Served OpenAPI description | Partial | Served at `/api/openapi.yaml` with the MVP routes; deleting a connection answers `501` |

What changed since 11 December, and what it costs:

| Planned | On `main` | Cost |
|---|---|---|
| Four providers: GitHub, Discord, Google, Spotify | Four; Google is tested against a fake server only, not with real credentials | No login through an external identity provider (OIDC), which the common base requires |
| Web: disconnect a service | Connecting only: the server answers `501` to a disconnection | A user cannot withdraw the access of a service from the product |
| Web: edit and delete a workflow | Create, enable, disable and run history | A mistake in a workflow means disabling it and creating another one |
| Accessibility of the web client | Component tests and contrasts of the design tokens; automated checks of the main pages come with #83, the full audit (#38) with the final product | Not tested with a screen reader |
| Deployment from GitHub Actions to a server | Images published, deployment script run by hand | No automatic staging or production |

As section 5 accepted, part of the MVP is not on `main`; the chain of the end-to-end workflow, taken
first, is.

