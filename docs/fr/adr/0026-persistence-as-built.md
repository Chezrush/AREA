> **Traduction** de [`adr/0026-persistence-as-built.md`](../../en/adr/0026-persistence-as-built.md). En cas d'écart, la version anglaise fait foi.

# ADR 0026 : Persistance telle que construite : un rôle par service, chiffrement des jetons et gestion de la clé

- **Statut** : Proposé, à confirmer par le groupe
- **Date** : 2026-12-21
- **Décideurs** : le groupe, à confirmer en séance
- **Jalon** : MVP
- **Remplace** : [ADR 0004](0004-persistance-postgresql.md) en partie (D1 à D3 ci-dessous)
- **Remplacé par** : -

## Contexte

L'ADR 0004 (Proposé, 2026-12-01) a choisi PostgreSQL et le chiffrement des jetons tiers par l'application,
avant que le code existe. Le MVP a ensuite été construit avec quatre services qui possèdent chacun leurs
données ([ADR 0011](0011-architecture-microservices-grpc.md), contrat de code § 1.4). Plusieurs points de
l'ADR 0004 ne correspondent plus au code, et le numéro 0007, réservé pour « stockage des jetons tiers et
rotation de clé » (tâche T015, jerem, `doc/plan/taches.csv`), n'a jamais été écrit. Cet ADR consigne ce
qui a été construit et liste ce que le groupe doit encore décider. Les chemins de code sont relatifs à
`server/internal/` sauf s'ils commencent par un dossier de la racine du dépôt.

## Pourquoi cette décision mérite un ADR

La base porte des garanties sur lesquelles le produit repose : le « jamais deux fois » des hooks et les
identifiants délégués conservés pour des hooks sans client ouvert (sujet), des runs terminés qui ne
changent jamais (contrat § 9). La clé qui protège les jetons tiers est le secret le plus critique d'un
déploiement : la perdre rend illisible chaque jeton stocké. Ces deux points sont difficiles à changer
une fois que de vraies données existent.

## Ce qui reste valable de l'ADR 0004

- **PostgreSQL 18** (`compose.yaml:285`), accédé avec **pgx v5** et **sqlc**, migrations avec
  **goose** (`server/go.mod`, `server/sqlc.yaml`).
- Déduplication des hooks par une contrainte d'unicité (colonne `external_id`) et `ON CONFLICT DO NOTHING`,
  dans la transaction qui avance le curseur (`engine/store/migrations/20261211181000_engine_init.sql:38`,
  `engine/store/queries/events.sql:10`).
- **Chiffrement par l'application** des jetons : enveloppe AES-256-GCM, une clé de données par valeur, la
  clé de chiffrement de clés hors de la base (détails plus bas).

## Écarts avec l'ADR 0004

| # | L'ADR 0004 dit | Le code fait | Acceptable ? Coût |
|---|---|---|---|
| D1 | Un rôle applicatif `area_app` à moindre privilège | Un schéma, un rôle et une URL par service : `identity`, `connector`, `workflow`, `engine` (`deploy/compose/db-init.sh:7-17` ; `IDENTITY_DATABASE_URL` et les autres, `compose.yaml:146,173,198,223`) | Oui : c'est la règle de propriété des données de l'ADR 0011. Coût : quatre mots de passe à fournir, une instance partagée et une seule sauvegarde |
| D2 | Les règles de structure (une seule condition, un seul successeur sur le tronc) sont des contraintes en base | Aucune contrainte de structure. Le graphe est une valeur `jsonb` par version (`workflow/store/migrations/20261213200000_workflow_init.sql:24-32`), vérifiée seulement en Go (`workflow/validation/shape.go`) | Acceptable pour le MVP. Coût : un bug de validation ou une écriture SQL à la main peut stocker un graphe invalide, et le moteur fait confiance à ce qu'il lit |
| D3 | Colonne `key_id` pour la rotation de la KEK | `key_id` est écrit (`connector/app/authorize.go:54`, `connector/app/tokens.go:171`) et chargé, mais aucun code ne le compare ; `Envelope` ne contient qu'une clé (`platform/crypto/envelope.go:31-34`) | Pas acceptable pour le produit final : voir « Manque dans la gestion de la clé » |
| D4 | Contrat § 9 (pas l'ADR 0004) : "Only the dedicated retention role may purge" les runs terminés | Aucun rôle de rétention n'existe (`db-init.sh` crée les quatre rôles des services et le rôle `grafana` en lecture seule), et aucun code ne supprime de runs ni de `hook_events` | Pas acceptable une fois SEC-GDPR construite : voir « Questions ouvertes » |
| D5 | Moindre privilège pour l'application | Chaque job `<service>-migrate` utilise la même URL que son service (`compose.yaml:158-162`) : le rôle d'exécution possède ses tables et pourrait supprimer un trigger | Accepté : les triggers protègent contre les bugs de l'application, pas contre un mot de passe de service volé |

Ce que la base garantit, au-delà de l'ADR 0004 :

- une version de workflow ne change jamais : un trigger refuse tout `UPDATE` (`workflow_init.sql:44-54`) ;
  une clé étrangère différée garantit la présence de la version courante (`workflow_init.sql:35-38`) ;
- un run terminé ne change jamais : un trigger refuse `UPDATE` et `DELETE` d'un run en `succeeded`,
  `failed`, `rejected` ou `expired` (`engine_init.sql:84-98`) ;
- un seul run par événement de hook (`engine_init.sql:54`) ; énumérations en `text` avec `CHECK` ;
  empreintes de 32 octets. La Row-Level Security, que l'ADR 0004 n'avait pas démontrée, n'est pas utilisée.

## Options considérées

**Rôles de base (D1).** (a) *Un rôle partagé*, comme dans l'ADR 0004 : le plus simple à fournir, mais
chaque service pourrait lire les tables des autres, ce qui enfreint le contrat § 1.4. (b) *Un rôle par
service*, tel que construit. (c) *Une base ou une instance par service* : isolation plus forte, mais quatre
processus PostgreSQL sur l'hôte de déploiement et quatre sauvegardes, pour une équipe de quatre. L'option
(b) est consignée. Un rôle propriétaire des migrations distinct par service, pour que le rôle d'exécution
ne puisse pas changer le schéma, reste possible plus tard (D5).

**Où la structure du workflow est vérifiée (D2).** (a) *En base*, avec des tables `nodes` et `edges` et
des contraintes, comme le proposaient les ADR 0003 et 0004 : les lignes invalides sont refusées même en
SQL à la main, mais une règle de branche sur plusieurs lignes demande des triggers et le modèle se
versionne plus mal. (b) *Dans l'application*, tel que construit : un graphe `jsonb` immuable par
sauvegarde, validé en Go avant d'être stocké. L'option (b) est consignée ; le stockage du graphe relève du
modèle du moteur ([ADR 0003](0003-modele-moteur-workflows.md), puis [ADR 0025](0025-workflow-graph-storage.md)).

## Manque dans la gestion de la clé

**Ce qui existe.** `platform/crypto/envelope.go` : AES-256-GCM (`KeySize` 32, ligne 14), une clé de
données et un nonce neufs par valeur (lignes 51-56), la clé de données scellée par la clé de chiffrement
de clés, un octet de version du format (lignes 17, 60). Les données additionnelles lient une valeur à sa
colonne et à sa ligne (`connector/store/aad/aad.go:9-26`) : une valeur copiée ailleurs ne s'ouvre pas.
La clé vient de `CONNECTOR_TOKEN_KEY`, 32 octets en base64 (`connector/config.go:85-92`). La clé publique
de `.env.example` est refusée sauf si `CONNECTOR_ENVIRONMENT` vaut `development` (`config.go:89-90`) ;
`compose.prod.yaml:108` la règle à partir d'`AREA_ENVIRONMENT`, obligatoire (`compose.prod.yaml:8`), et
`deploy/ssh/init-env.sh:30` génère une clé avec `openssl rand -base64 32`.

**Ce qui manque.**

- Rotation : une seule clé est chargée ; `Open` ne regarde pas `key_id` ; aucune commande ne rechiffre les
  clés de données sous une nouvelle clé. Changer `CONNECTOR_TOKEN_KEY` aujourd'hui rend illisible chaque
  jeton stocké.
- Clé perdue ou fausse : `Open` renvoie `ErrDecrypt` et l'appelant le renvoie tel quel
  (`connector/app/tokens.go:132-135`, `connector/app/run.go:80-83`). La connexion reste `connected` au lieu
  de demander à l'utilisateur de se reconnecter.
- Sauvegarde de la clé à part de la base, exigée par l'ADR 0004 : aucune procédure dans le dépôt, et
  aucune sauvegarde de la base non plus.
- Un service de secrets : OpenBao Transit est cité dans la vue d'ensemble de l'architecture (section 10),
  sans ADR ni code.
- Preuve : le critère de rotation appartient à SEC-CRYPTO, non retenue par le groupe ; le socle demande
  quand même que le cycle de vie des jetons soit documenté (#27).

## Questions ouvertes (non tranchées ici)

1. **Source de la clé.** Variable d'environnement (construit ; visible par `docker inspect` sur l'hôte),
   fichier de secret Compose ou Kubernetes (petit changement), ou OpenBao Transit (la clé ne quitte jamais
   OpenBao ; un service de plus à faire tourner, desceller et sauvegarder). Qui décide, et pour quel jalon ?
2. **Rotation.** Charger plusieurs clés repérées par `key_id`, une active en écriture et les autres en
   lecture, puis une commande de rechiffrement et le retrait de l'ancienne clé (T066, jerem, 1,5 jour avec
   le test des logs). Ou documenter qu'une nouvelle clé oblige chaque utilisateur à se reconnecter. Laquelle ?
3. **Clé perdue.** Traduire `ErrDecrypt` en `needs_reauth` pour que les utilisateurs se reconnectent, ou
   arrêter le service ?
4. **Rôle de rétention et purge (D4).** Un rôle dédié autorisé à supprimer les runs terminés, une purge
   qui supprime le trigger dans une migration, ou un trigger qui laisse passer un rôle précis. Cela
   conditionne les critères 3 et 5 de SEC-GDPR (T064, T068, raph) : aujourd'hui, un run terminé ne peut
   pas être supprimé sans changer le schéma.
5. **Sauvegardes.** Où sont gardés les dumps de la base et la clé, et ce que la suppression signifie pour
   les sauvegardes (critère 6 de SEC-GDPR, T063).

## Conséquences

- **Positives** : la documentation correspond au code ; la propriété des données par service est garantie
  par la propriété des schémas dans PostgreSQL ; un dump de la base sans la clé ne montre que du chiffré
  authentifié.
- **Négatives** : aucune règle de structure n'est garantie par la base ; la clé ne peut pas changer sans
  perdre toutes les connexions ; aucun chemin de purge n'existe pour les runs terminés.
- **Suites** : accepter cet ADR accepte les parties de l'ADR 0004 qui restent valables. Les questions 1 à
  3 vont à l'ADR de stockage des jetons réservé sous le numéro 0007 (T015, jerem) ; la question 4 à l'ADR
  de stockage des runs réservé sous le numéro 0009 (T103) ou à SEC-GDPR ; le contrat § 9 (rôle de
  rétention, `jsonb`) doit être aligné sur le code ; le cycle de vie des jetons doit être documenté (#27).

## ADR liés

- [ADR 0004](0004-persistance-postgresql.md) : la décision que celui-ci remplace en partie.
- [ADR 0011](0011-architecture-microservices-grpc.md) : un schéma et un rôle par service.
- [ADR 0017](0017-service-identity-and-webhooks.md) : identité des appelants en arrière-plan entre
  services, une question de secret distincte du stockage des jetons.
- [ADR 0020](0020-ownership-and-teams.md) (propriété et équipes) : les connexions partagées changent pour le compte de qui un jeton
  stocké agit.
- [ADR 0024](0024-authentication-built-by-the-team.md) (authentification écrite par l'équipe) : sessions et jetons de confirmation stockés en empreintes.
- ADR 0025 (stockage du graphe et modèle du moteur tel que construit) : l'écart de stockage du graphe qui accompagne D2.
