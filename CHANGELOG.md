# Journal des modifications

Tous les changements notables du projet sont consignés dans ce fichier.

Le format suit [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/), et le projet respecte le [versionnage sémantique](https://semver.org/lang/fr/).

## [Non publié]

### Ajouté

- Comparatif de la technologie de **persistance** : document `doc/persistence/choix-techno-persistance.md` (**PostgreSQL vs MongoDB**, synthèse mono-source d'après l'article ByteBase, sécurité comprise).
- **ADR 0002** actant le choix de **PostgreSQL** pour la persistance (`doc/adr/`).
- Comparatif de la technologie **serveur (back-end)** : document `doc/server/choix-techno-serveur.md` et **benchmark reproductible** 4 langages (Go/Rust/Python/TypeScript, TF-IDF + similarité cosinus) dans `doc/server/benchmark/` (Docker + k6).
- Comparatif **sécurité** des quatre candidats serveur (§ 7 du comparatif) et **ADR 0001** actant le choix de **Go** (`doc/adr/`).
- Import de l'historique du dépôt Epitech d'origine (`.gitignore`, PDF du sujet, modèle de pull request) dans `Chezrush/AREA`, devenu le dépôt de travail (#4).
- Outils de travail pour Claude Code : consignes du projet (`CLAUDE.md`), skills `/issue`, `verif-jalon` et `a11y-area`, hook qui bloque les push sur `main` et les push forcés (#1).
- Organisation du suivi : labels `type:*` et `area:*`, milestones `Plan`, `MVP` et `Final Product`, modèles d'issue et de pull request (#2).
- Fichiers de base du dépôt : `README.md`, `HOWTOCONTRIBUTE.md` (squelette), `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `CHANGELOG.md`, `LICENSE` (MIT), `.env.example` (#3).
