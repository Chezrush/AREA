# Plan milestone (2026-12-01): entry point

Each deliverable required by `area-project.pdf` (Milestone 1), with its location. Documents
marked "Proposed" are waiting for the group's validation.

MVP: the [updated plan and analysis of changes](mvp-update.md) supersede the dates below.

| Required deliverable | Document | Reproducible evidence | Status |
|---|---|---|---|
| Back-end technology choice | [`../server/choix-techno-serveur.md`](../server/choix-techno-serveur.md) + [`../server/complements-plan.md`](../server/complements-plan.md) | `cd docs/en/server/benchmark && ./run.sh go rust python ts` | Accepted (ADR 0001) |
| Persistence technology choice | [`../persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md) | `cd docs/en/persistence/spike && ./demo.sh --compare` | Proposed (ADR 0004) |
| Front-end (web) technology choice | [`../web/choix-techno-web.md`](../web/choix-techno-web.md) | `docs/en/web/spikes/{react,vue,svelte,nextjs}/README.md` | Accepted (ADR 0005, React + Vite) |
| Mobile front-end (Android) | [`../mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md) (produced by the group, PR #11) | `docs/en/mobile/benchmark/` | Proposed (ADR 0002, Expo) |
| Feature selection (learning, owners) | [`selection-features.md`](selection-features.md), sheets in [`features/`](features/) | — | **Decided** (18 pts) |
| One architecture question per member | [`questions-architecture.md`](questions-architecture.md) | — | To be realigned with the selection |
| Breakdown of the whole project into tasks | [`taches.md`](taches.md) + [`taches.csv`](taches.csv) | — | Proposed (features batch to be realigned) |
| Project management method and tools | [`methode-et-outils.md`](methode-et-outils.md) | — | Proposed |
| ADRs (including the workflow engine) | [`../adr/README.md`](../adr/README.md) (0001 to 0006) | — | 2 Accepted, 4 Proposed |
| Quality attribute scenarios and trade-off scenarios (justification) | [`scenarios-qualite.md`](scenarios-qualite.md) | — | Targets proposed |

## Participation in the exploration

The only spike prior to this milestone (the server benchmark) is R0GW1N's. The comparison and the mobile PoCs
are the group's (PR #11). The web and persistence spikes and the sheets of this milestone were produced on 2026-12-01 **with Claude Code** (AI charter in the
README). Each member takes ownership of them by re-running at least one spike and defending their
architecture question. Each member's actual individual participation **remains to be demonstrated by that member**.
