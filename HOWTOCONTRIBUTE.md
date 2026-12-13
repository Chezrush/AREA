# Étendre le produit

Ce guide explique comment ajouter un **Service**, une **Action**, une **REAction** ou un **type de nœud** de workflow. Il est rédigé pour quelqu'un qui découvre le code : chaque procédure doit pouvoir être suivie pas à pas, sans aide.

Pour le déroulé d'une contribution (issue, branche, pull request, relecture), voir [`CONTRIBUTING.md`](CONTRIBUTING.md).

> **État : squelette.** Les procédures seront écrites quand l'architecture du moteur et des connecteurs sera en place. Chaque procédure sera vérifiée en ajoutant réellement un élément en la suivant.

## Principes

- Ajouter un Service, une Action, une REAction ou un type de nœud **ne modifie pas le moteur de workflows**.
- Le catalogue est déclaré **une seule fois**, côté serveur. Les clients le découvrent via l'endpoint de description des services : aucun catalogue codé en dur ailleurs.
- Chaque type de nœud déclare les clés de données qu'il publie. Les nœuds suivants ne peuvent référencer que ces clés.
- Les identifiants délégués d'un service (jetons OAuth 2.0) ne sont jamais journalisés ni renvoyés aux clients.

## Ajouter un microservice au serveur

Le serveur est découpé en microservices gRPC derrière une gateway HTTP ([ADR 0011](doc/adr/0011-architecture-microservices-grpc.md)). `identity` est le service de référence : partir de lui.

1. **Point d'entrée** : copier `server/cmd/identity/` en `server/cmd/<service>/`, remplacer `serviceName`, le préfixe des variables (`IDENTITY_` → `<SERVICE>_`) et le port d'écoute (50052, 50053...). Le binaire garde le serveur de `grpcx.NewServer` (traces, `X-Request-ID`, journaux, récupération des panics), le service de santé `grpc.health.v1` et l'option `-healthcheck`.
2. **Configuration** : écrire `server/cmd/<service>/.env.example`, avec un commentaire et une valeur inoffensive pour chaque variable (vide pour un secret).
3. **Code métier** : dans `server/internal/<service>/`. Un service n'importe jamais le code `internal/` d'un autre service, seulement `internal/platform/` et les contrats générés.
4. **Contrat gRPC** : écrire `server/proto/area/<service>/v1/<service>.proto` (paquet `area.<service>.v1`), puis `make generate` dans `server/` (lint buf et génération dans `server/gen/`, à commiter).
5. **Données** : un schéma PostgreSQL et un rôle SQL propres au service, des requêtes sqlc et des migrations goose embarquées. Jamais de lecture dans le schéma d'un autre service : on l'appelle en gRPC.
6. **Compose** : ajouter le service dans `compose.yaml` sur le modèle d'`identity` (`<<: *go-service`, `build.args.SERVICE`, `env_file`, healthcheck). Ne pas publier de port : seul Traefik est exposé.
6b. **Identity of the user**: a service reads it with `authtoken.User(ctx)`, never from a request field. Every gRPC method refuses a call without the token of the gateway: list the ones that need none in `service.Spec.AnonymousMethods`, with the reason. In `compose.yaml`, pass `<SERVICE>_GATEWAY_PUBLIC_KEY`: the service does not start without it.
7. **Gateway** : si la gateway appelle le service, ajouter son adresse dans `GATEWAY_*` et l'enregistrer comme dépendance de `/health` dans `server/cmd/gateway/main.go`. Ouvrir la connexion avec l'option `signed`, qui ajoute le jeton interne à chaque appel.
8. **CI** : ajouter le service à la matrice `images` de `.github/workflows/server.yml`.
9. **Vérifier** : `make check` dans `server/`, puis `docker compose up --build` : le service doit apparaître `healthy` dans `docker compose ps` et dans `GET /api/health`.

## Ajouter ou modifier un endpoint de l'API HTTP

1. Décrire l'endpoint dans `server/api/openapi.yaml` **avant** le code, réponses d'erreur comprises (`application/problem+json`), sous le préfixe `/v1`.
2. `make generate` dans `server/` : l'interface `StrictServerInterface` change, et la compilation échoue tant que la méthode n'est pas implémentée dans `server/internal/gateway/httpapi/`.
2b. A route asks for a session unless the contract gives it `security: []`. The gateway checks the session before the body; add a public route to the `public` list of `contract_test.go`.
3. Ajouter un cas au test de conformité (`contract_test.go`) pour chaque réponse, erreurs comprises.
4. Commiter le contrat, le code généré et l'implémentation dans la même PR.

## Ajouter un Service

_À rédiger : déclaration du service, mécanisme d'autorisation (OAuth 2.0 ou autre), variables d'environnement à ajouter dans `.env.example`, tests._

## Ajouter une Action

_À rédiger : déclaration, paramètres, clés publiées, hook de détection, identification des événements pour ne jamais retraiter la même occurrence, tests._

## Ajouter une REAction

_À rédiger : déclaration, paramètres, clés publiées, exécution, gestion des erreurs du service tiers, tests._

## Ajouter un type de nœud

_À rédiger : interface commune (validation et exécution), enregistrement au démarrage, clés publiées, tests._

## Vérifier l'ajout

_À rédiger : où le nouvel élément apparaît (description des services, client web, client mobile), tests à lancer, mise à jour de la description OpenAPI si un endpoint change._
