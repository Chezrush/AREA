> **Traduction** de [`persistence/choix-techno-persistance.md`](../../en/persistence/choix-techno-persistance.md). En cas d'écart, la version anglaise fait foi.

# Choix de la technologie de persistance : PostgreSQL vs MySQL/MariaDB vs MongoDB vs SQLite

> **Projet AREA, jalon Plan.** Document de choix pour la base de données du serveur.
> Date : 2026-12-01. **Statut : Proposé, à valider par le groupe** (aucune décision prise
> à ce jour ; un ADR sera rédigé une fois la décision validée).
>
> **Recommandation : PostgreSQL 18**, accès Go par **pgx + sqlc**, migrations **goose**.
> Preuve reproductible : [`spike/`](../../en/persistence/spike/) (`./spike/demo.sh --compare`).

Légende utilisée dans tout le document :
**[vérifié]** constaté par nous (commande, image Docker) ; **[mesuré]** chiffre produit par
notre spike ; **[source]** documentation externe datée ; **[hypothèse]** jugement non prouvé.

---

## 1. Contexte : ce que la base doit garantir

Le serveur est en Go ([ADR 0001](../adr/0001-technologie-serveur.md)). Le sujet impose des
règles que la persistance doit porter, ou au moins ne pas affaiblir :

| Exigence du sujet | Conséquence pour la base |
|---|---|
| Comptes locaux + identités externes OIDC liées | unicité `(issuer, subject)`, clés étrangères vers `users` |
| Jetons OAuth2 délégués conservés pour les hooks ; secrets jamais exposés (SEC-CRYPTO possible) | colonnes chiffrées, clé hors base, rotation |
| Workflow : 1 déclencheur, réactions, **au plus une condition** à deux branches, chaîne linéaire, pas de maximum à 4, validité **vérifiée à l'enregistrement** | modèle de graphe contraint, validation transactionnelle |
| Clés publiées par nœud (`{{ node_2.file_id }}`) | configuration et sorties par type de nœud : semi-structuré |
| Hooks autonomes, **jamais deux fois la même occurrence** | unicité de l'événement **et** création du run dans la **même transaction** |
| Exécutions visibles sur mobile, sémantique d'échec documentée | runs et étapes horodatés |
| Docker Compose, SYS-BACKUP possible | image officielle, sauvegarde/restauration outillée |

Le point dur n'est pas le volume (quelques milliers de lignes) mais **l'intégrité** : la
déduplication des hooks sous concurrence et la structure des workflows.

## 2. Options étudiées

| | **PostgreSQL** | **MySQL / MariaDB** | **MongoDB** | **SQLite** |
|---|---|---|---|---|
| Version testée [vérifié 2026-12-01] | `postgres:18-alpine` → 18.7 | `mysql:8.4` → 8.4.13 (LTS) ; `mariadb:11.8` → 11.8.10 | `mongo:8` → v8.3.17 | 3.45.3 (paquet Alpine 3.20) |
| Modèle | relationnel + JSONB indexable | relationnel + JSON | documents BSON | relationnel embarqué (fichier) |
| Index unique partiel | oui (`WHERE`), `NULLS NOT DISTINCT` (≥ 15) | non (contournement par colonne générée) | oui (`partialFilterExpression`) | oui |
| Transactions multi-objets | oui | oui (InnoDB) | oui, **replica set exigé** | oui, **un seul écrivain à la fois** |
| Row-Level Security | oui | non | non (droits par collection) | non (pas d'utilisateurs) |
| Pilote Go | pgx (natif), sqlc, ent, GORM | go-sql-driver/mysql, sqlc, ent, GORM | mongo-go-driver officiel | mattn/go-sqlite3 (cgo) ou modernc |

Les quatre sont libres et ont une image Docker officielle (SQLite n'en a pas besoin).
Les tailles d'images relevées [vérifié] : postgres:18-alpine 426 Mo, mariadb:11.8 478 Mo,
mysql:8.4 1,08 Go, mongo:8 1,14 Go.

## 3. Matrice pondérée

Notes de 1 (inadapté) à 5 (excellent), **pour AREA**. Poids sur 100.

| Critère | Poids | PostgreSQL | MySQL/MariaDB | MongoDB | SQLite |
|---|---:|:-:|:-:|:-:|:-:|
| Sécurité (détail § 4) | 25 | 5 | 3 | 3 | 2 |
| Intégrité transactionnelle et contraintes (dédup hooks) | 20 | 5 | 4 | 3 | 3 |
| Adéquation au modèle de workflow | 15 | 5 | 3 | 4 | 3 |
| Support Go | 10 | 5 | 4 | 4 | 3 |
| Opérations : Compose, sauvegarde/restauration (SYS-BACKUP) | 10 | 4 | 4 | 3 | 2 |
| Empreinte mémoire [mesuré] | 10 | 5 | 2 | 3 | 5 |
| Familiarité de l'équipe | 10 | 3 | 3 | 3 | 3 |
| **Score pondéré / 5** | **100** | **4,70** | **3,30** | **3,25** | **2,85** |

Justification des notes :

- **Intégrité.** PostgreSQL : `UNIQUE (hook_id, external_event_id)` + `INSERT … ON CONFLICT
  DO NOTHING RETURNING` + création du run et avance du curseur **dans une seule requête
  transactionnelle**, démontré sous 20 connexions concurrentes (§ 6). MySQL : `INSERT IGNORE`
  ou `ON DUPLICATE KEY` existent mais `INSERT IGNORE` transforme aussi d'autres erreurs en
  avertissements, et il n'y a pas de `RETURNING` [source : doc MySQL 8.4] ; MariaDB a
  `RETURNING`. MongoDB : l'index unique fonctionne (démontré), mais les transactions
  multi-documents exigent un replica set, même pour un seul nœud (démontré : `--replSet`).
  SQLite : correct mais un seul écrivain ; les hooks et l'API écrivent en même temps.
- **Modèle de workflow.** Avec PostgreSQL, les règles structurelles du sujet sont exprimées
  **en contraintes** (index uniques partiels, FK composite, CHECK) et la config de chaque
  nœud reste en JSONB. MongoDB stocke naturellement un workflow en un document, mais
  « au plus une condition » ne se contraint pas sans validateur `$jsonSchema` limité ou code
  applicatif. MySQL n'a pas d'index partiel ni `NULLS NOT DISTINCT`.
- **Support Go.** pgx est le pilote PostgreSQL de référence en Go, et sqlc génère du Go
  typé à partir de SQL écrit à la main [source : docs pgx/sqlc]. SQLite en Go passe soit par
  cgo (complique l'image), soit par un portage pur Go.
- **Empreinte mémoire** [mesuré, base vide, 10 s après démarrage] : PostgreSQL ≈ 22 Mio,
  MongoDB ≈ 122 Mio, MySQL ≈ 435 Mio (§ 6). SQLite tourne dans le processus Go.
- **Familiarité.** Inconnue à ce jour : **non évaluée, note neutre 3 partout**. À
  remplacer par l'avis de chaque membre ; un écart de 1 point ne change pas le classement.

## 4. Sécurité comparée

| Aspect | PostgreSQL | MySQL/MariaDB | MongoDB | SQLite |
|---|---|---|---|---|
| TLS client-serveur | oui (`ssl=on`, `sslmode=verify-full` côté pgx) | oui | oui | sans objet (fichier local) |
| Chiffrement au repos natif | non (disque/volume ; ou applicatif) | oui (InnoDB TDE, keyring) | Enterprise seulement (moteur chiffré) | non (extension SQLCipher payante/tierce) |
| Rôles, moindre privilège | rôles fins, GRANT par table/colonne | oui | oui (rôles par base/collection) | **aucun** |
| Row-Level Security | **oui** | non | non | non |
| Injection | requêtes paramétrées (protocole étendu pgx) ; sqlc n'émet que du paramétré | paramétré | injection d'opérateurs (`$where`, `$ne`) si on passe du JSON client tel quel | paramétré |
| Historique de failles | publié par version, correctifs mineurs trimestriels [source : postgresql.org/support/security] | publié (Oracle CPU trimestriels, MariaDB) | publié ; instances exposées sans auth historiquement fréquentes | faible surface (pas de réseau) |
| Sauvegarde chiffrée | `pg_dump` → chiffrement externe (age/gpg) | `mysqldump` idem | `mongodump` idem | copie de fichier idem |

**Chiffrement des jetons OAuth2 : applicatif (enveloppe AES-GCM) plutôt que pgcrypto.**

| | Enveloppe AES-256-GCM dans Go (proposé) | `pgcrypto` (`pgp_sym_encrypt`) |
|---|---|---|
| Où est la clé | hors base (secret Docker / variable, plus tard KMS) | doit être **envoyée à la base** dans chaque requête |
| Fuites possibles | aucune côté base : elle ne voit que des octets | la clé et le clair passent dans les requêtes : `log_statement`, `pg_stat_statements`, messages d'erreur |
| Vol d'un dump | inexploitable sans la KEK | inexploitable sans la clé, si elle n'a pas fuité par les logs |
| Portabilité | indépendant du SGBD | lié à PostgreSQL |
| Coût | ~75 lignes Go (spike), rotation via `key_id` | une ligne SQL |

Principe : une **DEK** aléatoire par connexion de service chiffre les jetons ; la DEK est
elle-même chiffrée par la **KEK** (clé maîtresse hors base). Une **AAD**
(`service_connection:<id>:access_token`) lie le chiffré à sa ligne : copié ailleurs, il ne
se déchiffre plus (démontré). Rotation de KEK : re-chiffrer les seules DEK, colonne `key_id`.

**Défense en profondeur proposée** : le serveur se connecte avec `area_app` (DML seulement,
pas de DDL, `audit_log` en ajout seul) ; les migrations utilisent `area_owner`. La RLS sur
`workflows` filtre par `app.user_id` positionné par transaction (démontré) ; l'étendre aux
autres tables est à décider (coût : chaque requête doit poser le contexte).

**Verdict sécurité** : PostgreSQL l'emporte grâce à la RLS, aux rôles fins et à
l'expressivité des contraintes. Le chiffrement au repos natif de MySQL ne compense pas :
pour les jetons, on veut de toute façon un chiffrement applicatif, indépendant du SGBD.

## 5. Modèle de données proposé

Schéma complet et commenté : [`spike/schema.sql`](../../en/persistence/spike/schema.sql). Relationnel pour tout
ce qui porte une règle ; JSONB seulement pour ce qui dépend du type de nœud.

```
users ─┬─ user_identities (issuer, subject) UNIQUE          ← OIDC : qui
       ├─ service_connections (jetons chiffrés, expiration)  ← OAuth2 : quoi
       ├─ workflows ─┬─ workflow_nodes (arbre contraint, config JSONB)
       │             └─ hooks (curseur, planification) ── hook_events UNIQUE(hook_id, external_event_id)
       │                                                        └── workflow_runs (1 run par événement) ── run_steps
       └─ audit_log (ajout seul)
```

**Workflows : tables relationnelles + JSONB, pas un document JSONB unique.** Un nœud par
ligne permet d'exprimer les règles du sujet en contraintes :

- `one_trigger_per_workflow` et **`one_condition_per_workflow`** : index uniques partiels ;
- `one_successor_per_branch` : unique `(parent_node_id, branch) NULLS NOT DISTINCT` → chaîne
  linéaire, la condition a au plus deux successeurs (`true`/`false`), branches qui ne se
  rejoignent pas (un seul parent par nœud) ; **aucun maximum de réactions** ;
- FK composite `(workflow_id, parent_node_id, parent_kind)` : le parent est dans le même
  workflow, et `CHECK` impose qu'une branche n'existe que sous la condition.

Restent à la **validation Go à l'enregistrement**, dans la même transaction : la condition a
bien ses deux successeurs, chaque `{{ ref.clé }}` cite une clé déclarée par un nœud
ancêtre, la config respecte le schéma du composant, et l'absence de cycle (les nœuds sont
réécrits à chaque version, jamais re-parentés). Écarté : un document JSONB par workflow
(simple à lire, mais aucune de ces règles n'est garantie par la base).

**Hooks et déduplication.** `hooks` porte le curseur (`jsonb` : date, ETag, id…) et
`next_poll_at` ; les workers prennent les hooks dus avec `FOR UPDATE SKIP LOCKED`
[hypothèse de conception, non testée ici]. L'ingestion d'un événement est **une transaction** :

```sql
WITH ev AS (INSERT INTO hook_events (hook_id, external_event_id, payload) VALUES (…)
            ON CONFLICT ON CONSTRAINT hook_events_dedup DO NOTHING RETURNING id, hook_id),
     run AS (INSERT INTO workflow_runs (workflow_id, workflow_version, hook_event_id)
             SELECT … FROM ev … RETURNING id)
UPDATE hooks SET cursor = …, next_poll_at = now() + interval '1 minute' WHERE id = …;
```

Si l'événement existe déjà, `ev` est vide, donc aucun run ; le curseur avance quand même.
Si le serveur tombe avant le `COMMIT`, rien n'est écrit et l'événement sera revu au
prochain passage, puis inséré une seule fois. `workflow_runs.hook_event_id UNIQUE` est un
second verrou. `external_event_id` = identifiant fourni par le Service, sinon hash stable
du contenu.

**Exécutions.** `workflow_runs` (statut, version du workflow exécutée) et `run_steps`
(une ligne par nœud et par tentative, `output` JSONB = clés publiées, `error` nettoyé, jamais
de jeton) : c'est ce que le mobile affiche, et la base de ENG-RETRY si retenue.

## 6. Preuve reproductible

```bash
cd docs/en/persistence/spike && ./demo.sh --compare   # sans --compare : PostgreSQL seul
```

Conditions [vérifié] : Apple M5, 16 Go, OrbStack (Docker 29.8.2, Compose 5.5.0, VM limitée
à 7,8 Gio), images déjà téléchargées, projet compose `area-persist-spike`, ports 55432,
53306, 57017. Le script supprime tout (`down -v`) en sortie. Sortie réelle du 2026-12-01
(extraits fidèles ; sortie complète en relançant) :

```
=== Démarrage (image déjà téléchargée) ===
postgres  prêt (healthy) en 2.5 s
mysql     prêt (healthy) en 6.6 s
mongo     prêt (healthy) en 1.5 s
postgres (PostgreSQL) 18.7

=== Mémoire au repos (docker stats, 10 s après healthy, base vide) ===
area-persist-spike-mongo-1      121.8MiB / 7.816GiB
area-persist-spike-mysql-1      435.4MiB / 7.816GiB
area-persist-spike-postgres-1   21.67MiB / 7.816GiB

=== (b) Workflow : 1 déclencheur, 5 réactions, 1 condition (4 réactions sur la branche vraie) ===
      noeud       |   kind    |      type_key       | branche
 trigger          | trigger   | github.issue_opened |
   node_2         | reaction  | drive.create_file   |
     node_3       | reaction  | sheets.append_row   |
       node_4     | condition | core.contains       |
         node_5   | reaction  | discord.send        | true
           node_6 | reaction  | gmail.send          |
         node_7   | reaction  | todoist.add_task    | false

=== (d) Règles structurelles refusées PAR LA BASE ===
-- deuxième condition dans le même workflow :
ERROR:  duplicate key value violates unique constraint "one_condition_per_workflow"
-- deuxième successeur de node_2 (la chaîne doit rester linéaire) :
ERROR:  duplicate key value violates unique constraint "one_successor_per_branch"
-- réaction sans parent (seul le déclencheur peut être racine) :
ERROR:  new row for relation "workflow_nodes" violates check constraint "workflow_nodes_check"

=== (c) Même événement de hook reçu deux fois → une seule exécution ===
-- réception 1 puis réception 2 du même événement gh-issue-4242 :
 gh-issue-4242 |          1        (runs_crees)
 gh-issue-4242 |          0        (runs_crees)
-- 20 réceptions SIMULTANÉES de gh-issue-4243 (20 connexions en parallèle) :
 external_event_id | runs
 gh-issue-4242     |    1
 gh-issue-4243     |    1
 total_hook_events | total_runs
                 2 |          2
 {"last_seen": "gh-issue-4243"}    (curseur avancé)

=== (e) Jeton OAuth2 chiffré par l'application (enveloppe AES-256-GCM, KEK hors base) ===
 service_key | key_id | octets |             debut_hex             | clair_trouve
 github      | kek-v1 |     66 | 3be598db4b6267463d26dfbe0d7a66f6… |            0
-- recherche dans les fichiers de données de PostgreSQL (après CHECKPOINT) :
témoin en clair  : 2 fichier(s)
jeton OAuth2     : 0 fichier(s)
-- relecture depuis la base et déchiffrement par l'application (KEK fournie) :
gho_SpikeDemoAccessToken0123456789abcd
-- même chiffré, autre ligne (AAD différente) : refusé
erreur: cipher: message authentication failed

=== Moindre privilège et RLS (rôle area_app) ===
ERROR:  permission denied for table audit_log      (DELETE)
ERROR:  must be owner of table workflows           (DROP TABLE)
 workflows_visibles_user_999 = 0
 workflows_visibles_user_1   = 2

=== MongoDB : même démonstration de déduplication ===
db version v8.3.17
gh-issue-4242 : run créé
gh-issue-4242 : refusé (code 11000)
runs = 1
```

Ce que cela prouve : (a) le schéma se crée ; (b) un workflow à 5 réactions dont 4 sur un
chemin est stocké, sans limite structurelle ; (c) **un événement reçu deux fois, ou 20 fois
en parallèle, ne crée qu'un run**, et le curseur avance dans la même transaction ; (d) deux
conditions, une chaîne non linéaire et un nœud orphelin sont refusés par la base ; (e) le
jeton n'apparaît ni dans la colonne ni dans les fichiers de données (le témoin en clair, lui,
y est trouvé), et seule l'application qui détient la KEK le relit. MongoDB obtient la même
dédup, au prix d'un replica set.

Mesures sur trois exécutions successives [mesuré] : démarrage PostgreSQL 1,6 / 2,6 / 2,5 s,
MySQL 5,5 / 6,4 / 6,6 s, MongoDB 1,7 / 1,5 / 1,5 s ; mémoire PostgreSQL 25,6 / 21,2 /
21,7 Mio, MySQL 447 / 439 / 435 Mio, MongoDB 142 / 122 / 122 Mio.

## 7. Décision proposée (à valider par le groupe)

1. **PostgreSQL 18** (image `postgres:18-alpine`, version à épingler dans le Compose final).
2. **Accès Go : pgx v5 + sqlc.** SQL écrit à la main (on garde `ON CONFLICT`, CTE, index
   partiels, RLS), Go typé généré, requêtes toujours paramétrées. Écartés pour ce projet :
   **GORM** (ORM à réflexion, masque le SQL qui porte justement nos garanties, erreurs
   tardives) ; **ent** (génération depuis un schéma Go, puissant pour les graphes, mais il
   faudrait réexprimer nos contraintes partielles et un second langage de schéma à défendre).
3. **Migrations : goose** (fichiers SQL versionnés `up`/`down`, binaire ou bibliothèque Go,
   lancé au démarrage avec `area_owner`). Écartés : **golang-migrate** (équivalent, choix
   défendable ; goose retenu pour les migrations Go optionnelles) ; **Atlas** (migrations
   déclaratives et lint de schéma, mais outil supplémentaire et fonctions avancées sous
   licence commerciale [source : atlasgo.io, à revérifier]).
4. Jetons OAuth2 : **chiffrement enveloppe AES-256-GCM dans Go**, KEK hors base.
5. Sauvegarde (si SYS-BACKUP) : `pg_dump -Fc` planifié, chiffré, restauration testée.

## 8. Alternatives écartées pour ce projet

- **MySQL/MariaDB** : solide et connu, mais sans index partiel ni RLS ; la règle « au plus
  une condition » et la dédup + run en une requête demanderaient triggers ou code Go. Le
  produit serait le même, avec plus de règles dans le code et une base qui consomme ≈ 20 ×
  plus de mémoire au repos (MySQL mesuré ; MariaDB non mesuré).
- **MongoDB** : un workflow = un document, lecture naturelle pour le builder. Mais
  l'intégrité structurelle passerait entièrement par Go, les transactions imposent un
  replica set dans le Compose, et le risque d'injection d'opérateurs impose une discipline
  supplémentaire. Le produit fonctionnerait, avec une base plus permissive à défendre.
- **SQLite** : zéro opération, idéal pour un prototype. Écarté parce que hooks, workers et
  API écrivent en parallèle (un seul écrivain), qu'il n'y a ni rôles ni RLS, et que le
  fichier lie la base au conteneur du serveur (pas de mise à l'échelle des workers).
  Il resterait utilisable pour des tests unitaires, mais on préfère tester sur PostgreSQL
  (testcontainers) pour tester les vraies contraintes.

## 9. Limites

- Une seule machine, base vide : les chiffres de mémoire sont des ordres de grandeur, pas
  une charge réelle ; configurations par défaut des images, non optimisées.
- MariaDB : version vérifiée mais ni démarrage ni mémoire mesurés.
- Le spike chiffre avec une KEK aléatoire par exécution ; la gestion réelle de la KEK
  (secret Docker, rotation) reste à écrire.
- `FOR UPDATE SKIP LOCKED` pour répartir les hooks entre workers, la RLS généralisée et la
  validation Go des références `{{ }}` ne sont pas démontrés ici.
- Le schéma n'est pas final : notamment confirmation de compte, sessions, jetons de
  réinitialisation, abonnements aux services hors connexion OAuth2.
- Familiarité de l'équipe non évaluée.

## 10. Sources (consultées le 2026-12-01)

- Versions : images Docker officielles `postgres:18-alpine` (créée 2026-11-18),
  `mysql:8.4` (2026-11-23), `mariadb:11.8` (2026-11-28), `mongo:8` (2026-11-20), via
  `docker run --rm <image> <binaire> --version` [vérifié].
- PostgreSQL 18 : `INSERT … ON CONFLICT`, index partiels, `NULLS NOT DISTINCT` (depuis 15),
  Row-Level Security — https://www.postgresql.org/docs/18/
- Politique de sécurité PostgreSQL — https://www.postgresql.org/support/security/
- MySQL 8.4 : `INSERT IGNORE`, `ON DUPLICATE KEY UPDATE`, chiffrement InnoDB —
  https://dev.mysql.com/docs/en/refman/8.4/en/
- MongoDB : transactions (replica set requis), index uniques et partiels —
  https://www.mongodb.com/docs/manual/core/transactions/
- SQLite : concurrence d'écriture — https://www.sqlite.org/lockingv3.html
- pgx — https://github.com/jackc/pgx ; sqlc — https://docs.sqlc.dev ;
  goose — https://github.com/pressly/goose ; golang-migrate —
  https://github.com/golang-migrate/migrate ; Atlas — https://atlasgo.io
- Go `crypto/cipher` (AES-GCM) — https://pkg.go.dev/crypto/cipher

Les liens de documentation n'ont pas été recopiés en ligne le jour même (pas de navigation
web pendant la rédaction) : ce sont des références à relire, et les affirmations qui en
dépendent sont marquées [source].
