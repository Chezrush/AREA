> **Traduction** de [`plan/methode-et-outils.md`](../../en/plan/methode-et-outils.md). En cas d'écart, la version anglaise fait foi.

# Méthode de gestion de projet et outils

> **Statut : Proposé, à valider par le groupe** (jalon Plan, 2026-12-01).
> Ce qui est marqué « en place » se vérifie dans le dépôt ; ce qui est marqué « proposé » ou « à préciser » n'est pas encore adopté.

## 1. Contexte qui contraint le choix

| Contrainte | Valeur |
| --- | --- |
| Équipe | 4 membres : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush, seul administrateur du dépôt) |
| Durée | ~8 semaines : démarrage ~2026-11-23, rendu final 2027-01-17 |
| Jalons fixes | Plan 2026-12-01 · MVP semaine du 2026-12-14 · Final Product 2027-01-17 · soutenance 18–20/01/2027 |
| Coupure | Vacances de Noël, dates **à confirmer** (hypothèse ~19/12–04/01) : disponibilité réduite et irrégulière |
| Disponibilité | Temps partiel (autres projets et cours en parallèle) |
| Organisation technique | Travail en parallèle serveur / web / mobile, découplé par le contrat OpenAPI et l'endpoint de découverte (`about.json`) |

Le calendrier est donc dicté par trois dates externes, pas par une cadence interne. La méthode doit surtout rendre visible l'avancement vers chaque jalon et absorber une coupure de deux semaines.

## 2. Méthodes comparées

### Options

- **Scrum allégé** : sprints d'une semaine, planification, revue et rétrospective à chaque sprint, backlog priorisé par un Product Owner tournant.
- **Kanban avec limites de WIP** : flux continu sur un board, nombre de tâches en cours plafonné par personne, priorisation au fil de l'eau, une revue périodique.
- **Shape Up (adapté)** : cycles longs (ici, un cycle par jalon) avec une phase de cadrage (« shaping ») et un budget fixe (« appetite ») ; le périmètre s'ajuste, pas la date.

### Critères pour notre contexte

| Critère | Scrum allégé (sprints 1 sem.) | Kanban + WIP | Shape Up adapté |
| --- | --- | --- | --- |
| Alignement sur 3 jalons fixes | Moyen : les sprints ne tombent pas pile sur les jalons | Bon : on coupe le board par milestone | Bon : un cycle = un jalon |
| Surcoût des cérémonies | Élevé pour 4 personnes à temps partiel (≈ 3 réunions / semaine) | Faible (une revue hebdo) | Moyen (shaping en début de cycle) |
| Gestion des vacances | Mauvaise : sprints vides ou à rallonge, vélocité faussée | Bonne : le flux ralentit sans casser la méthode | Moyenne : le cycle MVP → Final est long et flou |
| Visibilité de l'avancement | Bonne (burndown) mais coûteuse à tenir | Bonne : board + colonnes + milestones GitHub | Faible au quotidien |
| Travail parallèle client / serveur | Neutre | Bon : chacun tire sa colonne, le contrat OpenAPI découple | Neutre |
| Adapté à 4 personnes à temps partiel | Moyen | Bon | Moyen (pensé pour des équipes à plein temps) |
| Risque principal | Rituels abandonnés au bout de 2 semaines | Dérive sans échéance si personne ne priorise | Découverte tardive d'un périmètre trop large |

Une option n'est pas écartée parce qu'elle serait mauvaise en général : Scrum suppose une disponibilité régulière que nous n'avons pas pendant les vacances, et Shape Up suppose des cycles à plein temps.

### Conclusion proposée

**Kanban avec limites de WIP, rythmé par une revue hebdomadaire et calé sur les trois milestones**, avec un emprunt à Shape Up : au début de chaque jalon, on fixe le périmètre (le « appetite ») et on coupe du périmètre plutôt que de décaler la date. Raison principale : une fonctionnalité inachevée vaut 0 point (`CLAUDE.md`, section Quantités), donc il vaut mieux finir peu que commencer beaucoup, ce que la limite de WIP impose.

## 3. Fonctionnement concret (proposé)

### Board (GitHub Project « Area Main » n° 19)

| Colonne | Entrée | Sortie |
| --- | --- | --- |
| Backlog | Issue créée depuis un modèle | Respecte la définition de « prêt » |
| Ready | Prêt, priorisé, milestone posée | Un membre se l'assigne et crée sa branche |
| In progress | Branche `<type>/<N>-<description>` créée | PR ouverte avec `Closes #N` |
| In review | PR ouverte, relecteur assigné | PR approuvée par un autre membre, checks verts |
| Done | PR mergée, issue fermée automatiquement | — |

Les statuts `In progress` et `In review` sont déjà ceux de `CONTRIBUTING.md`. La présence exacte des autres colonnes sur le Project est **à vérifier**.

**Limites de WIP** : au plus **2 issues `In progress` par personne** ; au plus **4 PR `In review`** pour toute l'équipe (au-delà, on relit avant de commencer autre chose).

### Rituels

| Rituel | Quand | Durée | Contenu |
| --- | --- | --- | --- |
| Point asynchrone | Chaque jour ouvré, par écrit | 2 min | Fait / en cours / bloqué, sur le canal d'équipe (outil à préciser) |
| Revue hebdomadaire | Lundi (jour à confirmer) | 30 min | Parcours du board de droite à gauche, avancement vers la milestone, re-priorisation, attribution |
| Cadrage de jalon | Au lendemain de chaque jalon | 45 min | Périmètre du jalon suivant, issues créées, ce qu'on coupe si besoin |
| Rétrospective | Après chaque jalon (Plan, MVP, Final) | 20 min | Ce qui a marché, ce qu'on change ; décisions notées |
| Relecture de PR | En continu, sous 24 h ouvrées | — | Un autre membre que l'auteur |

### Définition de « prêt » (Ready)

- Issue créée depuis un modèle de `.github/ISSUE_TEMPLATE/` ;
- un responsable, au moins un label `type:*` et un label `area:*`, une milestone ;
- critère d'acceptation vérifiable, dépendances indiquées ;
- si l'issue touche l'API : endpoint et réponses (erreurs comprises) décrits ou à décrire dans l'OpenAPI.

### Définition de « fini » (Done)

Reprend la checklist de `.github/pull_request_template.md` :

- lint, tests et build verts ; tests ajoutés pour les chemins de succès **et** d'échec ;
- entrées validées côté serveur ;
- description OpenAPI à jour (erreurs comprises) et test de contrat vert ;
- aucun catalogue codé en dur dans un client ;
- fonctionnalité visible disponible sur web **et** mobile, ou issue ouverte pour l'autre client ;
- WCAG AA et textes traduits dans toutes les langues sur les écrans touchés ;
- documentation à jour (README, HOWTOCONTRIBUTE, `doc/`, ADR, fiche `SEC-*` le cas échéant), entrée `CHANGELOG.md` ;
- aucun secret, variables documentées dans `.env.example` ;
- PR relue et approuvée par un autre membre, puis mergée.

Tant que la CI lint/test/build n'existe pas, la première ligne se vérifie à la main par l'auteur et le relecteur.

## 4. Outils

| Outil | Usage | Justification | Alternative écartée pour ce projet | État |
| --- | --- | --- | --- | --- |
| GitHub Project « Area Main » n° 19 (utilisateur `Chezrush`) | Board Kanban, statuts, milestones | Relié nativement aux issues et PR : le statut suit la PR sans double saisie | Trello, Jira : outil séparé du code, double saisie | En place |
| GitHub Issues + formulaires | Une tâche = une issue ; modèles `fonctionnalite.yml`, `bug.yml`, `tache.yml` (labels `type:feature`, `type:bug`, `type:chore` posés automatiquement) | Champs obligatoires homogènes, traçabilité issue → PR | Liste de tâches dans un document partagé : pas de lien avec le code | En place (`.github/ISSUE_TEMPLATE/`) |
| Branches courtes + PR + Conventional Commits | Trunk-based : `main` seule branche durable, branche `<type>/<N>-<description>`, PR `Closes #N` relue | Historique lisible pour la défense individuelle, base pour le CHANGELOG et le semver | Git Flow (`develop`, `release/*`) : trop lourd pour 4 personnes et 8 semaines | En place (`CONTRIBUTING.md`, `.github/pull_request_template.md`) |
| `CHANGELOG.md` + tags semver | Une version taguée par jalon | Exigé par le sujet ; rend chaque jalon reproductible | — | Fichier en place, tags **à faire** |
| GitHub Actions | Miroir de `main` vers le dépôt Epitech à chaque push | Le dépôt de travail `Chezrush/AREA` est public, Actions y est disponible | Miroir manuel : oubli probable au moment du rendu | En place (`.github/workflows/mirror.yml`) |
| GitHub Actions (CI) | Lint, tests, build et test de contrat OpenAPI sur chaque PR ; déploiement automatique au Final Product | Bloque le merge si un check échoue | CI externe (GitLab CI, CircleCI) : un outil et des secrets de plus | Serveur en place (`.github/workflows/ci.yml`) ; web, mobile et ADR 0008 **à faire** |
| Docker Compose | Construire et lancer serveur, web et build de l'APK | Exigence du socle : construction reproductible | Installation manuelle documentée : non reproductible | Serveur en place (`compose.yaml`, ADR 0011) ; web et APK **à créer** |
| OpenAPI + interface Scalar servie par le serveur | Contrat client ↔ serveur, découplage du travail parallèle | Le contrat fait foi : code généré par oapi-codegen, et un test échoue s'il diverge | Documentation d'API écrite à la main : diverge du code ; Swagger UI : remplacée par Scalar (ADR 0012) | En place (`server/api/openapi.yaml`, `/api/docs`) |
| Markdown dans `doc/` (+ ADR dans `docs/fr/adr/`) | Documentation versionnée avec le code, revue en PR | La doc fait partie du livrable et s'écrit dans la même PR | Wiki GitHub, Notion : hors revue de PR, hors historique | En place (`docs/fr/adr/0001-technologie-serveur.md`, `docs/en/server/`) |
| Claude Code | Rédaction de documentation et de modèles, outillage, issues ; skills `/issue`, `verif-jalon`, `a11y-area` ; hook `garde-git.sh` qui bloque push forcé et push sur `main`, règles `deny` sur `git commit` / `git push` | Accélère la rédaction sans retirer la responsabilité : les membres commitent, relisent et défendent | — | En place (`.claude/`), déclaré dans la section « Usage de l'IA » du `README.md` |
| Communication d'équipe | Point asynchrone quotidien, questions rapides | — | — | **À préciser par le groupe** (outil non documenté dans le dépôt) |

### Traces observables (au 2026-12-01)

- Historique (`git log --format='%an %ad %s' --date=short`) : 26 commits du 2026-11-23 au 2026-12-01, au format Conventional Commits, merges via PR #5 à #10 (ex. `Merge pull request #10 from Chezrush/feat/benchmark-server`).
- Issues #1 à #4 et branches nommées d'après elles (`chore/1-claude-code`, `chore/2-organisation-github`, `docs/3-fichiers-depot`, `chore/4-import-historique`).
- Écarts déjà visibles, à corriger : quelques commits portent un type inexact (`fix: change arborecence for doc` relève de `docs:` ou `refactor:`) ; deux commits de CI sont arrivés directement sur `main` (`chore(ci): add mirroring…`, `chore(ci): fix mirroring…`) alors que la règle impose une PR ; `CLAUDE.md` parle de `/docs`, le dépôt utilise `doc/`.

## 5. Risques principaux

| # | Risque | Probabilité / impact | Mitigation |
| --- | --- | --- | --- |
| 1 | **Vacances de Noël** : deux semaines à faible capacité entre MVP et Final | Forte / fort | MVP réellement fonctionnel avant le départ ; chacun annonce ses disponibilités en revue ; issues de la période petites et indépendantes ; pas de chantier structurant (changement de stack, refonte du moteur) commencé juste avant |
| 2 | **Bus factor** : une brique connue d'une seule personne (moteur, OAuth, mobile) | Moyenne / fort | Relecture obligatoire par un autre membre ; ADR et doc dans la même PR ; rotation des relecteurs sur les zones critiques ; chacun doit pouvoir démontrer une brique qui n'est pas la sienne |
| 3 | **Dépendance aux API tierces** (quotas, validation d'application OAuth, panne le jour de la démo) | Moyenne / fort | Choisir tôt les services et faire valider les applications OAuth dès le MVP ; tests avec réponses simulées ; **enregistrement vidéo de secours** des démos ; un service de remplacement identifié pour chaque service OAuth |
| 4 | **Fonctionnalité inachevée = 0 point** (quantités comptées sur le client le moins complet) | Forte / fort | Limite de WIP ; une fonctionnalité n'est « finie » que sur web **et** mobile ; viser une marge au-dessus des minimums (S ≥ 4, A + R ≥ 8, D ≥ 6) ; passage de `verif-jalon` avant chaque jalon |
| 5 | **Chezrush seul administrateur** de `Chezrush/AREA` (protection de `main`, secrets, environnements, clé SSH du miroir) | Moyenne / moyen | Protéger `main` dès maintenant (PR + 1 approbation + checks verts) ; documenter les secrets nécessaires (sans valeur) ; envisager un second administrateur ; savoir resynchroniser le dépôt Epitech à la main si le miroir échoue |

## 6. À valider par le groupe

- Adoption de la méthode (section 2) et des limites de WIP ;
- jour et heure de la revue hebdomadaire ;
- outil de communication ;
- dates de vacances de chacun ;
- identité du 4e membre et mise à jour de `CLAUDE.md` (M = 4) ;
- protection de `main` par Chezrush.
