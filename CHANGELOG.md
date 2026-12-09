# Journal des modifications

Tous les changements notables du projet sont consignés dans ce fichier.

Le format suit [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/), et le projet respecte le [versionnage sémantique](https://semver.org/lang/fr/).

## [Non publié]

### Ajouté

- **Contrat de code** (`doc/CODE_CONTRACT.md`, traduction `doc/CODE_CONTRACT.fr.md`) : invariants d'architecture (gateway, identity, connector, workflow, engine), organisation du dépôt, outillage, conventions Go, OpenAPI, Protobuf, base de données, TypeScript, web, mobile, tests, CI, secrets, observabilité et procédure d'ajout d'un fournisseur. Points ouverts listés en fin de traduction.
- **Schéma d'architecture finale** (`doc/architecture/architecture-finale.excalidraw`) : Traefik, gateway, services privés gRPC (identity, workflow, engine-api, engine-scheduler, engine-worker, connector), PostgreSQL avec file River, Redis, observabilité, OpenBao.
- **Jalon Plan** (`doc/plan/README.md`, point d'entrée) : sélection des features décidée par le groupe (18 points, D ≥ 8 : SEC-AUTH, SEC-GDPR, ENG-ASYNC, ENG-RETRY, AI-PROMPT, AI-REVIEW, SYS-K8S, SYS-OBS) avec responsables et fiches (`doc/plan/selection-features.md`, `doc/plan/features/`), fournisseurs retenus (Google, Discord, Spotify, GitHub, Twitch, Microsoft), une question d'architecture par membre, 14 scénarios d'attributs qualité et 6 scénarios de compromis, méthode et outils (Kanban), découpage du projet en tâches jusqu'au 17/01/2027 (`doc/plan/taches.md`, `taches.csv`).
- Comparatif du **client web** avec spikes mesurés React, Vue, Svelte et Next.js (`doc/web/`, serveur factice commun `doc/web/spikes/mock-server/`).
- Comparatif de la **persistance** et spike PostgreSQL (déduplication des hooks, jetons chiffrés, contraintes de structure) dans `doc/persistence/`.
- Compléments au comparatif serveur : vérification des chiffres et matrice pondérée (`doc/server/complements-plan.md`).
- ADR 0003 (moteur de workflows et états de run), 0004 (persistance), 0005 (client web) et 0006 (hooks, révision prévue pour la file de travail d'ENG-ASYNC), au statut Proposé.
- Comparatif de la technologie du **client mobile** (Expo, React Native, SwiftUI) : document `doc/mobile/choix-techno-mobile.md`, **PoC du même écran dans les trois stacks** et script de comparaison léger dans `doc/mobile/benchmark/`, et **ADR 0002** proposant **Expo**.
- Comparatif de la technologie **serveur (back-end)** : document `doc/server/choix-techno-serveur.md` et **benchmark reproductible** 4 langages (Go/Rust/Python/TypeScript, TF-IDF + similarité cosinus) dans `doc/server/benchmark/` (Docker + k6).
- Comparatif **sécurité** des quatre candidats serveur (§ 7 du comparatif) et **ADR 0001** actant le choix de **Go** (`doc/adr/`).
- Import de l'historique du dépôt Epitech d'origine (`.gitignore`, PDF du sujet, modèle de pull request) dans `Chezrush/AREA`, devenu le dépôt de travail (#4).
- Outils de travail pour Claude Code : consignes du projet (`CLAUDE.md`), skills `/issue`, `verif-jalon` et `a11y-area`, hook qui bloque les push sur `main` et les push forcés (#1).
- Organisation du suivi : labels `type:*` et `area:*`, milestones `Plan`, `MVP` et `Final Product`, modèles d'issue et de pull request (#2).
- Fichiers de base du dépôt : `README.md`, `HOWTOCONTRIBUTE.md` (squelette), `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `CHANGELOG.md`, `LICENSE` (MIT), `.env.example` (#3).

### Modifié

- `CLAUDE.md` : 4 membres (M = 4) et seuils associés, stack, features retenues, prochain jalon MVP, dossier `doc/`.
- `README.md` : usage de Claude Code au jalon Plan déclaré dans la section IA.

