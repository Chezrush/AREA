> **Traduction** de [`adr/0011-architecture-microservices-grpc.md`](../../en/adr/0011-architecture-microservices-grpc.md). En cas d'écart, la version anglaise fait foi.

# ADR 0011 : Architecture du serveur, gateway HTTP et microservices gRPC

- **Statut** : Proposé ; partiellement remplacé par l'ADR 0010 (file de travail)
- **Date** : 2026-12-05
- **Décideurs** : val (Chezrush), à confirmer en séance avec raph, gab et jerem
- **Jalon** : MVP
- **Remplace** : —
- **Remplacé par** : [ADR 0010](0010-work-queue-river.md), partiellement (file de travail seulement)
- **Mis à jour** : 2026-12-14, état des services et du suivi (dernière section) ; la décision ne change pas
- **Mis à jour** : 2026-12-21, limitation de débit, Google et contrôles de santé sont construits (dernière section) ; la décision ne change pas
- **Mis à jour** : 2026-12-29, AI-PROMPT est construit dans `connector`, pas dans `workflow` : la version est un paramètre d'une réaction, donc `workflow` la contrôle à l'enregistrement comme les autres ([AI-PROMPT](../features/ai-prompt.md))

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

La colonne « État » est celle du 5 décembre ; l'état actuel se trouve dans la dernière section.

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
- **File de travail** : voir l'[ADR 0010](0010-work-queue-river.md) (River sur PostgreSQL), qui remplace
  le choix initial d'Asynq sur Redis. Redis ne garde que les caches et les compteurs de limitation de
  débit.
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

- Fait : ADR 0010, River remplace Asynq comme file de travail.
- Fait (#86) : le jeton interne signé. Un JWT signé en Ed25519 (RFC 8037), valable 60 secondes, dans
  les métadonnées gRPC `authorization`, écrit avec la bibliothèque standard : l'en-tête est une constante
  comparée octet par octet, donc un jeton ne peut pas choisir son algorithme. Ed25519 plutôt qu'une clé
  HMAC partagée, pour qu'un service puisse vérifier un jeton sans pouvoir en forger un. Un service refuse
  toute méthode sans jeton, sauf celles listées dans son `main.go`. Limites : un jeton ne nomme aucune
  audience, donc un service qui en a reçu un pourrait le rejouer vers un autre pendant le reste des 60
  secondes ; les appels en arrière-plan ne portent aucun jeton. Seul le service mesh reste à faire.
- Premier contrat `.proto` d'`identity` (T026, raph), puis jeton interne signé dans la gateway.
- Révision de cet ADR si le coût des appels internes se révèle trop élevé pour le MVP : un retour à un
  monolithe modulaire pour `workflow` et `engine` serait alors documenté dans un nouvel ADR.

## Mise à jour du 2026-12-14 : état du découpage

La décision tient. Le statut reste « proposé », bien que le contrat de code, marqué comme accepté par
l'équipe, liste les mêmes services (section 1) et que l'[ADR 0014](0014-technology-stack.md), proposé,
accepterait celui-ci.

| Service | Construit | Manquant |
|---|---|---|
| `gateway` | API REST pour les comptes, les connexions, le catalogue, les workflows et les runs ; signe le jeton interne | Limitation de débit ; route des webhooks |
| `identity` | Inscription, confirmation par e-mail, connexion, sessions | OIDC ; suppression et export du compte |
| `connector` | Catalogue, connexions OAuth 2.0, jetons chiffrés, polls et réactions pour GitHub, Discord et Spotify ; prompts versionnés (AI-PROMPT) | Webhooks |
| `workflow` | Stockage, versions immuables, contrôles à l'enregistrement, hooks envoyés à `engine` | - |
| `engine` | Trois processus d'une même image (`api`, `scheduler`, `worker`) : hooks, runs, condition, retries, historique | Rejeu d'un run en échec ; AI-REVIEW |

`compose.yaml` les démarre derrière Traefik avec le client web sur `/`, et `compose.prod.yaml` les
déploie ([ADR 0008](0008-image-publication-and-deployment.md)).

**Ce que le découpage a coûté ou laissé ouvert**

- `workflow` et `engine` sont maintenus en phase par un appel, pas par une transaction. Si `SetHook`
  échoue, la requête répond `503` et rien ne renvoie le hook tant que la requête n'est pas répétée
  ([architecture](../architecture/README.md)).
- `/health` n'interroge `engine-api` que pour `engine` : un scheduler ou un worker arrêté n'y apparaît
  pas.
- Il n'y a pas encore de manifeste Kubernetes, donc ni Ingress ni service mesh. La confiance pour les
  appels en arrière-plan fait l'objet de l'[ADR 0017](0017-service-identity-and-webhooks.md).
- La révision prévue plus haut (fusionner `workflow` et `engine`) n'a pas été déclenchée : le coût des
  appels internes n'a pas été mesuré.

Depuis la rédaction du suivi ci-dessus, le contrat d'`identity` et la signature du jeton interne dans
`gateway` sont faits.

## Mise à jour du 2026-12-21 : limitation de débit, Google et santé

La décision reste en vigueur. Elle corrige trois lignes du tableau et de la liste ci-dessus.

- La limitation de débit est construite (#203) : `gateway` limite les tentatives d'inscription et de
  connexion, avec des compteurs dans Redis. Le manque « limitation de débit » de la ligne `gateway` est
  comblé.
- `connector` sert aussi Google (#205), en plus de GitHub, Discord et Spotify
  (`server/internal/connector/providers/all.go`).
- `/health` interroge désormais les trois modes d'`engine` (`engine-api`, `engine-scheduler`,
  `engine-worker`), ainsi que la base de données (#202, `server/cmd/gateway/main.go`). Un scheduler ou un
  worker arrêté y apparaît.
- Supprimer une connexion est construit (#482) : `gateway` met en pause les workflows qui en dépendent
  par `workflow`, puis `connector` supprime la connexion et révoque l'accès.
- Toujours vrai : il n'y a aucun manifeste Kubernetes,
  donc ni Ingress ni service mesh (`deploy/` ne contient que des fichiers Compose, SSH et Traefik).
