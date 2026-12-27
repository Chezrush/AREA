> **Traduction** de [`ci.md`](../en/ci.md). En cas d'écart, la version anglaise fait foi.

# Intégration continue

`.github/workflows/ci.yml` s'exécute sur chaque pull request et sur chaque push sur `main` (contrat de
code, section 14). Il ne s'exécute que dans `Chezrush/AREA` : ses jobs sont ignorés dans le miroir
Epitech. `mirror.yml` est le miroir lui-même, pas une vérification.

## Jobs

Le workflow n'a pas de filtre de chemins. Son premier job détecte les zones modifiées, et les autres
sont ignorés quand ils ne s'appliquent pas. Un push sur `main` compte toutes les zones comme modifiées.

| Vérification | S'exécute quand | Ce qu'elle fait |
| --- | --- | --- |
| `Detect changed areas` | toujours | Lance les tests de `.github/scripts`, puis détecte les zones |
| `Lint (golangci-lint, <module>)` | serveur | golangci-lint sur `server/` et `authkit/`, un job chacun avec le `.golangci.yml` du module, gosec compris |
| `Tests (-race, <module>)` | serveur | `go vet`, `go test -race` de `server/` et `authkit/`, test de conformité OpenAPI compris |
| `Code généré à jour` | serveur | Régénère depuis OpenAPI, proto et SQL ; échoue si le résultat diffère de ce qui est commité |
| `Protobuf (buf lint, buf breaking)` | serveur | `buf lint`, et `buf breaking` par rapport à la branche de base |
| `Vulnérabilités (govulncheck, <module>)` | serveur | govulncheck sur `server/` et `authkit/` |
| `Images Docker et Compose (<service>)` | serveur ou déploiement | Valide `compose.yaml` avec tous les profils et `compose.prod.yaml`, teste `deploy.sh` et `publish-apk.sh`, construit l'image de chaque service et la scanne |
| `TypeScript (<package>)` | ce paquet | Code généré à jour, Biome, `tsc`, tests, build |
| `Vulnerabilities (pnpm audit)` | un paquet TypeScript | `pnpm audit`, échoue à partir de la sévérité `high` |
| `Web pages (axe, EN and FR)` | web | Ouvre les pages principales du build de production dans Chromium, avec une API simulée, en anglais puis en français ; échoue sur une violation axe `serious` ou `critical` |
| `Web Docker image` | web, dès que `web/Dockerfile` existe | Construit l'image web et la scanne |
| `Environment variables documented` | toujours | Échoue quand le code ou un fichier Compose lit une variable que le `.env.example` correspondant ne liste pas, ou quand une variable n'a pas de description ([`check-env.py`](../../.github/scripts/check-env.py)) |
| `Start from a fresh clone` | serveur, déploiement ou web | Copie chaque `.env.example`, démarre le produit avec Compose et demande la page web, `/api/health` et `/api/about.json` ([`fresh-start.sh`](../../.github/scripts/fresh-start.sh)) |
| `Secret scan (gitleaks)` | toujours | Scanne l'historique de la branche et son contenu |
| `CI gate` | toujours | Échoue si l'un des jobs ci-dessus a échoué ou a été annulé |

## Ce qui déclenche quoi

| Chemin modifié | Zones |
| --- | --- |
| `server/` | serveur, images |
| `authkit/`, `go.mk` | serveur, images (la bibliothèque d'identité est compilée dans les images du serveur) |
| `server/api/` | serveur, images, tous les paquets TypeScript (ils utilisent le client d'API généré) |
| `deploy/`, `compose*.yaml`, `.env.example` | images |
| `web/`, `.dockerignore` | web |
| `mobile/` | mobile |
| `packages/`, `tools/`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `biome.json`, `tsconfig*.json`, `.npmrc` | tous les paquets TypeScript |
| `.github/workflows/`, `.github/actions/`, `.github/scripts/`, `.mise.toml`, `.gitignore`, `.trivyignore` | tout |
| tout le reste (documentation, modèles) | aucune : seuls la détection des zones, le scan de secrets et `CI gate` s'exécutent |

Un nouveau dossier ou fichier racine dont dépend un job doit être ajouté à
`.github/scripts/changed-areas.sh`, avec un cas dans `changed-areas.test.sh`. Un chemin qu'aucune règle
ne reconnaît ne lance aucun job de build.

## Vérifications requises de `main`

Deux vérifications sont requises : **`CI gate`** et **`Changelog updated`**. N'exiger aucun autre job de
`ci.yml` : un job de matrice ignoré publie son nom sans la valeur de la matrice
(`Images Docker et Compose`, pas `Images Docker et Compose (gateway)`), donc une vérification de
matrice requise resterait en attente pour toujours. `Mirror CI/CD` ne doit pas être requis.

Un nouveau job doit être ajouté à la liste `needs` de `CI gate`, sinon son échec ne bloque pas un merge.

La protection est versionnée dans [`.github/rulesets/`](../../.github/rulesets) : `protect-main.json`
(pull request obligatoire, squash merge, historique linéaire, une approbation d'un code owner,
conversations résolues, les deux vérifications) et `protect-release-tags.json` (seul un administrateur crée,
déplace ou supprime un tag `v*`, parce qu'un tel tag déploie en production). Un administrateur peut
fusionner une pull request à laquelle il manque une approbation ou une vérification, et GitHub le
consigne ; personne ne peut pousser directement sur `main`. GitHub ne lit pas ces fichiers. Après une
modification, un administrateur l'applique :

```sh
gh api repos/Chezrush/AREA/rulesets --jq '.[] | [.id, .name] | @tsv'
gh api -X PUT repos/Chezrush/AREA/rulesets/<id> --input .github/rulesets/protect-main.json
```

Une vérification qui devient requise ne se lance qu'au prochain événement d'une pull request déjà ouverte :
y pousser un commit, ou ajouter puis retirer un label, sinon elle attend cette vérification pour toujours.

## Vérification du changelog

[`changelog.yml`](../../.github/workflows/changelog.yml) échoue quand une pull request modifie `server/`,
`web/`, `mobile/`, `packages/`, `deploy/`, `compose*.yaml`, `.github/workflows/`, `.github/actions/` ou
`.env.example` sans toucher à `CHANGELOG.md`. Les fichiers Markdown ne comptent pas. Le label
`skip-changelog` dispense une pull request qui ne change que l'outillage ; l'ajouter ou le retirer relance
la vérification.

## Publication des images

[`images.yml`](../../.github/workflows/images.yml) s'exécute sur chaque push sur `main`, et est appelé par
[`release.yml`](../../.github/workflows/release.yml) sur chaque tag `vX.Y.Z`, dans `Chezrush/AREA` seulement
([ADR 0008](adr/0008-image-publication-and-deployment.md)). Pour chacun de `gateway`, `identity`,
`connector`, `workflow`, `engine` et `web`, il :

1. cherche `ghcr.io/chezrush/area-<service>:<commit SHA>` ; s'il existe, rien n'est construit ;
2. sur `main` seulement, construit l'image et la scanne (voir plus bas) ; un tag sur un commit qui n'a pas d'image échoue ;
3. la pousse, taguée avec le SHA complet du commit ;
4. sur un tag, ajoute `vX.Y.Z` à cette même image.

Sur `main`, un dernier job déploie ensuite ces images en préproduction ([déploiement](deployment.md#déployer)).

Ce n'est pas une vérification requise : il s'exécute après le merge. Quand un job `Publish` est rouge, le
commit n'a pas d'image pour ce service et ne peut pas être déployé. Quand seul `Deploy to staging` est
rouge, les images existent, et le journal dit quelle version tourne. Les paquets sont
privés : les récupérer demande `docker login ghcr.io` avec un jeton qui a `read:packages`.

## Versions publiées

[`release.yml`](../../.github/workflows/release.yml) s'exécute sur chaque tag `vX.Y.Z`, dans `Chezrush/AREA`
seulement. Il vérifie que `CHANGELOG.md` a une section pour le tag
([`release-notes.sh`](../../.github/scripts/release-notes.sh)), puis appelle `images.yml` et construit
l'APK Android, puis crée la GitHub Release, puis déploie les images en production et
sert l'APK en production et en préproduction. Un échec arrête la suite.
[`release-body.sh`](../../.github/scripts/release-body.sh) écrit les notes : la section du CHANGELOG, chaque
image avec son digest, et les commits depuis le tag précédent. La procédure est dans [`HOWTOCONTRIBUTE.md`](../../HOWTOCONTRIBUTE.md#release-a-version).

## Scan des images

[`scan-image.sh`](../../.github/scripts/scan-image.sh) lance Trivy sur une image locale et échoue sur un
résultat `HIGH` ou `CRITICAL`. Les pull requests le lancent sur les images qu'elles construisent, et
`images.yml` le lance avant de pousser. Un résultat qui ne peut pas être corrigé est accepté dans une
pull request relue : son identifiant dans [`.trivyignore`](../../.trivyignore) et sa raison dans
[`security/accepted-findings.md`](security/accepted-findings.md).

```sh
docker build -f web/Dockerfile -t area-web:scan --pull --no-cache .
bash .github/scripts/scan-image.sh area-web:scan
```

## Paquets TypeScript

`web/`, `mobile/` et chaque dossier de `packages/` sont vérifiés dès qu'ils ont un `package.json`.

- Les scripts `lint`, `typecheck` et `test` sont **obligatoires** : le job échoue si l'un manque.
- `lint` lance Biome. Le paquet doit figurer dans `files.includes` du `biome.json` racine, ou avoir
  son propre `biome.json`, sinon Biome ne trouve aucun fichier et échoue.
- `gen` et `build` sont lancés quand le paquet les a.

## Scan de secrets

gitleaks s'exécute avec ses règles par défaut. Les seules exceptions sont listées dans
[`security/accepted-findings.md`](security/accepted-findings.md).

Quand il signale un vrai secret, **le révoquer d'abord** : le dépôt est public, donc un secret poussé
est compromis. Le retirer dans un commit suivant ne suffit pas, puisque l'historique est scanné :

- **sur une branche**, remplacer la branche par une branche qui ne l'a jamais contenu ;
- **sur `main`**, qui n'est jamais réécrite, chaque exécution suivante échoue : une fois le secret
  révoqué, ajouter l'empreinte que gitleaks affiche à `.gitleaksignore` et la consigner dans
  [`security/accepted-findings.md`](security/accepted-findings.md).

## Lancer les vérifications en local

Depuis la racine d'un clone (`buf breaking` et gitleaks lisent `.git`, qui n'est qu'un fichier dans un
worktree Git) :

```sh
# Server: generation, lint, tests and govulncheck; then the check script of each TypeScript package.
make check

# Protobuf breaking changes against main.
docker run --rm -v "$PWD:/repo" -w /repo/server bufbuild/buf:1.76.0 \
  breaking --against '../.git#branch=main,subdir=server'

# Secrets, in the history of the current branch.
docker run --rm -v "$PWD:/repo:ro" -w /repo ghcr.io/gitleaks/gitleaks:v8.30.1 \
  git --redact --verbose --log-opts="--full-history HEAD" .

# The CI itself: area detection and workflow syntax.
bash .github/scripts/changed-areas.test.sh
docker run --rm -v "$PWD:/repo:ro" -w /repo rhysd/actionlint:1.7.9
```

Ne pas scanner son dossier de travail avec `gitleaks dir` : il lirait ses fichiers `.env` locaux.

## Versions épinglées

Les actions qu'appellent tous les workflows sauf `mirror.yml` sont épinglées par SHA de commit, avec
la version en commentaire, et l'image gitleaks, l'image buf du job `Protobuf` et l'image Trivy de
`scan-image.sh` par tag et digest. Dependabot propose les mises à jour des actions
([dépendances](security/dependencies.md)). Mettre à jour les images à la main, et garder la version de buf
de `server/Makefile` alignée. Le tag de sqlc est aussi dans `authkit/Makefile` : changer les deux.

Pas épinglés aussi finement : `make proto` et `make sqlc` récupèrent leurs images par tag
(`server/Makefile`), et `govulncheck-action` installe la dernière version de govulncheck.

## Pas encore couvert

- `sqlclosecheck`, `gocritic`, `misspell`, `revive` et `gofumpt`, que le contrat de code liste en
  section 6 mais que ni `server/.golangci.yml` ni `authkit/.golangci.yml` n'activent.
- Seuil de couverture des paquets critiques (section 13).
- Le parcours principal du client web face au vrai serveur (#37), et le build de l'APK Android.
