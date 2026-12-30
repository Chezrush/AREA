> **Traduction** de `CODE_CONTRACT.md` (version 1.5.1). En cas d'écart, la version anglaise fait foi.

# AREA — Contrat de code

- **Version** : 1.5.1 — 2026-12-28 (prompts versionnés dans `prompts/`)
- **Statut** : accepté par l'équipe (décisions consignées le 2026-12-09)
- **Référence** : `docs/en/CODE_CONTRACT.md` (anglais). Ce fichier en est la traduction.
- **Portée** : chaque ligne de code, de configuration et de documentation du dépôt, quel qu'en soit l'auteur (membre de l'équipe ou agent de code automatisé).
- **Modifier ce contrat** : une pull request approuvée par **deux** membres.

**Règle zéro.** Si un outil peut vérifier une règle, l'outil la vérifie en CI, et ce fichier dit lequel. Une règle que personne ne peut vérifier est une recommandation, et elle est écrite comme telle.

---

## 1. Invariants d'architecture

En casser un exige un ADR dans `docs/en/adr/`.

1. **Services.** `gateway`, `identity`, `connector`, `workflow`, `engine` (un binaire, trois modes : `api`, `scheduler`, `worker`). Clients : `web` (SPA), `mobile` (Expo) et `back-office` (une SPA séparée pour l'équipe, à sa propre adresse : ADR 0018). Outil de build : `mobile-builder`. Prévus plus tard : `ai` (Python) et `notifier`. Tout nouveau service exige un ADR qui justifie le découpage.
2. **Exposition.** Seuls Traefik et `gateway` sont joignables de l'extérieur. Les clients n'appellent jamais un service directement.
3. **Contrats.** L'API publique est en REST/JSON, décrite **d'abord** dans `server/api/openapi.yaml`. Les appels internes passent par gRPC, avec les contrats dans `server/proto/`.
4. **Propriété des données.** Chaque service a son schéma PostgreSQL, son rôle et sa variable d'URL de base (`<SERVICE>_DATABASE_URL`, § 15). Les jointures et clés étrangères entre schémas sont interdites.
5. **Orchestration.** `engine` pilote chaque run. `connector` est le seul service qui parle aux Services tiers, et le seul qui lit ou déchiffre leurs jetons. `identity` parle aux fournisseurs de connexion, pour connecter un utilisateur et rien d'autre (ADR 0027).
6. **Fournisseurs.** Un fournisseur de Service est un module de `connector` : `server/internal/connector/providers/<nom>/`. Un fournisseur de connexion (OIDC) est un paquet de la bibliothèque d'identité : `authkit/providers/<nom>/`. Aucun plugin n'est chargé à l'exécution (ENG-EXT interdit le chargement dynamique de code tiers).
7. **File de travail.** On n'y accède que par l'interface `internal/platform/queue`. L'implémentation actuelle est River (PostgreSQL). Le code d'`engine` n'importe jamais River directement.
8. **Mise à l'échelle.** Les services sont sans état. On les fait grandir en ajoutant des répliques, et le nombre de workers se règle par configuration.
9. **Environnements d'exécution.** Docker Compose est la référence : développement, évaluation et build de l'APK. Les manifestes Kubernetes sont une cible en plus, pas un remplacement.
10. **Redis** ne contient que des caches et des compteurs de limitation de débit. Il n'est jamais une source de vérité.

## 2. Organisation du dépôt

```
server/                       module Go des services (Makefile, .golangci.yml, Dockerfile y vivent)
  cmd/<service>/              un paquet main par service, avec son propre .env.example
  internal/<service>/         code du service (jamais importé par un autre service)
  internal/platform/          code partagé : apperr, clock, config, crypto, egress, queue, authtoken,
                              logging, telemetry, errortracking, grpcx, requestid, template
  internal/connector/providers/<nom>/   un dossier par fournisseur
  proto/area/<service>/v1/    contrats gRPC
  api/openapi.yaml            contrat de l'API publique
authkit/                      bibliothèque d'identité, un module Go séparé (ADR 0027)
  principal/  access/         appelant, rôles de plateforme, permissions : tout service, sans base
  providers/<nom>/            un dossier par fournisseur de connexion
prompts/<nom>/<version>.yaml  instructions envoyées à un modèle ; une version fusionnée ne change jamais
web/                          SPA React
back-office/                  SPA React de l'équipe support et exploitation (ADR 0018)
mobile/                       application Expo
  modules/<nom>/              modules natifs (Kotlin / Swift), rares et justifiés
packages/api-client/          client TypeScript généré depuis openapi.yaml
packages/ui-tokens/           jetons de design, source unique de tous les clients (ADR 0019)
packages/ui/                  AREA UI, la bibliothèque de composants du web et du back-office, avec Storybook
compose.yaml  compose.prod.yaml  Makefile  .env.example    à la racine du dépôt
deploy/traefik/  deploy/ssh/  deploy/k8s/  deploy/observability/
docs/en/                      documentation en anglais, la référence : ADR, architecture, ce contrat
docs/fr/                      traduction française, mêmes chemins et mêmes noms de fichiers que docs/en/
design/design-system/passation/   passation du design : jetons, écrans, composants, textes
```

## 3. Outillage

| Outil | Version | Figée dans |
|---|---|---|
| Go | 1.27.x | `go.mod` (`toolchain`), `.mise.toml` |
| Node.js | 26 LTS | `.mise.toml`, `package.json` (`engines`) |
| pnpm | 12.x | `package.json` (`packageManager`) |
| TypeScript | 7.x (repli sur 6.x pour `mobile/` seulement si Expo casse ; à consigner dans un ADR) | lockfile |
| PostgreSQL | 18 | manifestes Compose / K8s |
| buf, golangci-lint v2, Biome 2 | dernière version au démarrage | `.mise.toml` / lockfile |
| Expo SDK | 58 (figé, sauf correctif de sécurité) | `mobile/package.json` |

- Les versions exactes vivent dans les lockfiles. Les mises à jour arrivent par des PR Renovate hebdomadaires, regroupées.
- **Un seul point d'entrée**, le `Makefile` racine, qui délègue les cibles du serveur à `server/Makefile` :
  - `make dev` lance la stack ;
  - `make check` lance le lint, les tests et la vérification du code généré ;
  - `make test`, `make gen`, `make migrate` et `make apk` font ce que leur nom indique.
- Les réglages d'éditeur viennent de `.editorconfig` : UTF-8, LF, ligne finale, 2 espaces (tabulations en Go).

## 4. Langue

- **Anglais** pour les identifiants, les noms de fichiers, les commits, les pull requests, les tickets, les messages de log, les commentaires et la documentation.
- La documentation vit dans `docs/en/` (la référence) et `docs/fr/` (sa traduction française), avec les mêmes chemins et les mêmes noms de fichiers dans les deux arbres. Une pull request qui change une page anglaise met à jour sa page française dans la même pull request, et chaque page française porte la mention « Traduction » en tête. Un fichier qui n'est pas du texte (code de spike, résultats de benchmark, images) n'existe qu'une fois, sous `docs/en/`, et les pages françaises y renvoient.
- **Aucun texte visible par l'utilisateur n'est écrit en dur.** Tout passe par des clés i18n, en anglais et en français (§ 10).
- Le nouveau code, les commits, les tickets et les documents sont écrits en anglais. Ce qui a été écrit avant le 2026-12-10 peut encore être en français ; il est traduit après le MVP.
- Un commentaire explique **pourquoi**, jamais **ce que** fait la ligne suivante. Un commentaire qui paraphrase le code est supprimé en relecture. Règles propres à chaque langage : § 6 (Go) et § 10 (TypeScript).

## 5. Git et environnements

- **Une seule branche permanente : `main`**, protégée : pas de push direct, squash merge uniquement, historique linéaire.
- **Branches** : `<type>/<ticket>-<description-courte>`, par exemple `feat/T26-local-login`.
- **Commits** au format Conventional Commits : `type(scope): résumé`, sur une seule ligne (`git commit -m "…"`), sans corps ni pied de message ; ce qui a été fait et pourquoi s'écrit dans la description de la pull request. Le scope est omis quand le changement touche plusieurs zones. Types : `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`, `perf`. Scopes : `gateway`, `identity`, `connector`, `workflow`, `engine`, `platform`, `authkit`, `proto`, `api`, `web`, `mobile`, `deploy`, `ci`, `doc`.
- **Pull requests** :
  - liées à leur ticket (`Closes #N`) ;
  - avec la checklist du modèle remplie (c'est la définition de « fini ») ;
  - de 400 lignes modifiées au plus, hors code généré (recommandation) ;
  - avec **une approbation du propriétaire** de chaque zone touchée (`.github/CODEOWNERS`).
- **Checks obligatoires avant fusion** : deux jobs.
  - `CI gate`, un job unique qui échoue si l'un de ceux-ci échoue : lint, tests (avec `-race` pour Go), build, code généré à jour, test de conformité OpenAPI, analyse des dépendances, analyse des secrets ;
  - `Changelog updated`, qui échoue quand une pull request modifie du code sans toucher à `CHANGELOG.md`. Le label `skip-changelog` en dispense une pull request, et il est limité aux fichiers de documentation et d'outillage.

  Les noms de jobs font partie de ce contrat et ne changent pas sans amendement.
- **Aucune mention de l'IA** dans les commits, les pull requests ou les tickets : ni ligne `Co-Authored-By` liée à un outil, ni mention d'agent automatisé.
- **Environnements** :
  - chaque fusion dans `main` est déployée automatiquement en **staging** ;
  - pousser un tag `vX.Y.Z` (versionnage sémantique) ajoute une étiquette de version aux images déjà construites pour ce commit et déploie **les mêmes images** en **production** : il ne reconstruit jamais ;
  - chaque image est construite **une seule fois par commit**, étiquetée avec le SHA complet du commit et publiée sur GHCR, uniquement depuis `main` et depuis les tags `vX.Y.Z`, jamais depuis une pull request ;
  - le déploiement passe par SSH depuis GitHub Actions, avec des secrets stockés dans les environnements GitHub `staging` et `production` ;
  - rien n'est jamais construit sur une cible de déploiement.
- **Versions publiées** : tags `vMAJEUR.MINEUR.CORRECTIF` ; avant la 1.0.0, le numéro MINEUR porte les jalons (`v0.1.0` = MVP, `v1.0.0` = produit final). Une release est créée depuis la section correspondante de `CHANGELOG.md`.

## 6. Go

### Bibliothèques autorisées

| Besoin | Bibliothèque |
|---|---|
| Serveur HTTP (gateway) | `net/http` (bibliothèque standard) |
| OpenAPI | `oapi-codegen` v2, mode strict server ; `kin-openapi` pour la validation des requêtes et le test de conformité. OpenAPI **3.0.3** tant qu'oapi-codegen ne gère pas complètement la 3.1 |
| Documentation d'API | **Scalar** sur `GET /docs`, chargé depuis jsDelivr en **version figée avec un hash d'intégrité (SRI)** (ADR 0012) ; le contrat brut est embarqué (`go:embed`) et servi sur `GET /openapi.yaml` |
| gRPC | `google.golang.org/grpc`, `grpc.health.v1`, `otelgrpc` |
| Base de données | `pgx` v5 + `sqlc` ; migrations avec `goose` |
| File de travail | River (`riverpgxv5`), uniquement derrière `platform/queue` |
| Configuration | `caarlos0/env`, validée au démarrage (arrêt immédiat en cas d'erreur) |
| Logs | `log/slog` (JSON) + pont `otelslog` |
| Suivi des erreurs | `sentry-go`, pointé vers GlitchTip |
| OIDC / OAuth | `coreos/go-oidc/v3`, `golang.org/x/oauth2` |
| Cryptographie | bibliothèque standard (`crypto/aes`, `crypto/cipher` en GCM, `crypto/ed25519`, `crypto/rand`) + `golang.org/x/crypto/argon2`, uniquement via `platform/crypto` |
| Second facteur | `pquerna/otp` (TOTP), `go-webauthn/webauthn` (passkeys), uniquement dans `authkit/secondfactor` |
| Identifiants | UUIDv7 : paquet standard `uuid` s'il sait générer des v7, sinon `google/uuid` |
| Tests | `testing`, `google/go-cmp`, `testcontainers-go` |

Toute dépendance absente de ce tableau doit être justifiée par écrit dans la pull request : usage, maintenance, licence, vulnérabilités connues.

Les deux bibliothèques du second facteur, vérifiées le 2026-12-27 (ADR 0027) :

| Bibliothèque | Usage | Maintenance | Licence | Vulnérabilités connues |
|---|---|---|---|---|
| `pquerna/otp` | secrets TOTP et vérification des codes (RFC 6238) | v1.5.0 ; peu de changements, dernier push en août 2025 | Apache-2.0 | aucune sur osv.dev |
| `go-webauthn/webauthn` | vérification des enregistrements et assertions WebAuthn | v0.18.2 de septembre 2026, active ; encore en 0.x, une version mineure peut casser l'API | BSD-3-Clause | aucune sur osv.dev |

### Règles

- `ctx context.Context` est toujours le premier paramètre, et `error` toujours la dernière valeur de retour.
- Les constructeurs sont assemblés à la main dans `main.go`, sans framework d'injection de dépendances.
- Les interfaces sont déclarées par le code qui les consomme et restent petites (une à trois méthodes). Les doublures de test sont des faux objets écrits à la main.
- **Frontières.** `internal/<service>` peut importer `internal/platform`, jamais un autre `internal/<service>`. Les services se parlent par des clients gRPC. Vérifié par `depguard`.
- **Bibliothèque d'identité.** `authkit/` n'importe rien de `server/`. `identity` l'importe en entier ; `gateway`, `workflow`, `engine` et `connector` n'importent que `authkit/principal` et `authkit/access`. Elle reçoit le stockage, le hachage des mots de passe, l'aléatoire, le chiffrement, l'horloge, le HTTP sortant et l'e-mail par de petites interfaces que le serveur implémente. Le `go.mod` séparé impose la première règle, `depguard` la seconde.
- **Erreurs.**
  - On les enveloppe avec `fmt.Errorf("...: %w", err)`.
  - Les erreurs métier utilisent `apperr.Error{Code, Message, Cause}`.
  - Une seule table de correspondance transforme un code `apperr` en statut gRPC, puis en réponse HTTP `problem+json`.
- **Le temps** vient d'un `platform/clock` injecté. Appeler `time.Now()`, `time.Since` ou `time.Until` est interdit (`forbidigo`), hors de `platform/clock`, des mesures de latence listées dans `server/.golangci.yml` et des tests.
- **Pas de `panic`** en dehors du démarrage. **Pas d'état global modifiable**, sauf les registres remplis au démarrage.
- **Les appels HTTP sortants** passent uniquement par `platform/egress`. `http.DefaultClient`, `http.Get` et les appels du même genre sont interdits (`forbidigo`). La sonde locale du `-healthcheck` utilise son propre `http.Client` avec un délai maximal et reste la seule exception.
- Le code généré (sqlc, oapi-codegen, buf) est commité. La CI échoue s'il n'est pas à jour.
- **Commentaires de documentation.** Tout identifiant exporté a un commentaire de documentation, et tout paquet a un commentaire de paquet (`revive` : `exported`, `package-comments`). Dans le corps d'une fonction, un commentaire n'est permis que pour une raison non évidente ; il ne répète jamais le code.
- **Outillage.**
  - golangci-lint v2 lance les linters listés dans `server/.golangci.yml` et `authkit/.golangci.yml`, dont `govet`, `staticcheck`, `errcheck`, `gosec`, `errorlint`, `bodyclose`, `noctx`, `sqlclosecheck`, `contextcheck`, `gocritic`, `misspell`, `revive`, `depguard`, `forbidigo` et `wrapcheck`. `depguard` porte aussi les couches de `app`, `grpcapi` et des fournisseurs (`server/CONVENTIONS.md`) ; les autres paquets d'`engine` ne sont pas découpés en couches et n'ont pas cette règle.
  - Les linters de taille et de complexité ne sont pas encore activés : le code doit d'abord être refactorisé.
  - Une exception s'écrit sur sa ligne, sous la forme `//nolint:<linter> // raison`, ou dans les `exclusions` du fichier avec sa raison.
  - Le formatage utilise `gofumpt` et `goimports`.
  - `go test -race` tourne en CI.

## 7. API publique (OpenAPI)

- Toutes les routes sont sous `/v1`, avec des noms de ressources au pluriel en kebab-case : `/v1/workflows/{workflowId}/runs`. `/health`, `/openapi.yaml`, `/docs` et `/about.json` restent hors préfixe.
- Traefik expose la gateway sous `/api` et retire ce préfixe : les adresses publiques sont `/api/v1/...`, `/api/docs`, `/api/openapi.yaml`. L'entrée `servers` de l'OpenAPI vaut `/api`.
- **Ordre de travail** : modifier `openapi.yaml`, lancer `make gen`, implémenter le handler strict, puis le test de conformité passe.
- Les champs JSON sont en **camelCase**. Les dates sont en RFC 3339, en UTC avec `Z`. Les identifiants sont des UUIDv7 en chaîne.
- Les valeurs d'énumération sont des chaînes en snake_case minuscules (`succeeded`, `needs_reauth`).
- Un champ optionnel sans valeur est **omis**. `null` n'est utilisé que si « vide » a un sens métier.
- **La pagination** se fait par curseur : `?limit=` (20 par défaut, 100 au maximum) et `?cursor=`. Les réponses ont la forme `{ "items": [...], "nextCursor": "..." }`.
- **Les erreurs** suivent la RFC 9457 (`application/problem+json`) avec :
  - un `code` machine stable (`workflow.invalid_reference`), que les clients traduisent ;
  - un tableau `errors[]` pour les erreurs liées aux champs.

  Le `detail` d'une réponse 500 n'est jamais envoyé aux clients.
- Les `POST` de création acceptent un en-tête `Idempotency-Key`.
- Chaque réponse porte un en-tête `X-Request-ID`.
- **`/about.json`** :
  - porte un `schema_version` (entier) et un `catalog_version` (empreinte des manifestes), ainsi qu'un `ETag` ;
  - décrit les paramètres des actions et réactions en **JSON Schema** (sous-ensemble : `type`, `enum`, `format`, `minLength`, `maxLength`, `minimum`, `maximum`, `pattern`), pour que les clients génèrent leurs formulaires.
- **Les clés publiées par les nœuds** (`{{ trigger.subject }}`, `{{ node_2.file_id }}`) sont en **snake_case**.

## 8. Protobuf

- Géré avec `buf` : `buf lint` (règles STANDARD), `buf breaking` comparé à `main`, `buf generate`.
- Les paquets s'appellent `area.<service>.v1`.
- Les dates utilisent `google.protobuf.Timestamp` ; les identifiants sont des `string`.
- Les erreurs utilisent les codes gRPC standards, plus un `google.rpc.ErrorInfo` qui porte le même `code` stable que l'API HTTP.
- Un numéro de champ n'est jamais réutilisé : un champ supprimé est marqué `reserved`. Un changement cassant crée un nouveau paquet `v2` à côté du `v1`.

## 9. Base de données

- **Nommage** : snake_case, tables au pluriel, `idx_<table>_<colonnes>`, contraintes préfixées `uq_`, `fk_`, `ck_`.
- **Clé primaire** : `id uuid`, un UUIDv7 généré par l'application.
- **Dates** : `created_at timestamptz NOT NULL DEFAULT now()` ; `updated_at` est mis à jour par l'application.
- **Suppression réelle uniquement**, pas de `deleted_at` (RGPD).
- **Énumérations** : `text` avec une contrainte `CHECK`, jamais un type `ENUM` PostgreSQL.
- `jsonb` n'est autorisé que pour la configuration des nœuds et les résultats des étapes.
- **Migrations** :
  - fichiers SQL `goose`, nommés par **horodatage** ;
  - un `up` **et** un `down` sont tous deux obligatoires ;
  - une migration fusionnée n'est **jamais modifiée**.
- Les migrations se lancent par `<service> migrate` : un service ponctuel dans Compose, et un init container dans Kubernetes. Jamais au démarrage d'une réplique.
- Les runs terminés sont immuables. Un trigger refuse tout `UPDATE` ou `DELETE` d'un run dans un état final. Seul le rôle dédié à la rétention peut purger.

## 10. TypeScript (web et mobile)

- **Gestionnaire de paquets** : workspaces pnpm 12. `minimumReleaseAge` est fixé explicitement à `1440` (24 h) dans `pnpm-workspace.yaml` ; une valeur explicite le rend aussi strict (pnpm.io/settings/dependency-resolution). Seul un correctif de sécurité urgent justifie `minimumReleaseAgeExclude`, et la pull request le dit.
- **Commentaires de documentation.** Toute fonction, tout hook, tout composant et tout type exporté a un commentaire TSDoc (`/** ... */`). Dans un corps de fonction, un commentaire n'est permis que pour une raison non évidente ; il ne répète jamais le code.
- **Compilateur** : `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`. `any` est interdit.
- **Lint et formatage** : Biome 2, avec ses règles d'accessibilité. Ni ESLint ni Prettier.
- **Client API** : `openapi-typescript` + `openapi-fetch`, généré dans `packages/api-client`. Personne n'écrit les types de l'API à la main.
- **Données du serveur** : TanStack Query. **État local** : état et contexte React ; Zustand seulement pour un besoin réel, écrit.
- **Formulaires** : React Hook Form + Zod pour les formulaires fixes. Les formulaires des actions et réactions sont **générés** depuis le JSON Schema de `/about.json`.
- **i18n** : i18next (react-i18next sur le web, i18next sur Expo), avec **les mêmes clés** sur les deux clients. Langues : anglais et français ; on suit la langue de l'appareil ou du navigateur, avec repli sur l'anglais. Les clés suivent `écran.élément.état`.
- **Affichage des erreurs** : le client traduit le `code` d'erreur de l'API. Il n'affiche jamais un message brut du serveur.
- **Dates et nombres** : `Intl` natif.
- **Imports** : alias `@/` ; pas d'export par défaut, sauf là où un framework l'exige.
- Toute nouvelle dépendance doit être justifiée par écrit dans la pull request.

## 11. Web

- React 19.2+, Vite 8, `@vitejs/plugin-react` v6, React Router 8 (mode bibliothèque).
- **Composants** : React Aria Components. Les composants partagés vivent dans `packages/ui` (`@area/ui`) et reprennent les noms et les props de l'inventaire de la passation (ADR 0019).
- **Styles** : Tailwind CSS v4 avec `tailwind-variants`. Les couleurs, espacements, rayons, tailles de texte et ombres viennent de `packages/ui-tokens`, jamais d'une valeur écrite en dur. `web/` n'a plus de CSS Module ; on n'en ajoute pas.
- **Builder** : un flux vertical guidé. Le déclencheur vient en premier, les réactions suivent l'une sous l'autre, et la condition est une étape qui ouvre deux branches verticales (oui et sinon) qui ne se rejoignent jamais, chacune finie par un « Fin » explicite. Pas de canevas libre, de zoom ni de déplacement. Une vue graphique en lecture seule (`@xyflow/react`) pourra venir plus tard.
- **Back-office** (ADR 0018) : une seconde SPA construite avec la même pile et les mêmes composants que `web`. Elle a son propre conteneur, sa propre adresse, sa propre politique de sécurité de contenu et sa propre cible de redirection dans la liste qu'`identity` accepte, et elle n'apparaît nulle part dans l'application web.
- **Sécurité** :
  - CSP stricte servie par le conteneur web ;
  - `dangerouslySetInnerHTML` interdit (Biome) ;
  - aucun jeton dans `localStorage` ;
  - requêtes envoyées avec `credentials: 'include'`.
- **Tests** : Vitest + Testing Library. Tests de bout en bout avec Playwright + `@axe-core/playwright` ; aucune violation axe `serious` ou `critical` n'est tolérée en CI.
- Servi par `nginx-unprivileged`, avec des en-têtes de sécurité et un repli SPA.

## 12. Mobile

- Expo SDK 58, Expo Router.
- Style : les jetons de `packages/ui-tokens`, avec `StyleSheet`. NativeWind le remplace dès qu'un essai montre qu'une version qui prend en charge Tailwind v4 fonctionne sur Expo SDK 58 (ADR 0019). Les composants web ne sont pas réutilisés.
- **Les jetons** sont stockés uniquement dans `expo-secure-store`.
- **Connexion** : `expo-auth-session` avec PKCE, retour par App Links (Android) et Universal Links (iOS).
- **Notifications et widgets** : `expo-notifications`, `expo-widgets`.
- **Code natif** : uniquement dans `mobile/modules/<nom>` (Expo Modules API, en Kotlin et Swift), avec une justification dans la pull request.
- **Adresse du serveur** : saisie au premier lancement, vérifiée avec `/health` et `/about.json`, modifiable dans les réglages. HTTPS obligatoire, sauf localhost et réseau local en développement.
- **Tests** : Jest (`jest-expo`) + React Native Testing Library ; tests de bout en bout Maestro après le MVP.
- L'APK est construit par le service Compose `mobile-builder` (`expo prebuild`, puis Gradle) et servi par le conteneur web.

## 13. Tests

- Toute logique métier nouvelle ou modifiée arrive avec ses tests. Un changement de `openapi.yaml` arrive avec le test de conformité.
- Pas de seuil de couverture global. Une couverture d'**au moins 80 %** est exigée sur les paquets critiques : validation des workflows, substitution des `{{ }}`, déduplication des événements, `platform/crypto` et `platform/egress`.
- Les tests des dépôts de données utilisent un vrai PostgreSQL (`testcontainers-go`).
- Chaque fournisseur fournit un **faux serveur** pour les tests. La CI n'appelle jamais un vrai service tiers.
- Le test de bout en bout du workflow du MVP tourne en CI, avec les faux fournisseurs (`server/internal/e2e`). Il démarre les vrais services dans un seul processus plutôt que par Compose : `platform/egress` refuse toute adresse privée, donc un fournisseur simulé dans Compose serait injoignable sans affaiblir cette protection.
- Chaque test crée ses propres données ; les tests ne partagent jamais une base.

## 14. CI, images et chaîne d'approvisionnement

- Plateforme : GitHub Actions. Un seul workflow tourne sur chaque pull request ; il détecte lesquels de `server`, `web`, `mobile`, `proto`, `api`, `deploy`, `authkit` ont changé et saute les jobs inutiles (un job sauté compte comme réussi ; un workflow écarté par un filtre de chemins laisserait le check obligatoire en attente pour toujours).
- **Scans de sécurité** : `govulncheck`, `gosec` (dans golangci-lint), `pnpm audit`, Trivy (images), gitleaks (contenu et historique). Les résultats de sévérité **High** ou plus bloquent la fusion.
- **Les vulnérabilités acceptées** sont consignées, avec leur justification et les mesures compensatoires, dans `docs/en/security/accepted-findings.md`.
- **Dockerfiles** :
  - builds multi-étapes ;
  - images Go basées sur `distroless/static:nonroot` ;
  - utilisateur non root ;
  - un `HEALTHCHECK` qui lance `/service -healthcheck` (chaque image nomme son binaire `service`) ;
  - aucun secret dans aucune image.

## 15. Configuration et secrets

- Les noms de variables sont en MAJUSCULES_SNAKE_CASE. On utilise les noms standards quand ils existent et qu'une bibliothèque les lit elle-même (`OTEL_EXPORTER_OTLP_ENDPOINT`) ; toute autre variable est préfixée par son service (`GATEWAY_HTTP_ADDR`, `ENGINE_DATABASE_URL`, `CONNECTOR_POLL_MIN_INTERVAL`).
- Chaque service a son propre `server/cmd/<service>/.env.example`, et le `.env.example` racine couvre Compose et les variables partagées. Chaque variable a une description et une valeur sans danger. La CI échoue si le code lit une variable qu'aucun de ces fichiers ne liste.
- **Les secrets** arrivent dans les conteneurs par l'environnement (Compose) ou par les Secrets Kubernetes. Ils n'apparaissent jamais dans le dépôt, une image ou un log.

## 16. Observabilité

- **Champs de log obligatoires** : `service`, `request_id`, `trace_id`, `span_id` ; plus `user_id`, `run_id` et `node_id` quand c'est pertinent.
- **Jamais dans les logs** : mots de passe, jetons (même chiffrés), codes OAuth, cookies, corps des requêtes vers les tiers, adresses e-mail. Un test automatique cherche ces motifs dans les logs d'un run complet.
- **Niveaux** : `debug` est désactivé en production ; `error` est réservé à ce qui demande une action humaine.
- **Les métriques** suivent les conventions sémantiques d'OpenTelemetry. Les métriques métier sont préfixées `area_` (`area_runs_total`).

## 17. Règles de sécurité

- Le SQL s'écrit uniquement via sqlc. Construire une requête en concaténant des chaînes est interdit.
- Les appels sortants passent uniquement par `platform/egress`. La cryptographie passe uniquement par `platform/crypto` ; `authkit/` l'atteint par ses interfaces. La seule exception concerne les vérifications de codes et de signatures faites dans `pquerna/otp` et `go-webauthn/webauthn` (§ 6).
- Les jetons tiers ne sont déchiffrés qu'à l'intérieur de `connector`.
- Les cookies utilisent le préfixe `__Host-` et sont `HttpOnly`, `Secure`, `SameSite=Lax`.
- Toute entrée est validée contre un contrat avant d'être utilisée : l'OpenAPI pour le HTTP, les JSON Schemas des nœuds pour les workflows.
- Les services n'acceptent l'identité d'un utilisateur et ses rôles de plateforme que depuis le jeton interne signé émis par `gateway`, jamais depuis un champ de la requête. `authkit/access` dit ce qu'un rôle permet. Les rôles de plateforme et les rôles d'équipe sont deux types différents (ADR 0027).

## 18. Idempotent, modulaire, rien de codé en dur

- Le code propre à un fournisseur n'existe que dans `providers/<nom>/`, dans `connector` pour un Service et dans `authkit` pour la connexion. Une condition comme `if provider == "github"` ailleurs bloque la revue.
- Chaque gestionnaire de tâche est idempotent, et chaque tâche porte une clé d'unicité. La livraison se fait **au moins une fois**.
- Chaque effet chez un tiers porte la clé d'idempotence `run_id:node_id`. Si le fournisseur ne sait pas l'honorer, la limite est documentée dans son manifeste.
- Les délais, intervalles, nombres de réessais et quotas viennent du manifeste, de l'environnement ou de la base, **jamais d'une constante dans le code**.
- Un run référence toujours une version immuable du workflow.

## 19. Ajouter un fournisseur, une action ou une réaction

L'objectif est **un dossier, un manifeste et une ligne d'enregistrement**. Le moteur ne change jamais.

```
server/internal/connector/providers/spotify/
  manifest.yaml        déclarations (ce qu'affiche le catalogue)
  spotify.go           implémentations de Poll / Execute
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
        artist_name: { type: string, label: { en: Artist, fr: Artiste }, minLength: 1 }
    outputs: { track_name: string, artist_name: string, track_url: string, played_at: datetime }
reactions:
  - id: add_track_to_playlist
    description: { en: "Add a track to a playlist", fr: "Ajouter un titre à une playlist" }
    side_effect: true
    idempotency: none          # native | none (limite documentée)
    params:
      type: object
      required: [playlist_id, track_uri]
      properties:
        playlist_id: { type: string, label: { en: Playlist, fr: Playlist } }
        track_uri: { type: string, label: { en: Track, fr: Titre } }
    outputs: { snapshot_id: string }
```

Étapes :

1. Créer le dossier et écrire le manifeste.
2. N'implémenter que les gestionnaires qu'il déclare.
3. Écrire le faux serveur et les tests.
4. Ajouter une ligne dans `providers/all.go`.
5. Ajouter les variables du client OAuth dans `.env.example`.
6. Vérifier que `/about.json` affiche les nouvelles entrées sans aucun changement côté clients.

`HOWTOCONTRIBUTE.md` reprend cette procédure.

## 20. Agents de code automatisés

- Lire ce contrat, puis le fichier de conventions de la zone concernée (`server/`, `web/`, `mobile/`).
- Travailler sur une branche, lancer `make check` avant de proposer une pull request, et ne jamais pousser sur `main`.
- Ne jamais modifier une migration fusionnée, `openapi.yaml` ou un fichier `.proto` sans le dire explicitement dans la description de la pull request.
- Ne jamais ajouter une dépendance hors des listes autorisées sans la justification écrite.
- Mêmes règles que tout le monde : aucune mention de l'IA dans les commits, les pull requests ou les tickets.
