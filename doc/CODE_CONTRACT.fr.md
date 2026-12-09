# AREA : contrat de code

> **Traduction** de [`CODE_CONTRACT.md`](CODE_CONTRACT.md). En cas de différence, la version anglaise fait foi.

- **Version** : 1.0 du 2026-12-09
- **Statut** : accepté par l'équipe (décisions consignées le 2026-12-09)
- **Référence** : le fichier anglais. `CODE_CONTRACT.fr.md` en est la traduction ; s'ils divergent, l'anglais l'emporte.
- **Portée** : chaque ligne de code, de configuration et de documentation de ce dépôt, quel qu'en soit l'auteur (membre de l'équipe ou agent de code automatisé).
- **Modifier ce contrat** : une pull request approuvée par **deux** membres.

**Règle zéro.** Si un outil peut vérifier une règle, c'est l'outil qui la vérifie en CI, et ce fichier le nomme. Une règle que personne ne peut vérifier est une recommandation, et elle est écrite comme telle.

---

## 1. Invariants d'architecture

Enfreindre l'un d'eux exige un ADR dans `doc/adr/`.

1. **Services.** `gateway`, `identity`, `connector`, `workflow`, `engine` (un seul binaire, trois modes : `api`, `scheduler`, `worker`). Clients : `web` (SPA) et `mobile` (Expo). Outil de build : `mobile-builder`. Prévus plus tard : `ai` (Python) et `notifier`. Chaque nouveau service exige un ADR qui justifie le découpage.
2. **Exposition.** Seuls Traefik et `gateway` sont joignables de l'extérieur. Les clients n'appellent jamais un service directement.
3. **Contrats.** L'API publique est en REST/JSON, décrite **d'abord** dans `server/api/openapi.yaml`. Les appels internes passent par gRPC, avec leurs contrats dans `server/proto/`.
4. **Propriété des données.** Chaque service a son propre schéma PostgreSQL, son rôle et sa `DATABASE_URL`. Les jointures et les clés étrangères entre schémas sont interdites.
5. **Orchestration.** `engine` pilote chaque exécution (run). `connector` est le seul service qui parle aux tiers, et le seul qui lit ou déchiffre les jetons tiers.
6. **Fournisseurs.** Un fournisseur est un module de `connector` : `server/internal/connector/providers/<name>/`. Aucun chargement de plugin à l'exécution (ENG-EXT interdit le chargement dynamique de code tiers).
7. **File de travail.** On n'accède à la file que par l'interface `internal/platform/queue`. L'implémentation actuelle est River (PostgreSQL). Le code du moteur n'importe jamais River directement.
8. **Mise à l'échelle.** Les services sont sans état. Ils passent à l'échelle en ajoutant des réplicas, et la concurrence des workers se règle par configuration.
9. **Environnements d'exécution.** Docker Compose est l'environnement de référence : développement, évaluation et build de l'APK. Les manifestes Kubernetes sont une cible supplémentaire, pas un remplacement.
10. **Redis** ne contient que des caches et des compteurs de limitation de débit. Ce n'est jamais une source de vérité.

## 2. Organisation du dépôt

```
server/                       un seul module Go
  cmd/<service>/              un package main par service
  internal/<service>/         code du service (jamais importé par un autre service)
  internal/platform/          code partagé : apperr, config, crypto, egress, queue, clock, observability, authtoken
  internal/connector/providers/<name>/   un dossier par fournisseur
  proto/<service>/v1/         contrats gRPC
  api/openapi.yaml            contrat de l'API publique
web/                          SPA React
mobile/                       application Expo
  modules/<name>/             modules natifs (Kotlin / Swift), rares et justifiés
packages/api-client/          client TypeScript généré depuis openapi.yaml
deploy/compose/  deploy/k8s/  deploy/observability/
doc/                          ADR, architecture, ce contrat
```

## 3. Outillage

| Outil | Version | Épinglée dans |
|---|---|---|
| Go | 1.27.x | `go.mod` (`toolchain`), `.mise.toml` |
| Node.js | 26 LTS | `.mise.toml`, `package.json` (`engines`) |
| pnpm | 11.x | `package.json` (`packageManager`) |
| TypeScript | 7.x (repli sur 6.x pour `mobile/` seulement si Expo casse ; à consigner dans un ADR) | lockfile |
| PostgreSQL | 18 | manifestes Compose / K8s |
| buf, golangci-lint v2, Biome 2 | dernière version à l'initialisation | `.mise.toml` / lockfile |
| Expo SDK | 58 (gelé, sauf correctifs de sécurité) | `mobile/package.json` |

- Les versions exactes vivent dans les lockfiles. Les mises à jour de dépendances arrivent par des pull requests Renovate groupées chaque semaine.
- **Un seul point d'entrée**, le `Makefile` à la racine :
  - `make dev` lance la stack ;
  - `make check` lance le lint, les tests et la vérification du code généré ;
  - `make test`, `make gen`, `make migrate`, `make apk` font ce que leur nom indique.
- Les réglages d'éditeur viennent de `.editorconfig` : UTF-8, LF, saut de ligne final, 2 espaces (tabulations en Go).

## 4. Langue

- **Anglais** pour les identifiants, les noms de fichiers, les commits, les pull requests, les issues, les messages de log, les commentaires de code et la documentation.
- Les traductions françaises de la documentation sont placées à côté de l'original sous la forme `*.fr.md`, marquées « Traduction » en tête. L'anglais fait référence.
- **Aucun texte affiché à l'utilisateur n'est codé en dur.** Chaque chaîne visible passe par des clés i18n, en anglais et en français (§ 10).

## 5. Workflow Git et environnements

- **Une seule branche longue : `main`**, protégée : pas de push direct, merge en squash uniquement, historique linéaire.
- **Noms de branches** : `<type>/<ticket>-<courte-description>`, par exemple `feat/T26-local-login`.
- **Les commits** suivent Conventional Commits : `type(scope): résumé`. Types : `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`, `perf`. Scopes : `gateway`, `identity`, `connector`, `workflow`, `engine`, `platform`, `proto`, `api`, `web`, `mobile`, `deploy`, `ci`, `doc`.
- **Les pull requests** :
  - sont liées à leur issue (`Closes #N`) ;
  - remplissent la checklist du modèle, qui tient lieu de définition de « fini » ;
  - visent 400 lignes modifiées au plus, code généré exclu (recommandation) ;
  - exigent **une approbation du propriétaire de code** (code owner) de chaque zone touchée (`.github/CODEOWNERS`).
- **Checks obligatoires avant merge** : lint, tests (avec `-race` en Go), build, code généré à jour, test de conformité OpenAPI, scan des dépendances, scan des secrets.
- **Aucune attribution à une IA** dans les commits, les pull requests ou les issues : pas de trailer `Co-Authored-By` lié à un outil, aucune mention d'agent automatisé.
- **Environnements** :
  - chaque merge dans `main` déploie automatiquement en **staging** ;
  - pousser un tag `vX.Y.Z` (versionnage sémantique) déploie **les mêmes images** en **production** ;
  - chaque image est construite **une seule fois par commit**, étiquetée avec le SHA du commit et publiée sur GHCR ;
  - rien n'est jamais construit sur une cible de déploiement.

## 6. Go

### Bibliothèques approuvées

| Besoin | Bibliothèque |
|---|---|
| Serveur HTTP (gateway) | `net/http` (bibliothèque standard) |
| OpenAPI | `oapi-codegen` v2, serveur strict ; `kin-openapi` pour la validation des requêtes et le test de conformité. OpenAPI **3.0.3** tant qu'oapi-codegen ne prend pas entièrement en charge la 3.1 |
| gRPC | `google.golang.org/grpc`, `grpc.health.v1`, `otelgrpc` |
| Base de données | `pgx` v5 + `sqlc` ; migrations avec `goose` |
| File de travail | River (`riverpgxv5`), uniquement derrière `platform/queue` |
| Configuration | `caarlos0/env`, validée au démarrage (échec immédiat) |
| Logs | `log/slog` (JSON) + pont `otelslog` |
| Suivi des erreurs | `sentry-go` pointé vers GlitchTip |
| OIDC / OAuth | `coreos/go-oidc/v3`, `golang.org/x/oauth2` |
| Cryptographie | bibliothèque standard (`crypto/aes`, `crypto/cipher` GCM, `crypto/ed25519`, `crypto/rand`) + `golang.org/x/crypto/argon2`, uniquement via `platform/crypto` |
| Identifiants | UUIDv7 : package standard `uuid` s'il génère des v7, sinon `google/uuid` |
| Tests | `testing`, `google/go-cmp`, `testcontainers-go` |

Toute dépendance absente de ce tableau exige une justification écrite dans la pull request : usage, maintenance, licence, vulnérabilités connues.

### Règles

- `ctx context.Context` est toujours le premier paramètre, et `error` la dernière valeur de retour.
- Les constructeurs sont câblés à la main dans `main.go` ; pas de framework d'injection de dépendances.
- Les interfaces sont déclarées par celui qui les consomme et restent petites (une à trois méthodes). Les doublures de test sont des fakes écrits à la main.
- **Frontières.** `internal/<service>` peut importer `internal/platform`, jamais un autre `internal/<service>`. Les services se parlent par des clients gRPC. Vérifié par `depguard`.
- **Erreurs.**
  - On les enveloppe avec `fmt.Errorf("...: %w", err)`.
  - Les erreurs métier utilisent `apperr.Error{Code, Message, Cause}`.
  - Une seule table de correspondance transforme un code `apperr` en statut gRPC, puis en réponse HTTP `problem+json`.
- **Le temps** vient d'un `platform/clock` injecté. Appeler `time.Now()` directement dans le code métier est interdit.
- **Pas de `panic`** hors démarrage. **Pas d'état global mutable**, sauf les registres remplis au démarrage.
- **Les appels HTTP sortants** passent uniquement par `platform/egress`. `http.DefaultClient`, `http.Get` et appels similaires sont interdits (`forbidigo`).
- Le code généré (sqlc, oapi-codegen, buf) est commité. La CI échoue s'il n'est pas à jour.
- Chaque identifiant exporté de `internal/platform`, et chaque interface de fournisseur et de nœud, a un commentaire de documentation.
- **Outillage.**
  - golangci-lint v2 (`.golangci.yml`) lance `govet`, `staticcheck`, `errcheck`, `gosec`, `errorlint`, `bodyclose`, `noctx`, `sqlclosecheck`, `contextcheck`, `gocritic`, `misspell`, `revive`, `depguard`, `forbidigo`.
  - Le formatage utilise `gofumpt` et `goimports`.
  - `go test -race` tourne en CI.

## 7. API publique (OpenAPI)

- Chaque route est sous `/v1`, avec des noms de ressources au pluriel, en kebab-case : `/v1/workflows/{workflowId}/runs`. `/health`, `/openapi.yaml`, `/docs` et `/about.json` restent hors du préfixe.
- **Ordre de travail** : modifier `openapi.yaml`, lancer `make gen`, implémenter le handler strict, puis le test de conformité passe.
- Les champs JSON sont en **camelCase**. Les dates sont en RFC 3339, en UTC avec `Z`. Les identifiants sont des chaînes UUIDv7.
- Les valeurs d'énumération sont des chaînes snake_case en minuscules (`succeeded`, `needs_reauth`).
- Un champ optionnel sans valeur est **omis**. `null` n'est utilisé que si « vide » a un sens métier.
- **La pagination** se fait par curseur : `?limit=` (20 par défaut, 100 au maximum) et `?cursor=`. Les réponses ont la forme `{ "items": [...], "nextCursor": "..." }`.
- **Les erreurs** suivent la RFC 9457 (`application/problem+json`) avec :
  - un `code` machine stable (`workflow.invalid_reference`), que les clients traduisent ;
  - un tableau `errors[]` pour les erreurs de champ.

  Le `detail` d'une réponse 500 n'est jamais envoyé aux clients.
- Les endpoints `POST` de création acceptent un en-tête `Idempotency-Key`.
- Chaque réponse porte un `X-Request-ID`.
- **`/about.json`** :
  - porte `schema_version` (entier) et `catalog_version` (une empreinte des manifestes), ainsi qu'un `ETag` ;
  - décrit les paramètres des actions et des réactions en **JSON Schema** (sous-ensemble : `type`, `enum`, `format`, `minLength`, `maxLength`, `minimum`, `maximum`, `pattern`), pour que les clients génèrent leurs formulaires.
- **Les clés publiées par les nœuds** (`{{ trigger.subject }}`, `{{ node_2.file_id }}`) sont en **snake_case**.

## 8. Protobuf

- Géré avec `buf` : `buf lint` (règles STANDARD), `buf breaking` contre `main`, `buf generate`.
- Les packages s'appellent `area.<service>.v1`.
- Les dates utilisent `google.protobuf.Timestamp` ; les identifiants sont des `string`.
- Les erreurs utilisent les codes gRPC standard, plus `google.rpc.ErrorInfo` portant le même `code` stable que l'API HTTP.
- Un numéro de champ n'est jamais réutilisé : les champs supprimés sont marqués `reserved`. Un changement incompatible crée un nouveau package `v2` à côté de `v1`.

## 9. Base de données

- **Nommage** : snake_case, noms de tables au pluriel, `idx_<table>_<colonnes>`, contraintes préfixées `uq_`, `fk_`, `ck_`.
- **Clé primaire** : `id uuid`, un UUIDv7 généré par l'application.
- **Horodatage** : `created_at timestamptz NOT NULL DEFAULT now()` ; `updated_at` est renseigné par l'application.
- **Suppressions physiques uniquement**, pas de `deleted_at` (RGPD).
- **Énumérations** : `text` avec une contrainte `CHECK`, jamais un `ENUM` PostgreSQL.
- `jsonb` n'est autorisé que pour la configuration des nœuds et les sorties des étapes.
- **Migrations** :
  - fichiers SQL `goose`, nommés par un **horodatage** ;
  - un `up` **et** un `down` sont tous deux obligatoires ;
  - une migration mergée n'est **jamais modifiée**.
- Les migrations passent par `<service> migrate` : un service Compose ponctuel, et un init container dans Kubernetes. Elles ne s'exécutent jamais au démarrage d'un réplica.
- Les runs terminés sont immuables. Un trigger refuse tout `UPDATE` ou `DELETE` sur un run dans un état terminal. Seul le rôle dédié à la rétention peut purger.

## 10. TypeScript (web et mobile)

- **Gestionnaire de paquets** : workspaces pnpm. Le délai minimal de 24 heures avant d'installer une nouvelle version reste activé (protection de la chaîne d'approvisionnement).
- **Compilateur** : `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`. `any` est interdit.
- **Lint et formatage** : Biome 2, règles d'accessibilité comprises. Ni ESLint ni Prettier.
- **Client d'API** : `openapi-typescript` + `openapi-fetch`, générés dans `packages/api-client`. Personne n'écrit les types de l'API à la main.
- **État serveur** : TanStack Query. **État local** : state et context React ; Zustand seulement pour un besoin réel et écrit.
- **Formulaires** : React Hook Form + Zod pour les formulaires fixes. Les formulaires d'actions et de réactions sont **générés** depuis le JSON Schema de `/about.json`.
- **i18n** : i18next (react-i18next sur le web, i18next sur Expo), avec **les mêmes clés** sur les deux clients. Langues : EN et FR ; la langue de l'appareil ou du navigateur est utilisée, avec repli sur l'anglais. Les clés suivent `screen.element.state`.
- **Affichage des erreurs** : le client traduit le `code` d'erreur de l'API. Il n'affiche jamais à l'utilisateur un message brut du serveur.
- **Dates et nombres** : `Intl` natif.
- **Imports** : alias `@/` ; pas d'export par défaut, sauf là où un framework l'exige.
- Toute nouvelle dépendance exige une justification écrite dans la pull request.

## 11. Web

- React 19.2+, Vite 8, `@vitejs/plugin-react` v6, React Router 8 (mode bibliothèque).
- **Composants** : React Aria Components. **Styles** : CSS Modules ou Tailwind v4, *choisi par le responsable du web et consigné ici*. Les design tokens sont des variables CSS partagées avec le mobile.
- **Builder** : une liste d'étapes, où la condition affiche deux sous-listes. Une vue graphe en lecture seule (`@xyflow/react`) pourra venir plus tard.
- **Sécurité** :
  - CSP stricte servie par le conteneur web ;
  - `dangerouslySetInnerHTML` interdit (Biome) ;
  - aucun jeton dans `localStorage` ;
  - requêtes envoyées avec `credentials: 'include'`.
- **Tests** : Vitest + Testing Library. Bout en bout avec Playwright + `@axe-core/playwright` ; aucune violation axe `serious` ou `critical` n'est tolérée en CI.
- Servi par `nginx-unprivileged`, avec des en-têtes de sécurité et un repli SPA.

## 12. Mobile

- Expo SDK 58, Expo Router.
- Les styles suivent le choix du web : `StyleSheet` avec les tokens partagés, ou NativeWind si le web utilise Tailwind.
- **Les jetons** sont stockés uniquement dans `expo-secure-store`.
- **Connexion** : `expo-auth-session` avec PKCE, retour par App Links (Android) et Universal Links (iOS).
- **Notifications et widgets** : `expo-notifications`, `expo-widgets`.
- **Code natif** : uniquement dans `mobile/modules/<name>` (Expo Modules API, Kotlin et Swift), avec une justification dans la pull request.
- **Adresse du serveur** : saisie au premier lancement, vérifiée avec `/health` et `/about.json`, modifiable dans les réglages. HTTPS est obligatoire, sauf pour localhost et le réseau local en développement.
- **Tests** : Jest (`jest-expo`) + React Native Testing Library ; tests de bout en bout Maestro après le MVP.
- L'APK est construit par le service Compose `mobile-builder` (`expo prebuild`, puis Gradle) et servi par le conteneur web.

## 13. Tests

- Toute logique métier nouvelle ou modifiée est livrée avec ses tests. Une modification de `openapi.yaml` est livrée avec le test de conformité.
- Pas de seuil de couverture global. Une couverture d'**au moins 80 %** est exigée sur les packages critiques : validation des workflows, substitution `{{ }}`, déduplication des événements, `platform/crypto` et `platform/egress`.
- Les tests de dépôt (repository) utilisent un vrai PostgreSQL (`testcontainers-go`).
- Chaque fournisseur est livré avec un **faux serveur** pour les tests. La CI n'appelle jamais un vrai tiers.
- Le test de bout en bout du workflow MVP tourne en CI avec Compose et les faux fournisseurs.
- Chaque test crée ses propres données ; les tests ne partagent jamais une base.

## 14. CI, images et chaîne d'approvisionnement

- Plateforme : GitHub Actions. Les jobs sont déclenchés par les chemins qu'ils couvrent : `server`, `web`, `mobile`, `proto`, `api`, `deploy`.
- **Scans de sécurité** : `govulncheck`, `gosec` (dans golangci-lint), `pnpm audit`, Trivy (images), gitleaks (contenu et historique). Les résultats de sévérité **High** ou plus bloquent le merge.
- **Les résultats acceptés** sont consignés avec leur justification et leurs mesures compensatoires dans `doc/security/accepted-findings.md`.
- **Dockerfiles** :
  - builds multi-étapes ;
  - images Go sur `distroless/static:nonroot` ;
  - utilisateur non root ;
  - un `HEALTHCHECK` (`<service> -healthcheck`) ;
  - aucun secret dans une image.

## 15. Configuration et secrets

- Les noms de variables sont en UPPER_SNAKE_CASE. On utilise les noms standard quand ils existent (`DATABASE_URL`, `OTEL_EXPORTER_OTLP_ENDPOINT`) ; sinon le nom est préfixé par le service (`CONNECTOR_POLL_MIN_INTERVAL`).
- `.env.example` liste **toutes** les variables, chacune avec une description et une valeur d'exemple inoffensive. La CI échoue si le code lit une variable absente du fichier.
- **Les secrets** arrivent dans les conteneurs par l'environnement (Compose) ou par des Secrets Kubernetes. Ils n'apparaissent jamais dans le dépôt, une image ou un log.

## 16. Observabilité

- **Champs de log obligatoires** : `service`, `request_id`, `trace_id`, `span_id` ; plus `user_id`, `run_id` et `node_id` quand c'est pertinent.
- **Jamais journalisés** : mots de passe, jetons (même chiffrés), codes OAuth, cookies, corps des requêtes vers les tiers, adresses e-mail. Un test automatisé recherche ces motifs dans les logs d'un run complet.
- **Niveaux** : `debug` est désactivé en production ; `error` est réservé à ce qui demande une intervention humaine.
- **Les métriques** suivent les conventions sémantiques OpenTelemetry. Les métriques métier sont préfixées `area_` (`area_runs_total`).

## 17. Règles de sécurité

- Le SQL s'écrit uniquement via sqlc. Construire une requête par concaténation de chaînes est interdit.
- Les appels sortants passent uniquement par `platform/egress`. La cryptographie passe uniquement par `platform/crypto`.
- Les jetons tiers ne sont déchiffrés que dans `connector`.
- Les cookies utilisent le préfixe `__Host-` et sont `HttpOnly`, `Secure`, `SameSite=Lax`.
- Toute entrée est validée contre un contrat avant usage : OpenAPI pour HTTP, JSON Schema des nœuds pour les workflows.
- Les services n'acceptent une identité utilisateur que via le jeton interne signé émis par `gateway`.

## 18. Idempotent, modulaire, rien en dur

- Le code propre à un fournisseur n'existe que dans `providers/<name>/`. Une condition comme `if provider == "github"` ailleurs bloque la relecture.
- Chaque handler de la file est idempotent, et chaque tâche porte une clé d'unicité. La livraison est **au moins une fois** (at least once).
- Chaque effet de bord chez un tiers porte la clé d'idempotence `run_id:node_id`. Quand le fournisseur ne peut pas la respecter, la limite est documentée dans le manifeste du fournisseur.
- Délais, intervalles, nombres de réessais et quotas viennent du manifeste, de l'environnement ou de la base, **jamais d'une constante dans le code**.
- Un run référence toujours une version immuable du workflow.

## 19. Ajouter un fournisseur, une action ou une réaction

L'objectif est **un dossier, un manifeste et une ligne d'enregistrement**. Le moteur ne change jamais.

```
server/internal/connector/providers/spotify/
  manifest.yaml        déclarations (ce que le catalogue affiche)
  spotify.go           implémentations Poll / Execute
  fake_test_server.go  fausse API Spotify pour les tests
```

Forme du manifeste, version 1. L'ADR 0015 fait autorité, et cet exemple n'est qu'une illustration :

```yaml
id: spotify
manifest_version: 1
name: { en: Spotify, fr: Spotify }
auth:
  type: oauth2
  authorize_url: https://accounts.spotify.com/authorize
  token_url: https://accounts.spotify.com/api/token
  pkce: true
  scopes: [user-read-currently-playing, playlist-modify-private]
  client_id_env: SPOTIFY_CLIENT_ID
  client_secret_env: SPOTIFY_CLIENT_SECRET
actions:
  - id: track_played_by_artist
    description: { en: "I play a track by an artist", fr: "Je lance un titre d'un artiste" }
    detection: poll            # poll | push | both
    interval: { default: 60s, min: 30s }
    params:                    # JSON Schema
      type: object
      required: [artist_name]
      properties:
        artist_name: { type: string, minLength: 1 }
    outputs: { track_name: string, artist_name: string, track_url: string, played_at: datetime }
reactions:
  - id: add_track_to_playlist
    description: { en: "Add a track to a playlist", fr: "Ajouter un titre à une playlist" }
    side_effect: true
    idempotency: none          # native | none (limite documentée)
    params: { type: object, required: [playlist_id, track_uri], properties: { playlist_id: { type: string }, track_uri: { type: string } } }
    outputs: { snapshot_id: string }
```

Étapes :

1. Créer le dossier et écrire le manifeste.
2. N'implémenter que les handlers qu'il déclare.
3. Écrire le faux serveur et les tests.
4. Ajouter une ligne dans `providers/all.go`.
5. Ajouter les variables du client dans `.env.example`.
6. Vérifier que `/about.json` affiche les nouvelles entrées sans aucune modification des clients.

`HOWTOCONTRIBUTE.md` reprend cette procédure.

## 20. Agents de code automatisés

- Lire ce contrat, puis le fichier de conventions de la zone touchée (`server/`, `web/`, `mobile/`).
- Travailler sur une branche, lancer `make check` avant de proposer une pull request, et ne jamais pousser sur `main`.
- Ne jamais modifier une migration mergée, `openapi.yaml` ou un fichier `.proto` sans le dire explicitement dans la description de la pull request.
- Ne jamais ajouter une dépendance hors des listes approuvées sans justification écrite.
- Mêmes règles que pour tout le monde : aucune attribution à une IA dans les commits, les pull requests ou les issues.

---

## Points ouverts (hors traduction, à trancher en équipe)

Relevés à la relecture du 2026-12-09. Ils ne font pas partie du contrat : une fois tranchés, on corrige les deux versions et on retire cette section.

**Tranchés par le schéma d'architecture finale** ([`architecture/architecture-finale.excalidraw`](architecture/architecture-finale.excalidraw), 2026-12-09) :

1. ~~File de travail~~ : **River dans le schéma `engine` de PostgreSQL**, Redis réservé au cache des sessions et aux compteurs. L'idée Redis + asynq est abandonnée ; l'ADR 0010 doit acter ce choix et ses alternatives.
2. ~~Fournisseurs~~ : **un seul service `connector`** (fournisseurs, OAuth délégué, coffre à jetons, `Poll` / `Execute`, sortie anti-SSRF), pas un microservice par fournisseur.
4. ~~Frontière `workflow` / `engine`~~ : `workflow` = CRUD, versions, validation à l'enregistrement ; `engine-api` = runs, historique, revues en attente ; `engine-scheduler` = hooks dus (`SKIP LOCKED`), appelle `connector.Poll` ; `engine-worker` = une tâche River par étape, appelle `connector.Execute`.

**Répartition décidée le 2026-12-09** : **jerem (R0GW1N) porte `engine`** (api, scheduler, worker) ; **Chezrush porte `connector`** (cœur, fournisseurs, manifestes et leur code : un seul propriétaire par fournisseur).

**Propositions du 2026-12-09, à formaliser (ADR puis modification du contrat approuvée par deux membres)** :

3. **Identité entre services** : tout appel gRPC porte un jeton signé, vérifié par chaque service. Deux sortes de jetons : le **jeton utilisateur** émis par `gateway`, et un **jeton de service** court signé par chaque service (et chaque mode d'`engine`) avec sa propre clé Ed25519 (`sub=engine-worker`). Un intercepteur gRPC compare l'appelant à la liste déclarée par méthode : `connector.Execute` ← `engine-worker` ; `connector.Poll` ← `engine-scheduler` ; `connector.GetCatalog` ← `gateway`, `workflow` ; `connector.IngestWebhook` ← `gateway` ; `engine.RecordEvents` ← `connector`. Pour `Execute`, `connector` vérifie que la connexion demandée appartient au `user_id` transmis. Relève de la défense en profondeur (pas des critères de SEC-AUTH, qui portent sur la connexion des utilisateurs). Modifie le § 17.
11. **Webhooks** : `POST /hooks/{provider}/{hookId}` (`hookId` aléatoire) ; `gateway` ne vérifie rien et transmet en-têtes et corps brut, octet pour octet, à `connector.IngestWebhook` ; `connector` vérifie la signature du fournisseur (HMAC-SHA256 de `X-Hub-Signature-256` pour GitHub, secret propre à chaque hook créé par `Subscribe`, comparaison en temps constant), normalise l'événement selon le manifeste, puis appelle `engine.RecordEvents`, comme pour le polling ; `engine` écrit en une transaction l'événement (`hook_events`, `ON CONFLICT DO NOTHING`), le run et la tâche River ; le 2xx ne repart qu'après cette écriture (GitHub exige une réponse en moins de 10 s et ne relance pas seul une livraison échouée). Ajustements à trancher : la clé de déduplication doit identifier **l'occurrence** (et non seulement « issue + action », qui fusionnerait deux fermetures successives), définie par action dans le manifeste ; le mode `both` (polling en filet de sécurité) coûte du quota, avec un intervalle long ; limite de taille du corps sur `/hooks` ; ajouter la flèche `connector` → `engine` (`RecordEvents`) au schéma.
12. **Contrats `.proto`** : écrits **à deux** (propriétaires d'`engine` et de `connector`) avant de coder : `proto/connector/v1` (`GetCatalog`, `Poll`, `Execute`, `IngestWebhook`, `Subscribe`, `Unsubscribe`) et `proto/engine/v1` (`RecordEvents`). Chacun code ensuite contre un faux de l'autre en mémoire.
13. **Numérotation des ADR** : 0007 à 0010 sont réservés, le contrat cite un 0015 et la proposition d'identité entre services un 0017. Fixer la liste dans `doc/adr/README.md`.
5. **Références absentes** : l'ADR 0015 (manifeste) n'existe pas encore ; les ADR s'arrêtent à 0006.
6. **Conflits avec `CLAUDE.md`** : langue de la documentation (anglais ici, français dans `CLAUDE.md`) ; nom des branches (`T26`, identifiant de tâche, contre numéro d'issue) ; « aucune attribution à une IA », à concilier avec la section « Usage de l'IA » du README exigée par la charte IONIS.
7. **Règle zéro** : plusieurs règles ne nomment pas l'outil qui les vérifie (variables de `.env.example`, recherche de secrets dans les logs, interdiction de `if provider == ...`).
8. **Périmètre MVP / Final** : marquer les règles exigées dès le MVP (lint, tests, build, conformité OpenAPI, gitleaks) et celles qui arrivent au Final (staging et production, Trivy, Renovate, GlitchTip, Maestro, iOS…).
9. **Exemple Spotify** : `user-read-recently-played` est plus fiable que `user-read-currently-playing` pour l'action « j'ai écouté un titre de tel artiste » avec un polling toutes les 60 s.
10. **Service `ai` en Python** : AI-PROMPT et AI-REVIEW n'appellent aucun modèle ; le besoin d'un service Python reste à justifier.
