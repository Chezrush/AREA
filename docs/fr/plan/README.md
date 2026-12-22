> **Traduction** de [`plan/README.md`](../../en/plan/README.md). En cas d'écart, la version anglaise fait foi.

# Jalon Plan (2026-12-01) : point d'entrée

Chaque livrable exigé par `area-project.pdf` (Milestone 1), avec son emplacement. Les documents
marqués « Proposé » attendent la validation du groupe.

MVP : le [plan mis à jour et l'analyse des changements](mvp-update.md) remplacent les dates ci-dessous.

| Livrable exigé | Document | Preuve reproductible | Statut |
|---|---|---|---|
| Choix technologique back-end | [`../server/choix-techno-serveur.md`](../server/choix-techno-serveur.md) + [`../server/complements-plan.md`](../server/complements-plan.md) | `cd docs/en/server/benchmark && ./run.sh go rust python ts` | Accepté (ADR 0001) |
| Choix technologique persistance | [`../persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md) | `cd docs/en/persistence/spike && ./demo.sh --compare` | Proposé (ADR 0004) |
| Choix technologique front-end (web) | [`../web/choix-techno-web.md`](../web/choix-techno-web.md) | `docs/en/web/spikes/{react,vue,svelte,nextjs}/README.md` | Accepté (ADR 0005, React + Vite) |
| Front-end mobile (Android) | [`../mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md) (produit par le groupe, PR #11) | `docs/en/mobile/benchmark/` | Proposé (ADR 0002, Expo) |
| Sélection des features (apprentissage, responsables) | [`selection-features.md`](selection-features.md), fiches dans [`features/`](features/) | — | **Décidée** (18 pts) |
| Une question d'architecture par membre | [`questions-architecture.md`](questions-architecture.md) | — | À réaligner sur la sélection |
| Découpage en tâches du projet entier | [`taches.md`](taches.md) + [`taches.csv`](../../en/plan/taches.csv) | — | Proposé (lot features à réaligner) |
| Méthode de gestion de projet et outils | [`methode-et-outils.md`](methode-et-outils.md) | — | Proposé |
| ADR (dont le moteur de workflows) | [`../adr/README.md`](../adr/README.md) (0001 à 0006) | — | 2 Acceptés, 4 Proposés |
| Scénarios d'attributs qualité et scénarios de compromis (justification) | [`scenarios-qualite.md`](scenarios-qualite.md) | — | Cibles proposées |

## Participation à l'exploration

Le seul spike antérieur à ce jalon (le benchmark serveur) est de R0GW1N. Le comparatif et les PoC mobiles
sont du groupe (PR #11). Les spikes web, persistance et les fiches de ce jalon ont été produits le 2026-12-01 **avec Claude Code** (charte IA du
README). Chaque membre se les approprie en relançant au moins un spike et en défendant sa
question d'architecture. La participation individuelle effective reste **à démontrer par chacun**.
