> **Traduction** de [`adr/0001-technologie-serveur.md`](../../en/adr/0001-technologie-serveur.md). En cas d'écart, la version anglaise fait foi.

# ADR 0001 — Technologie du serveur applicatif : Go

- **Statut** : Accepté
- **Date** : 2026-11-30
- **Décideurs** : gigabyteZ390, Chezrush, R0GW1N
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —

## Contexte

AREA a besoin d'un **serveur applicatif** qui porte **toute la logique métier** (comptes,
services OAuth tiers, Actions/REActions, moteur de workflows, hooks, contrat **OpenAPI**). Les
contraintes qui pèsent sur le choix du langage :

- Profil d'exécution **majoritairement I/O-bound** (polling des services externes, webhooks,
  base de données, OAuth), avec des pointes de calcul ponctuelles.
- **Construction reproductible** via Docker Compose, stack **multi-conteneurs** (serveur + base
  + reverse proxy…) tournant sur une machine de dev ou un petit VPS → l'**empreinte mémoire**
  compte.
- Contrat **OpenAPI** partagé avec deux clients développés en parallèle → un **typage** sûr
  limite les divergences.
- **Sécurité** exigée comme critère de sélection par le sujet.
- Équipe de **trois étudiants**, calendrier scolaire contraint → la **courbe d'apprentissage**
  et la **vitesse de développement** sont des coûts réels.
- Pas de **framework full-stack** (frontière clients/serveur nette imposée par le sujet).

## Options considérées

Quatre langages/frameworks sérieux, comparés en détail (critères + **benchmark reproductible** +
**sécurité**) dans [`docs/fr/server/choix-techno-serveur.md`](../server/choix-techno-serveur.md). Résumé :

| Option | Pour | Contre (pour *ce* projet) |
|---|---|---|
| **Go** (Fiber) | Goroutines (concurrence I/O à faible mémoire), **46 MiB**, binaire statique, typage compilé, outillage et sécurité solides, courbe douce | Débit brut CPU moyen, **queue de latence GC**, *data races* non interdites par le compilateur |
| **Rust** (Actix-web) | Le plus rapide **et** le plus léger (15 MiB), sûreté mémoire garantie à la compilation | **Courbe d'apprentissage** trop coûteuse pour le calendrier ; perf brute non nécessaire (I/O-bound) |
| **Python** (FastAPI) | Vélocité de dev maximale, écosystème immense | **GIL** → multi-process (**~513 MiB**), typage dynamique moins sûr pour le contrat d'API |
| **TypeScript** (Hono/Node) | ~2× le débit de Go, typé, **langage partagé avec le front** | **~2,4 Go** de RAM en cluster, plus gros risque chaîne d'appro (npm), brouille la frontière client/serveur |

## Décision

Le serveur applicatif est écrit en **Go** (framework **Fiber** comme point de départ, non figé).

Raisons principales (preuves dans le comparatif et le benchmark) :

1. **Performance suffisante et fiable** : ~22 000 req/s, **0 échec** sur une tâche CPU-intensive,
   bien au-delà des besoins réels d'AREA.
2. **Profil I/O-bound** : les goroutines gèrent des milliers de tâches concurrentes avec un
   modèle simple, sans le coût mémoire du multi-process de Python/Node.
3. **Empreinte mémoire décisive** : **46 MiB** contre 513 (Python) et 2 395 (TypeScript/Node) à
   débit comparable — l'argument le plus concret pour une stack Docker Compose multi-conteneurs.
4. **Typage statique compilé** : fiabilise le contrat **OpenAPI** partagé avec les clients.
5. **Productivité & déploiement** : simplicité proche de Python, **binaire statique unique**
   (`CGO_ENABLED=0`) trivial à conteneuriser, compilation rapide, tooling standard.
6. **Posture de sécurité solide** : faible surface de dépendances (stdlib riche), intégrité
   `go.sum`, scan officiel `govulncheck` + `gosec`, image minimale — voir § 7 du comparatif.

## Conséquences

**Positives**

- Faible empreinte mémoire et déploiement simple (binaire statique → image `scratch`/`distroless`).
- Concurrence native adaptée aux hooks/polling.
- Typage et outillage (`go test`, `go vet`, `gosec`, `govulncheck`) favorables à la CI.

**Négatives / compromis assumés**

- Débit brut et latence de queue en retrait face à Rust (**pauses GC** sous forte charge) —
  non bloquant vu le profil I/O-bound ; optimisable (`sync.Pool`, moins d'allocations) si besoin.
- Go **n'interdit pas les *data races*** à la compilation (contrairement à Rust) → le détecteur
  **`-race`** doit être activé dans la CI.
- L'équipe doit monter en compétence sur Go (courbe néanmoins douce).

**Suivi**

- Cette décision peut être **révisée** si une preuve l'invalide : on écrit alors un nouvel ADR
  qui remplace celui-ci, en documentant la raison et le coût du changement.
- Le framework (Fiber) n'est pas gelé par cet ADR ; un changement de framework Go ne nécessite
  pas un nouvel ADR tant que le langage reste Go.

## Preuves (reproductibles)

- Comparatif complet + sécurité : [`docs/fr/server/choix-techno-serveur.md`](../server/choix-techno-serveur.md)
- Benchmark reproductible 4 langages (Docker + k6) : [`docs/en/server/benchmark/`](../server/benchmark/)
  (`cd docs/en/server/benchmark && ./run.sh`)
