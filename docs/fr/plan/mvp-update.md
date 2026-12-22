> **Traduction** de [`plan/mvp-update.md`](../../en/plan/mvp-update.md). En cas d'écart, la version anglaise fait foi.

# MVP : plan mis à jour et analyse des changements

- **Statut** : Proposé, à valider par le groupe en revue
- **Date** : 2026-12-11, trois jours avant le commit du MVP (lundi 14 décembre, 23h42) ; section 8 ajoutée
  le 14 décembre
- **Compare avec** : le plan présenté le 1er décembre ([`taches.md`](taches.md))

## 1. Résumé

- Le plan du 1er décembre n'a pas été suivi. Entre le 2 et le 9 décembre, le seul changement fusionné dans
  `main` a été l'acceptation de l'ADR 0005.
- Le 8 décembre, le groupe a décidé de repartir du code de zéro ; le travail a repris le 10 décembre.
- L'architecture a changé : un serveur est devenu une gateway et plusieurs services gRPC, et la file de
  travail est River.
- **Le MVP, tel qu'il est ticketé aujourd'hui, ne tient pas avant le 14 décembre.** Les tickets du jalon
  MVP représentent encore environ 54 personnes-jours ; quatre membres en ont au plus 16 entre le 11 et le
  14 décembre.
- Le workflow de bout en bout ne peut pas être atteint par le chemin prévu : sa plus longue chaîne de
  tickets dépendants fait 9 personnes-jours.
- **Décision du 11 décembre** : le plan et le périmètre ne changent pas ; chaque ticket du MVP reste à
  faire (section 5).
- **14 décembre** : le workflow de bout en bout tourne sur `main` ; l'état au commit du MVP est en
  section 8.

## 2. Le redémarrage

**Décision (8 décembre)** : repartir du code de zéro, et garder les documents comme base.

**Pourquoi** : les premiers tests et décisions avaient été faits dans la hâte, sans assez de réflexion.
Repartir proprement a été jugé préférable à construire dessus. Le plan était aussi en retard : il prévoyait
le squelette du serveur pour les 2 et 3 décembre et le modèle de workflow pour les 7 et 8 décembre, et
aucun n'était sur `main`.

| | Avant | À partir du 10 décembre |
|---|---|---|
| Code sur `main` | comparatifs et spikes, aucun code produit | squelette `gateway` et `identity`, pile Compose, CI du serveur |
| Liste des tâches | 109 tâches dans `taches.csv`, 43 pour le MVP | GitHub Project avec epics, stories et tâches |
| Règles | dans `CLAUDE.md` et `CONTRIBUTING.md` | contrat de code, propriétaires de code, commits sur une ligne, squash and merge |
| Langue du nouveau contenu | français | anglais |

Preuve : `git log main`, dates du 1er au 11 décembre.

Coût : peu de code était en jeu, seulement un petit squelette (démarrage des services et la référence
d'API Scalar). Les dates du plan du 1er décembre sont caduques, et les 60 tâches qu'il prévoyait pour le
produit final ne sont que partiellement recréées sur le board (le jalon Final Product contient dix
tickets, dont deux epics).

## 3. Ce qui a changé, pourquoi, et ce que ça coûte

| Changement | Plan du 1er décembre | Maintenant | Preuve du changement | Coût |
|---|---|---|---|---|
| Forme du serveur | Un serveur Go | Gateway et services gRPC ([ADR 0011](../adr/0011-architecture-microservices-grpc.md), proposé) | Comparaison de quatre options : les pannes restent isolées, le worker passe à l'échelle seul, chaque membre possède un service. Vérifié : arrêter `identity` fait répondre 503 à `/health` | Fichiers de protocole et leur outillage : cinq tickets, 2,25 personnes-jours qu'un monolithe n'aurait pas demandés. Plus de conteneurs, et chaque appel interne peut échouer |
| File de travail | À choisir par un spike ; l'ADR 0011 a ensuite retenu Asynq sur Redis | River sur PostgreSQL ([ADR 0010](../adr/0010-work-queue-river.md), accepté) | L'événement, le run et son premier job sont écrits dans une seule transaction. **Raisonné, non mesuré** : le spike n'a pas été exécuté | River est encore en `0.x` ; plus de charge sur PostgreSQL. Aucun code perdu : aucune file n'avait été écrite |
| Fournisseurs pour le MVP | Deux services parmi six | GitHub, Discord, Google et Spotify | Décision du 10 décembre : un fournisseur est une déclaration et un faux serveur. **Non mesuré** | Deux fournisseurs de plus à écrire et à tester, sur un flux OAuth qui n'existe pas encore |
| Client web | ADR à accepter le 2 décembre | Accepté le 8 décembre ([ADR 0005](../adr/0005-client-web.md)) | Quatre spikes dans `docs/en/web/` | Client démarré tard ; dans une pull request, non fusionné |
| Client mobile | ADR 0002 proposé | Accepté ([ADR 0002](../adr/0002-technologie-client-mobile.md)) | Comparatif dans `docs/en/mobile/` | Aucune application pour l'instant |

## 4. État au 11 décembre par rapport aux exigences du MVP

| Exigence du jalon | État | Ce qui peut être montré |
|---|---|---|
| Déploiement reproductible | Partiel | `docker compose up --build` démarre Traefik, `gateway`, `identity`, PostgreSQL et Redis. Pas de client web, pas de déploiement sur un serveur |
| Workflow de bout en bout : un déclencheur, deux réactions, une condition | **Non commencé** | Aucun service `workflow`, `engine` ou `connector` |
| Première documentation d'architecture | Écrite | [`../architecture/`](../architecture/README.md) |
| Plan mis à jour et analyse des changements | Ce document | |
| Avancement sur un tiers des points du catalogue (6 sur 18) | **Rien à montrer** | Aucun critère d'une fonctionnalité retenue n'est observable |
| Tests et CI à chaque contribution | Partiel | Tests du serveur et CI ; le workflow ne s'exécute que lorsque des fichiers du serveur changent |
| Description OpenAPI servie | Partiel | Servie et testée ; elle ne décrit que `/health` |

## 5. Décision : le plan reste

Décidé le 11 décembre : le périmètre et les tickets du MVP restent tels quels, et tous sont à faire.

**Risque accepté** : avec les chiffres de la section 1, une partie du MVP peut ne pas être sur `main` au
commit du MVP, et le workflow de bout en bout est le premier élément menacé.

**Ordre de travail qui limite ce risque**, sans changer aucun ticket : les tickets de la chaîne qui mène au
workflow de bout en bout passent en premier, puis les critères de SYS-OBS et d'ENG-ASYNC, qui donnent les 6
points de catalogue requis.

## 6. Après le MVP

- Terminer les tickets du produit final issus de `taches.md`, avec la nouvelle architecture.
- Redater les tickets ouverts à partir de ce qui existe le 15 décembre, avec une revue de la charge par
  membre.
- Trancher les points ouverts de la [vue d'ensemble de l'architecture](../architecture/README.md).
- Dès qu'il y a du temps, réexaminer les ADR avec de nouveaux spikes sur la nouvelle architecture, mesurés
  comme le demande le Jalon 1 ; un nouvel ADR remplace l'ancien, qui reste dans le dépôt.

## 7. Comment les chiffres ont été obtenus

- Tickets : GitHub Project du dépôt, jalon `MVP`, lu le 11 décembre. La somme prend le champ `Estimate` des
  tâches et stories ouvertes, sans les epics et sans les trois stories découpées en sous-tickets.
- Plus longue chaîne : les lignes « Blocked by » des tickets, remontées depuis le test de bout en bout.
- Capacité : quatre membres, quatre jours calendaires, une personne-jour chacun. C'est une borne haute.

## 8. État au 14 décembre

| Exigence du jalon | État | Ce qui peut être montré |
|---|---|---|
| Déploiement reproductible | Fait en local | `docker compose up --build` démarre Traefik, le client web, `gateway`, `identity`, `connector`, `workflow`, les trois processus `engine`, PostgreSQL, Redis et Mailpit ; `make apk` construit l'APK Android. Les images de `main` sont publiées, et un script les déploie via SSH ([déploiement](../deployment.md)) ; il est lancé à la main |
| Workflow de bout en bout : un déclencheur, deux réactions, une condition | Fait | [Démo du MVP](../demo/mvp-demo.md) : une issue GitHub, une condition, un message Discord et un commentaire d'issue, construits dans le builder web. La branche où la condition est vraie a été observée avec les vrais fournisseurs le 14 décembre, avec un workflow créé par l'API. `server/internal/e2e` exécute les deux branches en CI contre de faux fournisseurs |
| Première documentation d'architecture | Écrite | [`../architecture/`](../architecture/README.md) |
| Plan mis à jour et analyse des changements | Ce document | |
| Avancement sur un tiers des points du catalogue (6 sur 18) | Avancement partiel, **aucune fonctionnalité complète** | SEC-AUTH : inscription avec confirmation par e-mail, connexion, déconnexion, et une limite sur les tentatives d'inscription et de connexion. ENG-ASYNC : runs exécutés par un worker séparé à partir d'une file PostgreSQL ; un test arrête le worker, met du travail en file et le redémarre sans rien perdre. ENG-RETRY : une étape en échec est reprise avec des délais croissants et configurables, et une réaction s'exécute une fois par clé d'idempotence ; pas de magasin de lettres mortes, donc rien ne peut être rejoué. Rien encore pour les cinq autres |
| Tests et CI à chaque contribution | Fait | Lint, tests et build à chaque pull request ([`../ci.md`](../ci.md)) |
| Description OpenAPI servie | Partiel | Servie sur `/api/openapi.yaml` avec les routes du MVP ; supprimer une connexion répond `501` |

Ce qui a changé depuis le 11 décembre, et ce que ça coûte :

| Prévu | Sur `main` | Coût |
|---|---|---|
| Quatre fournisseurs : GitHub, Discord, Google, Spotify | Quatre ; Google n'est testé que contre un faux serveur, pas avec de vrais identifiants | Pas de connexion par un fournisseur d'identité externe (OIDC), que le socle commun exige |
| Web : déconnecter un service | Connexion seulement : le serveur répond `501` à une déconnexion | Un utilisateur ne peut pas retirer au produit l'accès d'un service |
| Web : modifier et supprimer un workflow | Créer, activer, désactiver et historique des runs | Une erreur dans un workflow oblige à le désactiver et à en créer un autre |
| Accessibilité du client web | Tests de composants et contrastes des design tokens ; les contrôles automatisés des pages principales viennent avec #83, l'audit complet (#38) avec le produit final | Non testé avec un lecteur d'écran |
| Déploiement depuis GitHub Actions vers un serveur | Images publiées, script de déploiement lancé à la main | Pas de staging ni de production automatiques |

Comme l'acceptait la section 5, une partie du MVP n'est pas sur `main` ; la chaîne du workflow de bout en
bout, prise en premier, y est.
