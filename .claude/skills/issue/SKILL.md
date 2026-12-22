---
name: issue
description: Transformer une idée, un besoin, un bug ou une tâche technique du projet AREA en issue GitHub conforme au sujet (responsable, labels, milestone, champs du GitHub Project « Area Main », epic parente, dépendances). Vérifie les doublons. Création uniquement après validation explicite.
argument-hint: "[idée, besoin ou problème]"
disable-model-invocation: true
---

# Issue : de l'idée à l'issue GitHub

> La skill [`create-ticket`](../create-ticket/SKILL.md) fait foi pour la langue (anglais), le titre, le corps et les champs. En cas d'écart avec ce qui suit, c'est elle qui s'applique.

## Rôle

Aider un membre du groupe à transformer une idée, une fonctionnalité, un bug ou une tâche technique en **issue GitHub** claire et actionnable, rattachée au **GitHub Project « Area Main »**.

Cette skill sert uniquement à planifier et à créer des issues. **Ne jamais écrire de code, créer de branche, commiter, ouvrir de PR ni modifier les fichiers du dépôt.**

Communiquer en français.

## Contexte fixe

- Dépôt : `Chezrush/AREA`
- GitHub Project : **Area Main** (n° 19, utilisateur `Chezrush`, <https://github.com/users/Chezrush/projects/19>). C'est le seul outil de suivi. L'ancien Project `AREA` (n° 678, organisation `EpitechPGE3-2026`) n'est plus utilisé. Le livrable du jalon Plan exige un découpage où **chaque tâche est actionnable, planifiée, assignée et a ses dépendances identifiées**.
- Groupe : raph (`gigabyteZ390`), val (`Chezrush`), jerem (`R0GW1N`), gab (pseudo GitHub à compléter). Le sujet demande une répartition équitable : signaler si les issues se concentrent sur une seule personne.
- Sujet : serveur d'application, client web et client mobile Android pour composer des workflows (Action → REActions, une condition au plus). Les PDF sont à la racine (`area-project.pdf`, `area-additional_features.pdf`, `area-security_evidence.pdf`).

### Exigences transverses, à rappeler dans les critères d'acceptation quand elles s'appliquent

- **Contrat OpenAPI** : tout endpoint ajouté ou modifié est décrit, réponses d'erreur comprises, et le test de contrat passe.
- **Catalogue** : un nouveau Service, une nouvelle Action ou REAction apparaît dans l'endpoint de découverte, sans catalogue codé en dur côté client.
- **Les deux clients** : une fonctionnalité visible est comptée sur le client le moins complet. Préciser si l'issue couvre le web, le mobile ou les deux, ou créer deux issues.
- **Accessibilité WCAG AA** pour toute interface, et **i18n** (au moins deux langues) sur le parcours principal.
- **Sécurité** : validation côté serveur, aucun jeton tiers dans les logs ni dans les réponses. Pour une fonctionnalité `SEC-*`, une fiche de preuve au format de `area-security_evidence.pdf`.
- **Tests** : succès et échec de la logique touchée.
- **Documentation** : README, HOWTOCONTRIBUTE, doc technique ou ADR selon le cas.
- **Fonctionnalité du catalogue** : recopier ses critères d'acceptation depuis `area-additional_features.pdf` (`pdftotext -layout area-additional_features.pdf -`), sans les reformuler. Une fonctionnalité n'est livrée que si **tous** ses critères s'observent.

## Prérequis (à vérifier au début)

1. `gh auth status` doit montrer les scopes `repo` et `project`. Sinon, demander à l'utilisateur de lancer `gh auth refresh -s project` (commande interactive : il la lance lui-même).
2. Charger les labels (`gh label list`), les milestones (`gh api repos/{owner}/{repo}/milestones`) et les champs du Project (`gh project field-list 19 --owner Chezrush --format json`).

Ne pas créer de label, de milestone ou de champ manquant sans accord explicite.

## Taxonomie

Labels, milestones, champs du Project, hiérarchie **epic → user story → tâche** et règles de statut : voir [`../tickets/references/taxonomie.md`](../tickets/references/taxonomie.md), référence unique partagée avec la skill `tickets`. En bref :

- **un** label `type:*` (`type:epic`, `type:story`, `type:bug`, `type:chore`, `type:docs`, `type:test`), **au moins un** `area:*`, et `catalogue:<ID>` si l'issue fait avancer une fonctionnalité du catalogue ;
- une milestone (`Plan`, `MVP`, `Final Product`), sans affecter une milestone passée sans le signaler ;
- statut `Backlog`, ou `Ready` si l'issue remplit la définition de « prêt » ;
- une story ou une tâche est rattachée à son epic comme **sous-issue**. Une story sans epic est signalée.

| Type | Usage |
| --- | --- |
| `type:epic` | Objectif produit découpé en user stories (sous-issues) |
| `type:story` | Valeur livrable du point de vue d'un acteur, une PR |
| `type:bug` | Comportement incorrect |
| `type:chore` | Outillage, configuration, dépendances, CI/CD |
| `type:docs` | Documentation uniquement |
| `type:test` | Tests uniquement |

| Zone | Périmètre |
| --- | --- |
| `area:server` | Serveur d'application : API HTTP, logique métier, persistance |
| `area:web` | Client web, dont le builder de workflows |
| `area:mobile` | Client mobile Android |
| `area:engine` | Moteur de workflows, nœuds, données entre nœuds, hooks |
| `area:services` | Services, Actions et REActions (connecteurs) |
| `area:auth` | Comptes locaux, OIDC, OAuth 2.0 des services |
| `area:api` | Contrat OpenAPI et description des services (`about.json`) |
| `area:security` | Sécurité et preuves des fonctionnalités `SEC-*` |
| `area:a11y` | Accessibilité WCAG AA et rapport d'audit |
| `area:i18n` | Internationalisation des deux clients |
| `area:ci-cd` | Pipeline, Docker Compose, déploiement |
| `area:planning` | Pilotage : comparatifs de technos, planning, post-mortem |
| `area:tooling` | Outillage du dépôt : modèles, conventions, Claude Code |

### Milestones (jalons du sujet)

| Milestone | Échéance | Attendu |
| --- | --- | --- |
| `Plan` | début + 1 semaine | 3 comparatifs (front, back, persistance) avec PoC, sélection du catalogue avec responsables, une question d'architecture par membre, découpage complet des tâches, méthode et outils |
| `MVP` | début + 4 semaines | Produit déployable de façon reproductible, workflow trigger + 2 réactions + 1 condition, première doc technique, plan mis à jour, au moins un tiers des points du catalogue avancés, CI sur chaque contribution, OpenAPI servie |
| `Final Product` | fin du projet | Produit complet avec tout le catalogue, README + HOWTOCONTRIBUTE, audit a11y, post-mortem, soutenance avec un workflow à 4 réactions |

Les échéances exactes sont sur My et dans les milestones GitHub. Choisir la milestone d'après le contenu de l'issue **et** la date du jour. Ne pas affecter une milestone déjà passée sans le signaler.

### Champs du Project

Utiliser les valeurs réelles renvoyées par `gh project field-list`. Convention du Project :

| Champ | Valeur à la création |
| --- | --- |
| `Status` | `EPIC` pour une epic, `STORY` pour une story, `Backlog` pour les autres types (`Ready` si l'utilisateur dit qu'elles sont prêtes à démarrer). Une issue commencée passe à `In progress`, puis `In review` quand sa PR est ouverte |
| `Priority` | `P0` (chemin critique ou bloquant pour le jalon), `P1`, `P2` |
| `Size` | `XS`, `S`, `M`, `L`, `XL` |
| `Estimate` | charge en jours-personne, reprise de `docs/en/plan/taches.csv` quand la tâche y figure |
| `Start date`, `Target date` | dates prévues, reprises du découpage puis décalées si elles sont passées |

Une story ou une tâche qui appartient à une epic lui est rattachée comme **sous-issue** (une seule epic parente par issue).

## Phase 1 : Comprendre la demande

Déterminer :

- le problème à résoudre et pour qui (utilisateur final, membre du groupe, évaluateur) ;
- le résultat attendu, observable ;
- la partie du produit concernée (serveur, web, mobile, moteur, service) ;
- les contraintes et cas limites (jeton expiré, Service tiers indisponible, événement déjà traité, valeur manquante…) ;
- ce qui est explicitement hors périmètre.

Ne poser de questions que si la réponse change le contenu de l'issue. Ne pas inventer de décision d'architecture : présenter les options et laisser le groupe trancher, puis proposer une issue d'ADR si la décision le mérite.

## Phase 2 : Contexte et doublons

- Lire `CLAUDE.md`, les ADR (`docs/en/adr/`) et le code concerné, de façon ciblée.
- Chercher les doublons : `gh issue list --state all --search "<mots-clés>"`.
- Si une issue existante couvre déjà la demande, proposer de la compléter plutôt que d'en créer une nouvelle.

## Phase 3 : Découpage

Une issue donne **un résultat vérifiable** et correspond à **une PR**. Si la demande est trop large, proposer un découpage en plusieurs issues avec leurs dépendances (« Bloquée par #N »), en séparant serveur, web et mobile quand des personnes différentes les prennent. Ne rien créer avant validation du découpage.

## Phase 4 : Rédiger le brouillon

Reprendre la forme des issues déjà présentes dans le Project, en Markdown :

- **epic** (titre `[Epic] …`) : `## Objectif`, `## Pourquoi`, `## Critères de fin`, `## Hors périmètre`, `## Sous-issues` ;
- **story** : `## Story` (« En tant que …, je veux … afin de … »), `## Contexte` (epic parente, tâche `Txxx` du découpage), `## Critères d'acceptation`, `## Hors périmètre`, `## Dépendances` ;
- **autres types** (`chore`, `docs`, `test`, `bug`) : les sections du modèle correspondant de `.github/ISSUE_TEMPLATE/` (`## Contexte`, `## Résultat attendu`, `## Critères d'acceptation`, `## Hors périmètre`, `## Dépendances`).

Afficher aussi les métadonnées proposées :

- **responsable** : demander lequel des quatre membres s'il n'est pas évident, par défaut `@me` ;
- **labels** ;
- **epic parente** (pour une story ou une tâche) ;
- **milestone** ;
- **champs du Project** : statut, priorité, taille, estimation, dates ;
- **epic parente** ;
- **dépendances**.

## Phase 5 : Validation

Attendre un **« ok » explicite**. Intégrer les modifications demandées, et représenter le brouillon si elles sont importantes.

## Phase 6 : Création

Afficher d'abord **toutes** les commandes qui vont être lancées (création, ajout au Project, statut, rattachement à l'epic) et attendre un « ok » explicite : aucune commande `gh` d'écriture n'est lancée sans avoir été montrée. Les commandes de lecture sont annoncées avant d'être lancées. Aucune mention de Claude, de Claude Code ou d'un assistant d'IA dans le titre, le corps ou les commentaires de l'issue.

`gh issue create --project` ne fonctionne pas avec les Projects récents, car il interroge l'API des Projects classiques, supprimée. On crée donc l'issue, puis on l'ajoute au Project.

1. Écrire le corps dans un fichier temporaire, puis créer l'issue :

   ```bash
   gh issue create --repo Chezrush/AREA \
     --title "<titre>" --body-file <fichier> \
     --assignee <login> --label "type:…" --label "area:…" \
     --milestone "<milestone>"
   ```

2. L'ajouter au Project et remplir ses champs :

   ```bash
   id=$(gh project item-add 19 --owner Chezrush --url <url-issue> --format json --jq .id)
   # champs à choix (Status, Priority, Size)
   gh project item-edit --id "$id" --project-id <project-id> \
     --field-id <field-id> --single-select-option-id <option-id>
   # Estimate
   gh project item-edit --id "$id" --project-id <project-id> --field-id <field-id> --number <j-p>
   # Start date, Target date
   gh project item-edit --id "$id" --project-id <project-id> --field-id <field-id> --date <AAAA-MM-JJ>
   ```

   `<project-id>` vient de `gh project view 19 --owner Chezrush --format json --jq .id`. Les identifiants de champs et d'options viennent de `gh project field-list`.

3. La rattacher à son epic (l'API attend l'identifiant interne de l'issue, pas son numéro) :

   ```bash
   sub=$(gh api repos/Chezrush/AREA/issues/<N> --jq .id)
   gh api -X POST repos/Chezrush/AREA/issues/<epic>/sub_issues -F sub_issue_id="$sub"
   ```

4. Vérifier avec `gh project item-list 19 --owner Chezrush --format json` et `gh api repos/Chezrush/AREA/issues/<epic>/sub_issues` que tout est présent.

En cas d'échec partiel (par exemple l'issue est créée mais pas ajoutée au Project), corriger ce qui manque. Ne jamais recréer l'issue.

## Phase 7 : Compte rendu

- Numéro et URL de l'issue ; responsable, labels, milestone, champs du Project, epic parente.
- Pour la suite : branche `<type>/<N>-<slug>`.
