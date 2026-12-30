# Extending the product

This guide explains how to add a **Service**, an **Action**, a **REAction** or a workflow **node type**. It is written for someone who is new to the code: every procedure must be followable step by step, without help.

For the course of a contribution (issue, branch, pull request, review), see [`CONTRIBUTING.md`](CONTRIBUTING.md). Every procedure below changes code, so its pull request needs an entry in `CHANGELOG.md`; the label `skip-changelog` is for tooling only.

> **State:** the procedures for a microservice, an endpoint, a Service, an Action and a REAction are written against the code. Adding a node type, and checking an addition in the clients, are not written yet.

## Principles

- Adding a Service, an Action or a REAction **does not change the workflow engine**. A node type is not pluggable yet: see [Add a node type](#add-a-node-type).
- The catalogue is declared **once**, on the server. The clients discover it through the service description endpoint: no catalogue is hard-coded anywhere else.
- Each node type declares the data keys it publishes. Later nodes can only reference those keys.
- The delegated credentials of a service (OAuth 2.0 tokens) are never logged or sent back to the clients.

## Add a microservice to the server

The server is split into gRPC microservices behind an HTTP gateway ([ADR 0011](docs/en/adr/0011-architecture-microservices-grpc.md)). `identity` is the reference service: start from it.

1. **Entry point**: copy `server/cmd/identity/` to `server/cmd/<service>/` and replace `Name` and `EnvPrefix` in `service.Spec` (`IDENTITY_` → `<SERVICE>_`). Every service listens on `:50051` (`<SERVICE>_GRPC_ADDR`) in its own container. `service.Main` gives the server of `grpcx.NewServer` (traces, `X-Request-ID`, logs, panic recovery), the `grpc.health.v1` health service, the `-healthcheck` option and the `migrate` command.
2. **Configuration**: write `server/cmd/<service>/.env.example`, with a comment and a harmless value for each variable (empty for a secret).
3. **Business code**: in `server/internal/<service>/`. A service never imports the `internal/` code of another service, only `internal/platform/` and the generated contracts.
4. **gRPC contract**: write `server/proto/area/<service>/v1/<service>.proto` (package `area.<service>.v1`), then run `make generate` in `server/` (buf lint and generation into `server/gen/`, to be committed).
5. **Data**: a PostgreSQL schema and an SQL role of its own for the service, sqlc queries and embedded goose migrations. Never read the schema of another service: call it over gRPC. Add the service to the loop of `deploy/compose/db-init.sh`, which creates its role and schema, and its `<SERVICE>_DB_PASSWORD` to `.env.example` and `deploy/ssh/init-env.sh`.
6. **Compose**: add the service to `compose.yaml` on the model of `identity` (`<<: *go-service`, `build.args.SERVICE`, `env_file`, healthcheck). Do not publish a port: only Traefik is exposed. Add a `<service>-migrate` job on the model of `identity-migrate`, and the service to `compose.prod.yaml` for deployments.
6b. **Identity of the user**: a service reads it with `authtoken.User(ctx)`, never from a request field. Every gRPC method refuses a call without the token of the gateway: list the ones that need none in `service.Spec.AnonymousMethods`, with the reason. In `compose.yaml`, pass `<SERVICE>_GATEWAY_PUBLIC_KEY`: the service does not start without it.
7. **Gateway**: if the gateway calls the service, add its address to `GATEWAY_*` and register it as a dependency of `/health` in `server/cmd/gateway/main.go` (set `Database: true` if the service has a database). Open the connection with the `signed` option, which adds the internal token to every call.
8. **CI**: add the service to the `images` matrix of `.github/workflows/ci.yml`, and to the matrix of `.github/workflows/images.yml`, which publishes the images.
9. **Check**: run `make check` in `server/`, then `docker compose up --build`: the service must appear as `healthy` in `docker compose ps` and in `GET /api/health`.

## Add or change an HTTP API endpoint

1. Describe the endpoint in `server/api/openapi.yaml` **before** the code, error responses included (`application/problem+json`), under the `/v1` prefix.
2. Run `make generate` in `server/`: the `StrictServerInterface` interface changes, and the build fails until the method is implemented in `server/internal/gateway/httpapi/`.
2b. A route asks for a session unless the contract gives it `security: []`. The gateway checks the session before the body; add a public route to the `public` list of `contract_test.go`.
3. Add a case to the conformance test (`conformance_test.go`) for every response, errors included: `TestEveryResponseOfTheContractHasACase` fails while one is missing.
4. Commit the contract, the generated code and the implementation in the same PR.

## Add a Service

A service (a *provider* in the code) is declared in `connector` by one manifest and one registration line ([ADR 0015](docs/en/adr/0015-provider-manifests.md)). The manifest describes it on `/about.json`; each action and each reaction also needs its handler, or `connector` does not start.

1. Create `server/internal/connector/providers/<id>/manifest.yaml`. Every text is given in `en` and `fr`, and every parameter has a `label`:

   ```yaml
   id: example
   manifest_version: 1
   name: { en: Example, fr: Exemple }
   category: dev             # dev | streaming | music | organization | communication
   display: { mark: Ex, color: cassis }   # two letters and a colour token, for a client without the logo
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
   permissions:              # what each scope allows, in words; a scope without wording is refused
     - scope: read
       description: { en: Read the items, fr: Lire les éléments }
   option_sources:           # optional: lists of choices for the parameters, read at the provider
     - source: example.folders # <provider id>.<name>; `needs_parent: true` when it depends on another parameter
   actions:
     - id: new_item
       description: { en: An item appears, fr: Un élément apparaît }
       detection: poll       # poll | push | both; no webhook reaches the engine yet, so declare poll
       interval: { default: 60s, min: 30s }   # not for push
       params:
         type: object
         required: [folder]
         properties:
           folder: { type: string, label: { en: Folder, fr: Dossier }, minLength: 1, options: { source: example.folders } }
       outputs: { title: string, created_at: datetime }
   reactions:
     - id: add_note
       description: { en: Add a note, fr: Ajouter une note }
       side_effect: true
       idempotency: none     # native | none; only with a side effect
       params: { type: object, properties: {} }
       outputs: { note_id: string }
   ```

   Add `personal: true` to a parameter whose value is secret or belongs to the account of the user (a repository, a playlist): an [exported workflow](docs/en/server/area-file-format.md) leaves it out. Add it too to a parameter that says where data goes (an address, a folder): an imported file can then not choose it for the user. Nothing checks that a new parameter needs it: think of it in review.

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

   The signatures and their rules are in `server/internal/connector/catalog/handlers.go`. A handler reaches the provider with `call.Client` and sets the credential itself; `call.Params` are already checked against the manifest, and `call.Now` is the time of the call: lint refuses `time.Now`. It returns `catalog.ErrTokenRejected` when the access token is refused (`connector` then refreshes it and calls the handler once more, so a reaction returns it only when the provider has done nothing yet), `catalog.RateLimitedError` when the provider asks to wait, and an `apperr` error otherwise (`provider.rejected`, `provider.unavailable`) whose cause is `catalog.Refused`: the HTTP status, and the code of the provider when a closed list of the module holds it, which the user reads in the run; it never puts a token, a secret or an answer of the provider in the message. `connector` binds the cursor of a poll to the account and the parameters, caps the batch, and calls a reaction once per idempotency key. A handler leaves out an output key that the provider did not give. It is only called with a usable access token, even when it needs nothing but the secret: a refresh that fails for now is retried by `engine`.
4. For `oauth2`, add the two variables named by `client_id_env` and `client_secret_env` to `server/cmd/connector/.env.example`, with a comment and an empty value. No check finds a missing one. At the provider, register the product with the redirect URI `CONNECTOR_OAUTH_REDIRECT_URL`. A new authorization replaces both tokens: a provider that gives a refresh token only on first consent needs a parameter that forces it again (Google: `{ access_type: offline, prompt: consent }`). Without both variables the service is listed but cannot be connected.
5. For `oauth2`, to show the name of the connected account (required when the provider has actions), write `func Account(ctx context.Context, client *http.Client, accessToken string) (catalog.Account, error)` in the package and register `{Manifest: example.Manifest, Account: example.Account}`. The client adds no credential: the function sets the `Authorization` header itself. The flow needs no other code. If the handlers need a secret of the answer of the token endpoint, such as a webhook URL, register `Secret` too: `connector` stores it encrypted and gives it back as `call.Secret`. If the provider documents an endpoint that revokes a token, write `func Revoke(ctx context.Context, access catalog.Revocation) error` and register it as `Revoke`: it is called when the user disconnects the service, once the tokens are deleted here. If it documents none, say so in the page of the provider.
6. `make test`: an invalid manifest fails with the provider, the component and the rule.

The `ai` provider is the one exception to step 3: the versions it offers are read from `prompts/` at start-up, so `server/cmd/connector/main.go` adds it to `providers.All()` ([ADR 0015](docs/en/adr/0015-provider-manifests.md)). To add a version of a prompt, add a file and change no code: [`prompts/README.md`](prompts/README.md).

## Add an Action

An Action is a component of a Service: add an entry under `actions:` in the manifest of its provider (step 1 of [Add a Service](#add-a-service)), with its `outputs`, the keys that later nodes can reference, and register its `catalog.Poll` handler in `all.go` (step 3). The handler returns the new occurrences, oldest first, each with an `ExternalID`, and the cursor of the next poll (`catalog.Batch`); `engine` stores the cursor and records each occurrence once, by its `ExternalID`. Every action needs a `catalog.Poll` handler, even with `detection: push`: Traefik routes `/hooks` to the gateway, but no gateway handler serves it yet. Add the action to the table of `server/internal/e2e/components_test.go`, which checks that a workflow can use it.

## Add a REAction

A REAction is a component of a Service: add an entry under `reactions:` in the manifest (step 1 of [Add a Service](#add-a-service)), with `side_effect`, `idempotency` and its `outputs`, and register its `catalog.Execute` handler in `all.go` (step 3). Errors follow the rules of step 3. Add it to the table of `server/internal/e2e/components_test.go` too.

## Add an option source

An option source gives the choices of a parameter, such as the repositories of the user, through `GET /api/v1/services/{serviceId}/options`.

1. Declare it under `option_sources:` in the manifest (step 1 of [Add a Service](#add-a-service)), named `<provider id>.<name>`. With `needs_parent: true`, the choices depend on another parameter (the labels of a repository).
2. On each parameter that takes them, a string without `enum`, add `options: { source: example.folders }`, and `dependsOn: <parameter>` when the source needs a parent. The value is not checked against the list: a user can always type one.
3. Write a `catalog.ListOptions` handler and register it in `all.go`: `Options: map[string]catalog.ListOptions{"example.folders": example.Folders}`. It returns one page of the provider and the name of the next one; `connector` does the search, the page size and the cache. `parent` and `cursor` come from the client: refuse with `request.invalid` what is not of the expected form, and escape them in a URL. Errors follow the rules of step 3 of [Add a Service](#add-a-service).
4. Use only scopes that the manifest already asks for: a new scope makes every connected user connect again.

## Add a node type

Not pluggable yet: the kinds `trigger`, `reaction`, `condition` and `review` are fixed in the code, the engine included. A new kind changes, in this order:

1. The contracts: the four `kind` enums and `Node` of `server/api/openapi.yaml`, `NodeKind` and `Node` of `server/proto/area/workflow/v1/workflow.proto`, then `make gen` and `pnpm --filter @area/api-client gen`.
2. The checks on save, in `server/internal/workflow/validation/`: the fields of the node, the branches that leave it and the keys that it publishes.
3. The copies of a node, which lose a field that they do not know: `server/internal/gateway/httpapi/workflows.go`, the workflow file (`graph.go` and `decode.go` of `server/internal/workflow/app/portable/`) and `server/internal/engine/remote/grpc.go`. `server/internal/workflow/store/queries/descriptions.sql` leaves its settings out of the lists.
4. Its execution, in `server/internal/engine/step/step.go`.
5. The web client: `RunSteps.tsx`, `WorkflowItem.tsx` and the `runs.step` translations.

## Check the addition

Run `docker compose up --build`, then `curl http://localhost:8080/api/about.json`: the service is listed with its actions and reactions, and `catalog_version` has changed. No client is modified.

_To be written: web client and mobile client._

## Add an official template

Add one JSON file to `server/templates/`: the format and the checks are in [the official templates](docs/en/server/official-templates.md). A template only uses actions and reactions of the catalogue, and the tests save each one with the real validation. Changing a manifest that a template uses may require changing the template in the same pull request.

## Add a UI component

In `packages/ui` (see its [README](packages/ui/README.md)):

1. Write `src/components/Name.tsx` on the React Aria primitive that fits, with token classes only. Every string is a prop.
2. Add `Name.test.tsx` (behaviour and accessible names) and `Name.stories.tsx` next to it.
3. Export the component and its props type from `src/index.ts`.
4. Write `docs/en/ui/components/Name.md` and its translation in `docs/fr/ui/components/`.
5. Run `pnpm --filter @area/ui check`, then look at the story with `pnpm --filter @area/ui dev`: a class outside the tokens produces no CSS and no error.

## Release a version

A release is a `vX.Y.Z` tag on a commit of `main`. Before 1.0.0 the minor number carries the milestones (`v0.1.0` is the MVP, code contract section 5). The tag starts [`release.yml`](.github/workflows/release.yml), which gives the images of that commit the version tag, without building them again, builds the Android APK, creates the GitHub Release, deploys the images to production and serves the APK on production and staging. Only an administrator of the repository can push it.

1. In a pull request, rename `## [Non publié]` in `CHANGELOG.md` to `## [X.Y.Z] - YYYY-MM-DD` and add an empty `## [Non publié]` above it. The section opens the notes of the release as it is, so a link to a file of the repository must be a full URL. Check what will be published:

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

4. Follow the `release` run in the Actions tab, then check the release page (notes, images, APK) and the production site.

When the run fails:

| Failed job | Cause | What to do |
| --- | --- | --- |
| `CHANGELOG section of the tag` | No section for the tag, or no entry in it. Nothing was published. | Delete the tag (`git push --delete origin vX.Y.Z`, `git tag -d vX.Y.Z`), fix `CHANGELOG.md` through a pull request, tag the new commit. |
| `Images` | The tagged commit has no image: its `images` run on `main` failed, or it is not a commit of `main`. No release was created, but some services may already have the version tag. | Re-run the failed `images` run of `main`, then the failed jobs of the `release` run. A tag outside `main` is deleted and set again on `main`. |
| `Android APK` | The build of `mobile/Dockerfile` failed. No release was created, but the images may have the version tag. | Re-run the failed jobs if a download failed. Otherwise fix it through a pull request and release the next patch version. |
| `GitHub Release` | GitHub refused the release. The images have the version tag. | Read the error, then re-run the failed jobs. |
| `Deploy to production` | The release exists, but it did not start or did not answer. The log says whether the previous release is back. "Only the APK failed" means that the release runs. | Read the log. Re-run the job, or fix the cause and release the next patch version. |
| `Serve the APK on staging` | The host did not answer, or the file did not arrive whole. The previous APK stays. | Re-run the job. |

Never move or reuse the tag of a published release: publish a new patch version.

To put an earlier release back, see [`docs/en/deployment.md`](docs/en/deployment.md#roll-back).
