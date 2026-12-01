# ADR 0002 — Technologie de persistance : PostgreSQL

- **Statut** : Accepté
- **Date** : 2026-12-01
- **Décideurs** : gigabyteZ390, Chezrush, R0GW1N
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : —

## Contexte

AREA doit **persister** l'état qui survit aux redémarrages et aux pannes : comptes et
identités externes (OIDC), **jetons délégués OAuth** (secrets, avec cycle de vie), catalogue
Services/Actions/REActions, **workflows sous forme de graphe** (trigger, réactions, au plus une
condition), déclarations de clés et mapping de données, et surtout la **persistance +
déduplication des événements de hooks** (une occurrence jamais retraitée — socle **CB6**).

Contraintes qui pèsent sur le choix :

- Le critère **décisif est la correction sous concurrence** (déduplication fiable des hooks),
  l'**intégrité référentielle** du graphe, la **sécurité des secrets** — **pas** le débit brut.
- Serveur **multi-conteneurs** (Docker Compose) **multi-utilisateurs** : plusieurs hooks
  écrivent en **concurrence** ; l'isolation entre utilisateurs compte.
- Besoin d'une **souplesse de schéma** raisonnable pour des configurations de nœuds
  hétérogènes.
- Serveur applicatif en **Go** (ADR 0001) → l'écosystème de pilotes doit être mûr.
- **Sécurité** exigée comme critère de sélection par le sujet.

## Options considérées

Quatre technologies sérieuses, comparées en détail (critères + **PoC reproductible** +
**sécurité**) dans
[`doc/persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md).
Résumé :

| Option | Pour | Contre (pour *ce* projet) |
|---|---|---|
| **PostgreSQL** | Relationnel strict **+ JSONB** indexable, FK/CHECK, dédup `ON CONFLICT`, **RLS natif**, `pgcrypto`, 0 perte d'écriture sous concurrence (PoC) | Serveur à administrer (vs SQLite embarqué) |
| **MySQL / MariaDB** | Relationnel ACID solide, très répandu | JSON moins ergonomique (pas de JSONB/GIN), **pas de RLS natif**, chiffrement au repos moins granulaire |
| **MongoDB** | Schéma document natif (nœuds hétérogènes) | **N'impose pas** l'intégrité référentielle du graphe, transactions multi-documents coûteuses |
| **SQLite** | Zéro administration, parfait en dev/tests | **Mono-écrivain** : sérialise et **perd des écritures** sous concurrence (PoC) ; **aucun contrôle d'accès** pour des secrets |

## Décision

La persistance est assurée par **PostgreSQL** (version 16 pour la PoC).

Raisons principales (preuves dans le comparatif et la PoC) :

1. **Correction sous concurrence démontrée** : déduplication des hooks tenue sous 50
   insertions simultanées → **1 seule ligne**, 0 erreur, **garantie par la base** (`UNIQUE` +
   `ON CONFLICT DO NOTHING`).
2. **Intégrité du graphe imposée par la base** : FK + `CHECK` rejettent les arêtes invalides
   (nœud inexistant, boucle) — la validité structurelle (CB4) ne repose pas sur le seul code.
3. **Relationnel + documentaire** : JSONB indexable pour les configurations de nœuds
   hétérogènes, sans renoncer à la rigueur relationnelle.
4. **Sécurité des secrets** : jetons chiffrés au repos (`pgcrypto`, démontré), **RLS natif**
   pour l'isolation multi-locataires, contrôle d'accès fin — sans édition payante.
5. **Fiabilité des écritures concurrentes** : **0 perte** là où SQLite en perd (PoC), et
   ~3,5× plus rapide sur ce profil.
6. **Écosystème Go mûr** (`pgx` / `database/sql`) et image officielle trivialement
   conteneurisable.

## Conséquences

**Positives**

- Invariants d'AREA (idempotence des hooks, intégrité du graphe) **portés par la base**,
  moins de code applicatif faillible.
- Sécurité par défaut forte (chiffrement colonne, RLS, moindre privilège, PITR via WAL).
- Souplesse JSONB pour les nœuds, sans multiplier les tables.

**Négatives / compromis assumés**

- Un **serveur** à administrer (vs le fichier SQLite) : conteneur, sauvegardes, migrations —
  coût opérationnel réel mais standard, absorbé par Docker Compose.
- Montée en compétence de l'équipe sur l'administration Postgres de base.

**Suivi**

- Le **pilote/ORM Go** (`pgx`, `database/sql`, GORM) et l'outil de **migrations** ne sont
  **pas gelés** par cet ADR : choisis au MVP sans nouvel ADR tant que le SGBD reste PostgreSQL.
- **SQLite** reste envisageable pour des **tests** locaux rapides, jamais comme base de
  production.
- Décision **révisable** si une preuve l'invalide : nouvel ADR documentant raison et coût.

## Preuves (reproductibles)

- Comparatif + sécurité :
  [`doc/persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md)
