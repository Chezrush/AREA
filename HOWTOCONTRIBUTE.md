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
7. **Gateway** : si la gateway appelle le service, ajouter son adresse dans `GATEWAY_*` et l'enregistrer comme dépendance de `/health` dans `server/cmd/gateway/main.go` (set `Database: true` if the service has a database). Ouvrir la connexion avec l'option `signed`, qui ajoute le jeton interne à chaque appel.
8. **CI** : ajouter le service à la matrice `images` de `.github/workflows/ci.yml`.
9. **Vérifier** : `make check` dans `server/`, puis `docker compose up --build` : le service doit apparaître `healthy` dans `docker compose ps` et dans `GET /api/health`.

## Ajouter ou modifier un endpoint de l'API HTTP

1. Décrire l'endpoint dans `server/api/openapi.yaml` **avant** le code, réponses d'erreur comprises (`application/problem+json`), sous le préfixe `/v1`.
2. `make generate` dans `server/` : l'interface `StrictServerInterface` change, et la compilation échoue tant que la méthode n'est pas implémentée dans `server/internal/gateway/httpapi/`.
2b. A route asks for a session unless the contract gives it `security: []`. The gateway checks the session before the body; add a public route to the `public` list of `contract_test.go`.
3. Ajouter un cas au test de conformité (`contract_test.go`) pour chaque réponse, erreurs comprises.
4. Commiter le contrat, le code généré et l'implémentation dans la même PR.

## Ajouter un Service

A service (a *provider* in the code) is declared in `connector` by one manifest and one registration line ([ADR 0015](doc/adr/0015-provider-manifests.md)). The manifest describes it on `/about.json`; each action and each reaction also needs its handler, or `connector` does not start.

1. Create `server/internal/connector/providers/<id>/manifest.yaml`. Every text is given in `en` and `fr`, and every parameter has a `label`:

   ```yaml
   id: example
   manifest_version: 1
   name: { en: Example, fr: Exemple }
   auth:
     type: oauth2            # or: none, with no other key
     authorize_url: https://example.com/oauth/authorize
     token_url: https://example.com/oauth/token
     pkce: true
     scopes: [read]
     authorize_params: { access_type: offline }   # optional, added to the authorization URL
     client_auth: header     # optional: header (default) or body, how the token endpoint takes the client secret
     client_id_env: EXAMPLE_CLIENT_ID
     client_secret_env: EXAMPLE_CLIENT_SECRET
   actions:
     - id: new_item
       description: { en: An item appears, fr: Un élément apparaît }
       detection: poll       # poll | push | both
       interval: { default: 60s, min: 30s }   # not for push
       params:
         type: object
         required: [folder]
         properties:
           folder: { type: string, label: { en: Folder, fr: Dossier }, minLength: 1 }
       outputs: { title: string, created_at: datetime }
   reactions:
     - id: add_note
       description: { en: Add a note, fr: Ajouter une note }
       side_effect: true
       idempotency: none     # native | none; only with a side effect
       params: { type: object, properties: {} }
       outputs: { note_id: string }
   ```

2. Next to it, `<id>.go` embeds the file:

   ```go
   // Package example is the Example provider.
   package example

   import _ "embed"

   // Manifest declares the provider.
   //
   //go:embed manifest.yaml
   var Manifest []byte
   ```

3. Register it in `server/internal/connector/providers/all.go`, with one handler per component, by id:

   ```go
   {Manifest: example.Manifest,
       Actions:   map[string]catalog.Poll{"new_item": example.NewItem},
       Reactions: map[string]catalog.Execute{"add_note": example.AddNote}},
   ```

   The signatures and their rules are in `server/internal/connector/catalog/handlers.go`. A handler reaches the provider with `call.Client` and sets the credential itself; `call.Params` are already checked against the manifest. It returns `catalog.ErrTokenRejected` when the access token is refused, `catalog.RateLimited` when the provider asks to wait, and an `apperr` error otherwise (`provider.rejected`, `provider.unavailable`); it never puts a token, a secret or an answer of the provider in the message. `connector` binds the cursor of a poll to the account and the parameters, caps the batch, and calls a reaction once per idempotency key. A handler leaves out an output key that the provider did not give. It is only called with a usable access token, even when it needs nothing but the secret: a refresh that fails for now is retried by `engine`.
4. For `oauth2`, add the two variables named by `client_id_env` and `client_secret_env` to `server/cmd/connector/.env.example`, with a comment and an empty value. No check finds a missing one. At the provider, register the product with the redirect URI `CONNECTOR_OAUTH_REDIRECT_URL`. A new authorization replaces both tokens: a provider that gives a refresh token only on first consent needs a parameter that forces it again (Google: `{ access_type: offline, prompt: consent }`). Without both variables the service is listed but cannot be connected.
5. For `oauth2`, to show the name of the connected account (required when the provider has actions), write `func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error)` in the package and register `{Manifest: example.Manifest, Account: example.Account}`. The client adds no credential: the function sets the `Authorization` header itself. The flow needs no other code. If the handlers need a secret of the answer of the token endpoint, such as a webhook URL, register `Secret` too: `connector` stores it encrypted and gives it back as `call.Secret`.
6. `make test`: an invalid manifest fails with the provider, the component and the rule.

## Ajouter une Action

_À rédiger : déclaration, paramètres, clés publiées, hook de détection, identification des événements pour ne jamais retraiter la même occurrence, tests._

## Ajouter une REAction

_À rédiger : déclaration, paramètres, clés publiées, exécution, gestion des erreurs du service tiers, tests._

## Ajouter un type de nœud

_À rédiger : interface commune (validation et exécution), enregistrement au démarrage, clés publiées, tests._

## Vérifier l'ajout

Run `docker compose up --build`, then `curl http://localhost:8080/api/about.json`: the service is listed with its actions and reactions, and `catalog_version` has changed. No client is modified.

_À rédiger : client web et client mobile._

## Release a version

A release is a `vX.Y.Z` tag on a commit of `main`. Before 1.0.0 the minor number carries the milestones (`v0.1.0` is the MVP, code contract section 5). The tag starts [`release.yml`](.github/workflows/release.yml), which gives the images of that commit the version tag, without building them again, and creates the GitHub Release.

1. In a pull request, rename `## [Non publié]` in `CHANGELOG.md` to `## [X.Y.Z] - YYYY-MM-DD` and add an empty `## [Non publié]` above it. The section becomes the body of the release as it is, so a link to a file of the repository must be a full URL. Check what will be published:

   ```sh
   bash .github/scripts/release-notes.sh vX.Y.Z
   ```

2. Merge it, then wait until the `images` run of the merge commit is green.
3. Tag that commit and push the tag:

   ```sh
   git switch main && git pull --ff-only
   git tag vX.Y.Z <commit SHA>
   git push origin vX.Y.Z
   ```

4. Follow the `release` run in the Actions tab, then check the release page.

When the run fails:

| Failed job | Cause | What to do |
| --- | --- | --- |
| `CHANGELOG section of the tag` | No section for the tag, or no entry in it. Nothing was published. | Delete the tag (`git push --delete origin vX.Y.Z`, `git tag -d vX.Y.Z`), fix `CHANGELOG.md` through a pull request, tag the new commit. |
| `Images` | The tagged commit has no image: its `images` run on `main` failed, or it is not a commit of `main`. No release was created, but some services may already have the version tag. | Re-run the failed `images` run of `main`, then the failed jobs of the `release` run. A tag outside `main` is deleted and set again on `main`. |
| `GitHub Release` | GitHub refused the release. The images have the version tag. | Read the error, then re-run the failed jobs. |

Never move or reuse the tag of a published release: publish a new patch version.

**Not automated yet:** the tag does not deploy to production, although the code contract asks for it (#105). To deploy a release by hand, follow [`doc/deployment.md`](doc/deployment.md) with `production` and the commit of the tag (`git rev-list -n 1 vX.Y.Z`).
