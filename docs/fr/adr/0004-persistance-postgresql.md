> **Traduction** de [`adr/0004-persistance-postgresql.md`](../../en/adr/0004-persistance-postgresql.md). En cas d'écart, la version anglaise fait foi.

# ADR 0004 — Persistance : PostgreSQL, jetons tiers chiffrés côté application

- **Statut** : Proposé — à valider par le groupe ; partiellement remplacé par ADR 0026
- **Date** : 2026-12-01
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), à confirmer en séance
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : [ADR 0026](0026-persistence-as-built.md) en partie

## Pourquoi cette décision mérite un ADR

La base porte trois garanties du socle commun : la validité structurelle des workflows, le
« jamais deux fois » des hooks (ADR 0006) et la conservation des identifiants délégués. Elle conditionne
aussi le chiffrement des jetons (socle), la persistance des runs suspendus (AI-REVIEW) et la file de travail
d'ENG-ASYNC si elle est adossée à PostgreSQL. Changer de base après le MVP oblige à réécrire les migrations, les
requêtes et la stratégie de sauvegarde.

## Contexte

Serveur Go (ADR 0001), Docker Compose, modèle de workflow en graphe borné (ADR 0003), jetons OAuth2
stockés pour des hooks sans client ouvert.

## Alternatives réelles

Comparées dans `docs/fr/persistence/choix-techno-persistance.md` (matrice pondérée, sécurité, spike) :
**PostgreSQL 18** (4,70 / 5), **MySQL 8.4 / MariaDB 11.8** (3,30), **MongoDB 8.3** (3,25),
**SQLite** (2,85). La familiarité de l'équipe est inconnue et a reçu une note neutre partout.

## Décision proposée

- **PostgreSQL 18**. Accès Go par **pgx v5 + sqlc** (SQL écrit à la main, code typé généré).
  Migrations **goose**.
- Déduplication des hooks par `UNIQUE (hook_id, external_event_id)` + `INSERT … ON CONFLICT DO
  NOTHING`, dans la transaction qui avance le curseur.
- Les règles de structure exprimables en base (une seule condition, un seul successeur sur le tronc)
  sont des **contraintes** en plus de la validation Go. Les références `{{ }}`, les cycles et les deux
  branches de la condition restent validés en Go.
- **Jetons OAuth2 chiffrés par l'application** (enveloppe AES-256-GCM : une DEK par jeton, chiffrée
  par une KEK hors base). AAD liée à la ligne. Colonne `key_id` pour la rotation de la KEK. Rôle
  applicatif `area_app` à moindre privilège.

## Conséquences acceptées

- **Positives** : déduplication et contraintes de structure garanties par la base et démontrées
  (même événement reçu 2 fois puis 20 fois en parallèle : un seul run). Dump inexploitable sans la
  KEK. Empreinte au repos mesurée à environ 22 Mio.
- **Négatives** : le chiffrement applicatif est du code à nous (environ 75 lignes dans le spike), à
  tester et à défendre. La KEK devient un secret critique, qui doit être sauvegardé **à part** de la
  base, sans jamais être commité (dépôt public). Les requêtes SQL sont écrites à la main.
- **Avec MongoDB** : workflows stockés en documents, plus naturels à écrire. Mais la déduplication
  exige un replica set (démontré dans le spike), et les contraintes de structure seraient
  entièrement applicatives.
- **Avec MySQL/MariaDB** : modèle relationnel équivalent, sans Row-Level Security, et environ
  435 Mio au repos mesurés pour MySQL contre 22 Mio pour PostgreSQL.
- **Avec SQLite** : pas de conteneur, mais un seul écrivain à la fois. Cela convient mal à un
  ordonnanceur de hooks concurrent et à plusieurs instances.

## Preuves

- `docs/en/persistence/spike/demo.sh --compare` : sortie réelle dans le document de choix, § 6.
- Non démontré à ce jour : `SKIP LOCKED` multi-instances, RLS étendue à toutes les tables.
