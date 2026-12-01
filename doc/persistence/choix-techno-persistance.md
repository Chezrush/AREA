# Choix de la persistance : PostgreSQL vs MongoDB (synthèse d'après l'article ByteBase)

> **Projet AREA — Étape 1 : Architecture & choix des technologies**
> Document de décision sur la persistance, focalisé sur le duel **PostgreSQL vs MongoDB**
> et **sourcé uniquement** sur un article de synthèse.
> Date : 2026-12-01

---

## 0. Périmètre et source

Ce document est volontairement **mono-source** : son argumentaire provient **uniquement** de
l'article :

> Tianzhou, *« Postgres vs. MongoDB: a Complete Comparison in 2026 »*, **ByteBase**
> (mis à jour le 21 oct. 2026) — https://www.bytebase.com/blog/postgres-vs-mongodb/
> Compare **PostgreSQL 18** et **MongoDB 9.0**.

- **Périmètre** : l'article ne traite que **PostgreSQL vs MongoDB** ; ce document s'y tient et
  ne compare donc **que ces deux candidats**. Il restitue et discute l'article, puis en tire la
  lecture pour AREA.

> ⚠️ **Honnêteté sur la source** (exigée par le sujet : « n'écrire que ce qui est vrai et
> défendable »). L'article est **écrit par un éditeur (ByteBase)** qui vend de l'outillage de
> gouvernance pour **les deux** bases — un point de vue à considérer. De plus, les gains de
> performance annoncés par MongoDB (voir §5) sont des **chiffres du fournisseur dont l'article
> lui-même signale que la méthodologie n'est pas publiée**. Aucun **benchmark indépendant**
> n'est fourni. L'article conclut d'ailleurs : « *Benchmark your own workload before believing
> either.* »

---

## 1. Pourquoi comparer PostgreSQL et MongoDB

L'article part d'un constat de **popularité** et de **convergence** :

- **Popularité (Stack Overflow 2025)** : PostgreSQL est utilisé par **55,6 %** des répondants
  (base la plus utilisée et « la plus admirée » pour la 4ᵉ année) ; MongoDB par **24 %**.
  Côté personnes en apprentissage : **39,2 %** pour Postgres, **28,5 %** pour MongoDB.
- **Classement DB-Engines (oct. 2026)** : Postgres **#4** (+45 points sur un an), MongoDB
  **#5** (+7) ; Oracle, MySQL et SQL Server reculent.
- **Convergence** : les deux bases se rapprochent. MongoDB a ajouté les **transactions ACID
  multi-documents**, des **index secondaires** et une **validation de schéma imposée** ;
  PostgreSQL a amélioré son **JSON** (indexation, SQL/JSON, `JSON_TABLE`). Le choix devient
  donc « plus difficile », comparable au dilemme Postgres vs MySQL.

---

## 2. Tableau de synthèse (reproduit de l'article)

| Dimension | **PostgreSQL** | **MongoDB** |
|---|---|---|
| Licence | PostgreSQL License (type MIT/BSD) | **SSPL** |
| Modèle de données | Tabulaire, relationnel | Document |
| Support JSON | Capable et **intégré à SQL** | Natif, avec **validation de schéma imposée** (9.0) |
| Performance | Optimisé pour **requêtes complexes** | Optimisé pour **données dénormalisées** |
| Fiabilité | Transactions **ACID complètes** | Transactions + **bascule (failover) intégrée** |
| Scalabilité | **Scale‑up** (vertical) | **Scale‑out** (horizontal) |
| Utilisabilité | Requêtage **rigoureux et puissant** | Contraintes **relâchées, prise en main facile** |
| Opérabilité | Optimisé **mono-nœud** + large choix d'hébergeurs | Optimisé **multi-nœuds** + hébergement soigné |
| Écosystème | **Communautaire**, décentralisé, foisonnant | **Commercial**, centralisé, intégré |
| IA | Extension **`pgvector`** | **Recherche vectorielle intégrée** + Voyage AI |

Les sections suivantes détaillent chaque ligne.

---

## 3. Licence

- **PostgreSQL** : licence **PostgreSQL** (proche MIT/BSD), permissive.
- **MongoDB Community** : **SSPL** (*Server Side Public License*) depuis oct. 2018, **non
  approuvée par l'OSI**, créée pour empêcher des services hébergés concurrents. Le composant
  de recherche auto-hébergé (`mongot`) est aussi en SSPL. Une édition **Enterprise Advanced**
  commerciale existe.
- Les deux **autorisent l'usage interne**.

> **Pour AREA.** Un projet scolaire en usage interne n'est pas bloqué par la SSPL, mais c'est
> une **contrainte de licence** (et de gouvernance) **réelle** à connaître ; la licence de
> Postgres est **sans friction**.

---

## 4. Modèle de données & support JSON

- **PostgreSQL** : tables, colonnes et types prédéfinis, **clés étrangères**. Peut **imiter le
  document** via une colonne **JSONB** (`CREATE TABLE my_collection (id … , data JSONB);`).
  Depuis PostgreSQL 17 : fonctions **SQL/JSON** dont `JSON_TABLE`. L'article affirme que
  Postgres a « *the best JSON support among all open source relational databases* ».
- **MongoDB** : **documents** (BSON) dans des **collections**, champs imbriqués et tableaux,
  pensé pour le **semi-structuré**. Correspondance des concepts : *Table → Collection*,
  *Row → Document*, *Column → Field* (pas de notion de *Schema*).
- **Avantages JSON revendiqués pour MongoDB** par l'article : (1) un **validateur de schéma
  intégré** — en 9.0, le niveau « constraint » applique les règles à **chaque écriture** et
  **garantit la conformité des documents existants** (ce que ne faisait pas un validateur
  avant 9.0) ; Postgres n'a pas d'équivalent natif pour JSONB (on passe par des contraintes
  `CHECK` ou `pg_jsonschema`). (2) Une **intégration Node.js / front** appréciée des
  développeurs full-stack.

---

## 5. Performance

- **Dépend du motif d'accès** (l'article insiste là-dessus) :
  - **MongoDB** est généralement **plus rapide quand une opération couvre plusieurs entités**
    (données **dénormalisées**, **pas de jointures**).
  - **PostgreSQL** est **meilleur sur les requêtes complexes** (SQL, optimiseur de requêtes).
- Évolutions récentes : **PostgreSQL 18** ajoute l'**I/O asynchrone** et le *skip scan* pour
  les index B-tree multicolonnes. **MongoDB 9.0** **annonce** jusqu'à **+35 % en lecture** et
  **+30 % en mise à jour** vs 8.0 — mais **méthodologie non publiée** (chiffres fournisseur).
- Conseil explicite de l'article : **« benchmarkez votre propre charge »**.

> **Pour AREA.** À retenir : mesurer **notre propre charge** plutôt que de se fier à des
> chiffres génériques avant de trancher un point de performance.

---

## 6. Fiabilité

- **Historique** : MongoDB était **moins fiable au départ** (pas d'ACID). Le moteur
  **WiredTiger** (racheté en 2014) devient le moteur par défaut en 3.2. Les **transactions ACID
  multi-documents** arrivent en **4.0 (2018)** sur *replica sets*, **4.2 (2019)** sur clusters
  *shardés*. Le *write concern* par défaut est **`majority`** depuis la 5.0.
- **Verdict de l'article** : « *from the transaction perspective, MongoDB is as solid as
  Postgres* ».
- **Bascule (failover)** : **intégrée** chez MongoDB (via *replica sets*) ; **PostgreSQL**
  requiert un **outil tiers**, **Patroni** étant le standard de fait.

---

## 7. Scalabilité

- Formule de l'article : « ***MongoDB scales out, while Postgres scales up*** ».
- **MongoDB** : **sharding automatique** et **resharding** (changement de clé de shard a
  posteriori).
- **PostgreSQL** : on **monte d'abord en puissance** (scale-up) et on **diffère le sharding** ;
  celui-ci reste possible via **Citus** ou **au niveau applicatif** (exemple **Notion** cité).

---

## 8. Utilisabilité

- **MongoDB** : **aucune imposition de schéma** en amont, **courbe d'apprentissage douce** ;
  premier pilote **Node.js** officiel dès 2010.
- **PostgreSQL** : **impose le schéma**, plus **strict** (plus encore que MySQL).
- **MQL** (langage de MongoDB) est jugé **moins puissant que SQL** pour les requêtes complexes.

---

## 9. Opérabilité

- En **multi-nœuds**, MongoDB est **plus simple à exploiter** (sharding et failover intégrés) ;
  mais sur **un seul nœud**, ses fonctions distribuées sont un **surcoût**.
- **Garde-fous MongoDB 9.0** : une opération est **plafonnée à 1 Go ou 20 % de la mémoire**
  serveur (le plus grand des deux) ; **10 000** transactions multi-documents ouvertes par
  défaut ; des requêtes venant des versions 8.x peuvent échouer en `ExceededMemoryLimit`.
- **Hébergement** : **beaucoup de fournisseurs** hébergent Postgres ; MongoDB n'est hébergé par
  des tiers que **via des accords** avec MongoDB Inc. (Alibaba Cloud, Tencent Cloud cités) —
  *Amazon DocumentDB* et *Azure Cosmos DB* n'implémentent que l'**API** MongoDB. **Atlas** :
  palier gratuit 512 Mo, *Flex* plafonné à ~30 $/mois, dédié à partir de ~57 $/mois.

---

## 10. Écosystème & IA

- **Écosystème** : **PostgreSQL** est **extensible** et **communautaire** (nombreuses
  extensions ; hébergé par Heroku, Supabase, Neon, Render, Fly.io…). **MongoDB** est une
  **entreprise open-source commerciale** qui **acquiert** des briques : WiredTiger (2014),
  mLab (2018, hébergement), Realm (2019, mobile — *Atlas Device Sync* **arrêté en sept. 2025**,
  le Realm embarqué survivant en open source), **Voyage AI** (2025, *embeddings*).
- **IA** : **PostgreSQL** via l'extension **`pgvector`** (choix par défaut quand l'appli est
  déjà sur Postgres) ; **MongoDB** a une **recherche vectorielle intégrée**, désormais
  disponible **en auto-hébergé** (Community/Enterprise) depuis mi-2026, plus les modèles
  **Voyage AI**.

---

## 11. Sécurité (ce que la source en dit)

> L'article **ne comporte pas de section sécurité dédiée** ; il ne faut donc pas lui en faire
> dire plus qu'il n'en dit. Les éléments **touchant à la sécurité** qu'il fournit, utiles pour
> AREA :

- **Fiabilité / durabilité** (une propriété de sécurité) : transactions **ACID** des deux
  côtés, **write concern `majority`** par défaut chez MongoDB, **failover** intégré (Mongo) vs
  Patroni (Postgres) — voir §6.
- **Intégrité des données** : la **validation de schéma imposée** de MongoDB 9.0 (§4) et les
  **contraintes relationnelles** de Postgres réduisent les données incohérentes.
- **Gouvernance / chaîne d'approvisionnement** : la **licence SSPL** de MongoDB (§3) est un
  paramètre de conformité à tracer.

> **La comparaison de sécurité approfondie exigée par le sujet** (contrôle d'accès, chiffrement
> des jetons **au repos**, isolation par ligne, surface d'attaque, sauvegarde/restauration)
> **dépasse le périmètre de cet article** et doit faire l'objet d'une analyse dédiée.

---

## 12. Lecture pour AREA et décision

L'article propose une **règle de choix** claire :

- « *Choose **Postgres** if your application has complex business logic and requires complex
  queries.* »
- « *Choose **MongoDB** if your application has a simple data model and handles web scale
  data.* »

**AREA correspond au premier cas, pas au second** :

1. **Logique métier complexe** : moteur de workflows, nœuds *condition*, mapping de données
   entre nœuds, validation structurelle à l'enregistrement.
2. **Requêtes et invariants relationnels** : graphe de workflow avec **intégrité
   référentielle**, liens comptes ↔ identités ↔ jetons ↔ services.
3. **Pas de « web scale »** : AREA n'a pas de contrainte d'échelle horizontale massive qui
   justifierait le *scale-out* et le sharding automatique de MongoDB.

Appliquée à AREA, la **grille même de l'article** désigne donc **PostgreSQL**. S'y ajoutent,
hors article mais cohérents : la **licence sans friction** (vs SSPL) et l'**intégrité imposée
par la base** (clés étrangères), là où MongoDB reporterait ces invariants dans le code
applicatif.

> ### ✅ Conclusion : **PostgreSQL** pour la persistance d'AREA.

L'article reconnaît MongoDB « aussi solide que Postgres » côté transactions, mais oriente
explicitement vers **Postgres pour les applications à logique métier complexe** — le profil
d'AREA. MongoDB resterait pertinent si AREA était surtout un **stockage de documents
dénormalisés à très grande échelle**, ce qu'il n'est pas.

---

## 13. Références

- **Source unique** : Tianzhou, *« Postgres vs. MongoDB: a Complete Comparison in 2026 »*,
  ByteBase, maj 21 oct. 2026 — https://www.bytebase.com/blog/postgres-vs-mongodb/

> **Rappel de prudence.** Source **unique et éditée par un fournisseur** ; chiffres de
> performance MongoDB **non vérifiés** (méthodologie non publiée) ; faits 2025–2026 (rachats,
> versions) **non recoupés** par une seconde source. À défendre comme une **synthèse de la
> littérature**, pas comme une preuve mesurée.
