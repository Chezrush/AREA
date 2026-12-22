# Taxonomie des tickets du projet AREA

Référence unique, partagée par les skills `create-ticket`, `tickets` et `/issue`. Toute évolution (nouveau label, nouvelle milestone, nouveau champ) se décide en groupe, puis se reporte ici **et** sur GitHub dans la même PR.

- Dépôt : `Chezrush/AREA` (labels, milestones, issues)
- Project : **AREA**, `https://github.com/users/Chezrush/projects/19` → `gh project … 19 --owner Chezrush`

Les labels et les milestones appartiennent au **dépôt**. Les champs (`Status`, `Priority`…) appartiennent au **Project**.

## 1. Hiérarchie : epic → user story → tâche

| Niveau | Label | Contenu | Taille | Fermée quand |
| --- | --- | --- | --- | --- |
| **Epic** | `type:epic` | Un objectif produit qui a du sens pour l'utilisateur ou l'évaluateur (« Connecter les services tiers en OAuth 2.0 ») | Plusieurs semaines, plusieurs personnes | Toutes ses sous-issues sont fermées et ses critères de fin s'observent |
| **User story** | `type:story` | Une valeur livrable, formulée du point de vue d'un acteur : *En tant que … je veux … afin de …* | 0,5 à 3 j-p, **une PR** | Sa PR est mergée (`Closes #N`) |
| **Tâche technique** | `type:chore`, `type:docs`, `type:test` | Travail nécessaire sans valeur visible directe (CI, ADR, doc, test transverse) | ≤ 2 j-p, une PR | Sa PR est mergée |
| **Bug** | `type:bug` | Comportement incorrect constaté | — | Correctif mergé avec un test de non-régression |

Règles :

- Le lien parent → enfant passe par les **sous-issues GitHub** (pas seulement une liste dans le corps). Le Project affiche alors la progression de l'epic.
- Une story ou une tâche a **au plus un parent**. Une epic n'a pas de parent (pas d'epic d'epic).
- Une story trop grosse pour une PR devient plusieurs stories (par client, par fournisseur…), jamais une story avec des sous-stories.
- Une epic porte la milestone du jalon où elle doit être **terminée**. Ses enfants portent chacun leur propre milestone (une epic Final peut avoir des stories MVP).
- Les dépendances entre enfants s'écrivent « Bloquée par #N » dans le corps, et le label `bloqué` se pose tant que la dépendance est ouverte.

## 2. Labels

`gh label create … --force` crée le label ou met à jour sa couleur et sa description s'il existe déjà : la commande est rejouable sans risque.

### Type (exactement un)

| Label | Couleur | Description |
| --- | --- | --- |
| `type:epic` | `3E1F79` | Objectif produit découpé en user stories |
| `type:story` | `1D76DB` | Valeur livrable du point de vue d'un acteur, une PR |
| `type:bug` | `D73A4A` | Comportement incorrect |
| `type:chore` | `C5DEF5` | Outillage, configuration, dépendances, CI/CD |
| `type:docs` | `0075CA` | Documentation uniquement |
| `type:test` | `BFD4F2` | Tests uniquement |

`type:feature` est remplacé par `type:story` : on **renomme** le label (`gh label edit`), ce qui garde les issues qui le portent. Les labels par défaut de GitHub (`bug`, `enhancement`, `documentation`…) font doublon avec cette taxonomie et ne sont pas utilisés.

### Zone (au moins un)

| Label | Couleur | Périmètre |
| --- | --- | --- |
| `area:server` | `0E8A16` | Serveur d'application : API HTTP, logique métier, persistance |
| `area:web` | `5319E7` | Client web, dont le builder de workflows |
| `area:mobile` | `FBCA04` | Client mobile Android |
| `area:engine` | `B60205` | Moteur de workflows, nœuds, données entre nœuds, hooks |
| `area:services` | `E99695` | Services, Actions et REActions (connecteurs) |
| `area:auth` | `D93F0B` | Comptes locaux, OIDC, OAuth 2.0 des services |
| `area:api` | `006B75` | Contrat OpenAPI et endpoint de découverte (`about.json`) |
| `area:security` | `5D0F0F` | Sécurité et preuves des fonctionnalités `SEC-*` |
| `area:a11y` | `7057FF` | Accessibilité WCAG AA et rapport d'audit |
| `area:i18n` | `C2E0C6` | Internationalisation des deux clients |
| `area:ci-cd` | `3E4B9E` | Pipeline, Docker Compose, déploiement |
| `area:planning` | `F9D0C4` | Pilotage : comparatifs, planning, post-mortem |
| `area:tooling` | `BFDADC` | Outillage du dépôt : modèles, conventions, Claude Code |

### Service du serveur (si l'issue touche un microservice)

| Label | Couleur | Périmètre |
| --- | --- | --- |
| `svc:gateway` | `1F6FEB` | Gateway : API publique, sessions, jeton interne |
| `svc:identity` | `8250DF` | Comptes et sessions |
| `svc:connector` | `BF8700` | Fournisseurs, OAuth, appels aux tiers |
| `svc:workflow` | `1A7F37` | Versions et validation des workflows |
| `svc:engine` | `CF222E` | Moteur : api, scheduler, worker |
| `svc:platform` | `6E7781` | Paquets partagés (`internal/platform`) |

### Fonctionnalité du catalogue (si l'issue fait avancer un point `D`)

Permet de filtrer ce qui fait avancer chaque fonctionnalité retenue (`docs/en/plan/selection-features.md`).

| Label | Couleur | Responsable |
| --- | --- | --- |
| `catalogue:SEC-AUTH` | `FEF2C0` | raph |
| `catalogue:SEC-GDPR` | `FEF2C0` | raph |
| `catalogue:ENG-ASYNC` | `FEF2C0` | gab |
| `catalogue:ENG-RETRY` | `FEF2C0` | gab |
| `catalogue:AI-PROMPT` | `FEF2C0` | jerem |
| `catalogue:AI-REVIEW` | `FEF2C0` | jerem |
| `catalogue:SYS-K8S` | `FEF2C0` | val |
| `catalogue:SYS-OBS` | `FEF2C0` | val |

### État

| Label | Couleur | Usage |
| --- | --- | --- |
| `bloqué` | `B60205` | Une dépendance est ouverte ou une décision manque ; le corps dit laquelle |

## 3. Milestones (jalons du sujet)

| Milestone | Échéance (`due_on`) | Attendu |
| --- | --- | --- |
| `Plan` | 2026-12-01 | Comparatifs avec PoC, sélection du catalogue, questions d'architecture, découpage, méthode. Passée : à fermer une fois ses issues closes |
| `MVP` | 2026-12-14 (commit pris en compte : lundi 14/12 à 23h42 ; défense le 15/12) | Produit déployable avec Docker Compose, workflow trigger + 2 réactions + 1 condition, CI, OpenAPI servie, au moins un tiers des points du catalogue avancés |
| `Final Product` | 2027-01-17 | Produit complet, catalogue livré, README + HOWTOCONTRIBUTE, audit a11y, post-mortem, workflow à 4 réactions |

Ne jamais affecter une milestone déjà passée sans le signaler.

## 4. Champs du Project

Champs réels du Project « Area Main » (n° 19). Les identifiants se lisent avec `gh project field-list 19 --owner Chezrush --format json`.

| Champ | Type | Valeurs | Usage |
| --- | --- | --- | --- |
| `Status` | Sélection | `EPIC`, `STORY`, `Backlog`, `Ready`, `In progress`, `In review`, `Done` | `EPIC` : les epics. `STORY` : les stories pas encore prêtes. Puis le flux Kanban |
| `Priority` | Sélection | `P0`, `P1`, `P2` | P0 = sur le chemin critique du prochain jalon |
| `Size` | Sélection | `XS`, `S`, `M`, `L`, `XL` | Dérivée de l'estimation : XS ≤ 0,25 j-p · S 0,5 · M 1 · L plus de 1 et moins de 3 · XL ≥ 3 (à découper) |
| `Estimate` | Nombre | j-p | Charge restante, en jours-personne |
| `Start date` | Date | — | Début prévu (vue Roadmap) |
| `Target date` | Date | — | Fin prévue (vue Roadmap) |
| `Parent issue`, `Sub-issues progress` | Natifs | — | Lien epic ↔ story, affiché automatiquement |

### Quand changer le `Status`

| Événement constaté | Nouveau statut |
| --- | --- |
| Epic créée | `EPIC` (elle y reste jusqu'à sa fermeture, puis `Done`) |
| Story créée, pas encore prête | `STORY` |
| Tâche ou bug créé, pas encore prêt | `Backlog` |
| Définition de « prêt » remplie (responsable, labels, milestone, critères, dépendances) | `Ready` |
| Branche `<type>/<N>-<slug>` créée ou premier commit dessus | `In progress` |
| PR ouverte avec `Closes #N` | `In review` |
| PR mergée (l'issue se ferme) | `Done` (souvent posé automatiquement par le Project) |
| Retour en arrière (PR fermée sans merge, travail abandonné) | Statut précédent, avec un commentaire qui dit pourquoi |

Une epic reste en `EPIC` : son avancement se lit dans `Sub-issues progress`. Elle passe `Done` à sa fermeture.

Limite de WIP : au plus 2 issues `In progress` par personne. La signaler avant de passer une issue en `In progress`.
