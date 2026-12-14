# ADR 0011 : Architecture du serveur, gateway HTTP et microservices gRPC

- **Statut** : Proposé ; partiellement remplacé par l'ADR 0010 (file de tâches)
- **Date** : 2026-12-05
- **Décideurs** : val (Chezrush), à confirmer en séance avec raph, gab et jerem
- **Jalon** : MVP
- **Updated**: 2026-12-14, state of the services and of the follow-up (last section); the decision does not change
- **Remplace** : —
- **Remplacé par** : [ADR 0010](0010-work-queue-river.md), partially (work queue only)

## Contexte

L'ADR 0001 fixe le langage (Go) mais pas la forme du serveur. Le produit doit tourner seul, survivre
aux pannes d'un Service tiers ou d'une de ses parties, et pouvoir être repris par quelqu'un d'autre.
SYS-K8S (val) demande un déploiement Kubernetes, ENG-ASYNC et ENG-RETRY (gab) un exécuteur séparé
de l'API, et chaque membre doit pouvoir défendre une frontière d'architecture qu'il a portée.

## Alternatives réelles

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **Monolithe modulaire** (un binaire, paquets par domaine) | Le plus simple à lancer, à tester et à déboguer ; aucun appel réseau interne | Une panne ou une fuite mémoire de l'exécuteur des hooks emporte l'API ; pas de mise à l'échelle séparée ; les frontières ne sont tenues que par la discipline ; SYS-K8S perd beaucoup de son intérêt |
| **Gateway HTTP + microservices gRPC par domaine** | Pannes isolées par service ; mise à l'échelle séparée (l'exécuteur n'a pas la charge de l'API) ; contrats internes typés et versionnés (protobuf) ; un propriétaire par service | Appels réseau, latence et pannes partielles à gérer ; plus de configuration ; débogage distribué, qui exige une observabilité sérieuse (ADR 0013) |
| **grpc-gateway** (REST généré depuis les .proto) | Une seule source de vérité, moins de code | OpenAPI produite en v2 (Swagger 2.0), réponses d'erreur mal décrites ; l'API publique calque le découpage interne |
| **Connect-RPC** | gRPC et HTTP/JSON sur les mêmes handlers | API publique de style RPC (`POST /area.x.v1.Svc/Method`), peu naturelle pour le web et le mobile ; OpenAPI secondaire |

## Décision

**Une gateway HTTP écrite à la main, devant des microservices gRPC découpés par domaine.**

The "État" column is that of 5 December; the current state is in the last section.

| Service | Rôle | Propriétaire | État |
|---|---|---|---|
| `gateway` | API REST publique décrite en OpenAPI (ADR 0012), documentation Scalar, agrégation de la santé ; plus tard authentification des requêtes et limitation de débit. Aucune logique métier | val | **Créé** |
| `identity` | Comptes, OIDC, sessions (SEC-AUTH, SEC-GDPR) | raph | **Créé** (santé seulement) |
| `connector` | Services tiers, OAuth 2.0, jetons chiffrés, catalogue `about.json`, exécution des Actions et REActions | val | À créer |
| `workflow` | CRUD des workflows, validation structurelle à l'enregistrement, AI-PROMPT | jerem | À créer |
| `engine` | Hooks, runs, file de tâches, retries (ENG-ASYNC, ENG-RETRY, AI-REVIEW) | gab | À créer |

Seuls `gateway` et `identity` sont créés maintenant : `identity` sert de modèle de référence. Chaque
propriétaire crée son service sur sa branche en suivant `HOWTOCONTRIBUTE.md`, plutôt que d'hériter d'un
squelette vide qu'il n'a pas conçu.

Choix associés :

- **Code** : un seul module Go (`server/`), un binaire par service (`server/cmd/<service>`), le code
  propre à un service dans `server/internal/<service>`, le code partagé dans `server/internal/platform`.
  Un seul `go.sum` à auditer, et des frontières tenues par `internal/` et par la revue.
- **Contrats internes** : `.proto` dans `server/proto/area/<service>/v1`, générés par **buf** (lint,
  détection des changements cassants), code généré commité. La santé utilise le service standard
  `grpc.health.v1`, pas un RPC maison.
- **Données** : une instance PostgreSQL (ADR 0004), **un schéma et un rôle SQL par service**, sans droit
  sur les schémas des autres : aucune jointure entre services. Accès par **sqlc + pgx** (SQL écrit à la
  main, vérifié contre le schéma à la génération), migrations versionnées **goose** embarquées dans
  chaque service.
- **File de tâches** : see [ADR 0010](0010-work-queue-river.md) (River on PostgreSQL), which replaces the
  initial choice of Asynq on Redis. Redis keeps only caches and rate-limit counters.
- **Confiance entre services** : réseau Compose privé, seul Traefik est exposé. La gateway transmettra
  l'identité de l'utilisateur aux services dans un **jeton interne signé et court** (métadonnées gRPC) :
  un service n'accepte jamais un `user_id` non signé. Le chiffrement mutuel (mTLS) viendra du service
  mesh en Kubernetes (SYS-K8S), sans code applicatif.
- **Point d'entrée** : **Traefik** (fournisseur `file`, sans accès au socket Docker) route `/api/*` vers
  la gateway et routera `/` vers le client web. Le même Traefik sert d'Ingress Controller en Kubernetes.
- **Développement** : `docker compose watch` reconstruit un service quand son code change.

## Conséquences

**Positives**

- Une panne d'`identity` ne fait pas tomber la gateway : elle répond `503` sur `/health` avec la cause,
  puis repasse à `200` dès que le service revient (vérifié en arrêtant le conteneur).
- Chaque membre porte et défend un service et ses contrats.
- Le passage à Kubernetes (SYS-K8S) se fait service par service : une image par service, des
  healthchecks déjà en place (`<service> -healthcheck`).

**Négatives, compromis assumés**

- Plus d'éléments à faire tourner et à configurer qu'un monolithe : 5 services à terme, Traefik,
  PostgreSQL, Redis.
- Chaque appel interne peut échouer ou expirer : délais, retries et sémantique d'échec sont à écrire
  pour chaque appel, pas seulement pour les Services tiers.
- Le débogage passe par les traces distribuées : l'observabilité (ADR 0013) devient nécessaire, pas
  optionnelle.
- Le jeton interne signé et le service mesh restent à faire. Tant qu'ils n'existent pas, la sécurité
  entre services repose sur l'isolement du réseau Compose.

## Suivi

- Done: ADR 0010, River replaces Asynq as the work queue.
- Done (#86): the signed internal token. A JWT signed with Ed25519 (RFC 8037), valid 60 seconds, in
  the `authorization` gRPC metadata, written with the standard library: the header is a constant that
  is compared byte for byte, so a token cannot choose its algorithm. Ed25519 rather than a shared
  HMAC key, so that a service can verify a token but cannot forge one. A service refuses every method
  without a token, except those listed in its `main.go`. Limits: a token names no audience, so a
  service that received one could replay it to another for the rest of the 60 seconds; background
  calls carry no token. Only the service mesh remains to be done.
- Premier contrat `.proto` d'`identity` (T026, raph), puis jeton interne signé dans la gateway.
- Révision de cet ADR si le coût des appels internes se révèle trop élevé pour le MVP : un retour à un
  monolithe modulaire pour `workflow` et `engine` serait alors documenté dans un nouvel ADR.

## Update of 2026-12-14: state of the split

The decision stands. The status stays proposed, although the code contract, marked as accepted by the
team, lists the same services (section 1) and [ADR 0014](0014-technology-stack.md), proposed, would
accept this one.

| Service | Built | Missing |
|---|---|---|
| `gateway` | REST API for accounts, connections, catalogue, workflows and runs; signs the internal token | Removing a connection (answers `501`); rate limiting; webhook route |
| `identity` | Registration, email confirmation, login, sessions | OIDC; account deletion and export |
| `connector` | Catalogue, OAuth 2.0 connections, encrypted tokens, polls and reactions for GitHub, Discord and Spotify | Webhooks |
| `workflow` | Storage, immutable versions, checks on save, hooks sent to `engine` | AI-PROMPT |
| `engine` | Three processes from one image (`api`, `scheduler`, `worker`): hooks, runs, condition, retries, history | Replaying a failed run; AI-REVIEW |

`compose.yaml` starts them behind Traefik with the web client on `/`, and `compose.prod.yaml` deploys
them ([ADR 0008](0008-image-publication-and-deployment.md)).

**What the split has cost or left open**

- `workflow` and `engine` are kept in step by a call, not by a transaction. If `SetHook` fails, the
  request answers `503` and nothing resends the hook until the request is repeated
  ([architecture](../architecture/README.md)).
- `/health` asks `engine-api` only for `engine`: a stopped scheduler or worker does not show there.
- There is no Kubernetes manifest, hence no Ingress and no service mesh yet. Trust for background calls
  is the subject of [ADR 0017](0017-service-identity-and-webhooks.md).
- The revision foreseen above (merging `workflow` and `engine`) has not been triggered: the cost of
  internal calls has not been measured.

Since the follow-up above was written, the `identity` contract and the signing of the internal token in
`gateway` are done.
