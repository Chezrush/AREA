# Continuous integration

`.github/workflows/ci.yml` runs on every pull request and on every push to `main` (code contract,
section 14). It runs in `Chezrush/AREA` only: its jobs are skipped in the Epitech mirror. `mirror.yml`
is the mirroring itself, not a check.

## Jobs

The workflow has no path filter. Its first job finds which areas changed, and the others are skipped
when they do not apply. A push to `main` counts every area as changed.

| Check | Runs when | What it does |
| --- | --- | --- |
| `Detect changed areas` | always | Runs the tests of `.github/scripts`, then detects the areas |
| `Lint (golangci-lint, <module>)` | server | golangci-lint on `server/` and `authkit/`, one job each with the module's `.golangci.yml`, gosec included |
| `Tests (-race, <module>)` | server | `go vet`, `go test -race` of `server/` and `authkit/`, OpenAPI conformance test included |
| `Code généré à jour` | server | Regenerates from OpenAPI, proto and SQL; fails if the result differs from what is committed |
| `Protobuf (buf lint, buf breaking)` | server | `buf lint`, and `buf breaking` against the base branch |
| `Vulnérabilités (govulncheck, <module>)` | server | govulncheck on `server/` and `authkit/` |
| `Images Docker et Compose (<service>)` | server or deployment | Validates `compose.yaml` with every profile and `compose.prod.yaml`, tests `deploy.sh` and `publish-apk.sh`, builds each service image and scans it |
| `TypeScript (<package>)` | that package | Generated code up to date, Biome, `tsc`, tests, build |
| `Vulnerabilities (pnpm audit)` | a TypeScript package | `pnpm audit`, fails from the `high` severity |
| `Web pages (axe, EN and FR)` | web | Opens the main pages of the production build in Chromium, with a simulated API, in English then in French; fails on a `serious` or `critical` axe violation |
| `Web Docker image` | web, once `web/Dockerfile` exists | Builds the web image and scans it |
| `Environment variables documented` | always | Fails when the code or a Compose file reads a variable that the matching `.env.example` does not list, or when a variable has no description ([`check-env.py`](../../.github/scripts/check-env.py)) |
| `Start from a fresh clone` | server, deployment or web | Copies every `.env.example`, starts the product with Compose and asks for the web page, `/api/health` and `/api/about.json`, then destroys the database and restores a [backup](backups.md) ([`fresh-start.sh`](../../.github/scripts/fresh-start.sh)) |
| `Secret scan (gitleaks)` | always | Scans the history of the branch and its content |
| `CI gate` | always | Fails if any job above failed or was cancelled |

## What triggers what

| Changed path | Areas |
| --- | --- |
| `server/` | server, images |
| `authkit/`, `go.mk` | server, images (the identity library is built into the server images) |
| `server/api/` | server, images, every TypeScript package (they use the generated API client) |
| `deploy/`, `compose*.yaml`, `.env.example` | images |
| `web/`, `.dockerignore` | web |
| `mobile/` | mobile |
| `packages/`, `tools/`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `biome.json`, `tsconfig*.json`, `.npmrc` | every TypeScript package |
| `.github/workflows/`, `.github/actions/`, `.github/scripts/`, `.mise.toml`, `.gitignore`, `.trivyignore` | everything |
| anything else (documentation, templates) | none: only the area detection, the secret scan and `CI gate` run |

A new folder or root file that a job depends on must be added to
`.github/scripts/changed-areas.sh`, with a case in `changed-areas.test.sh`. A path that no rule
matches runs no build job.

## Required checks of `main`

Two checks are required: **`CI gate`** and **`Changelog updated`**. Require no other job of `ci.yml`:
a skipped matrix job reports its name without the matrix value (`Images Docker et Compose`, not
`Images Docker et Compose (gateway)`), so a required matrix check would stay pending for ever.
`Mirror CI/CD` must not be required.

A new job must be added to the `needs` list of `CI gate`, or its failure does not block a merge.

The protection is versioned in [`.github/rulesets/`](../../.github/rulesets): `protect-main.json` (pull
request only, squash merge, linear history, one approval from a code owner, resolved conversations, the
two checks) and `protect-release-tags.json` (only an administrator creates, moves or deletes a `v*` tag,
because such a tag deploys to production). An administrator may merge a pull request that lacks an
approval or a check, and GitHub records it; nobody can push to `main` directly. GitHub does not read
these files. After a change, an administrator applies it:

```sh
gh api repos/Chezrush/AREA/rulesets --jq '.[] | [.id, .name] | @tsv'
gh api -X PUT repos/Chezrush/AREA/rulesets/<id> --input .github/rulesets/protect-main.json
```

A check that becomes required only runs on the next event of a pull request that is already open: push to
it, or add and remove a label, or it waits for that check for ever.

## Changelog check

[`changelog.yml`](../../.github/workflows/changelog.yml) fails when a pull request changes `server/`,
`web/`, `mobile/`, `packages/`, `deploy/`, `compose*.yaml`, `.github/workflows/`, `.github/actions/` or
`.env.example` without touching `CHANGELOG.md`. Markdown files do not count. The label `skip-changelog`
exempts a pull request that only changes tooling; adding or removing it runs the check again.

## Image publication

[`images.yml`](../../.github/workflows/images.yml) runs on every push to `main`, and is called by
[`release.yml`](../../.github/workflows/release.yml) on every `vX.Y.Z` tag, in `Chezrush/AREA` only
([ADR 0008](adr/0008-image-publication-and-deployment.md)). For each of `gateway`, `identity`,
`connector`, `workflow`, `engine` and `web`, it:

1. looks for `ghcr.io/chezrush/area-<service>:<commit SHA>`; if it exists, nothing is built;
2. on `main` only, builds the image and scans it (see below); a tag on a commit that has no image fails;
3. pushes it, tagged with the full commit SHA;
4. on a tag, adds `vX.Y.Z` to that same image.

On `main`, a last job then deploys these images to staging ([deployment](deployment.md#deploy)).

It is not a required check: it runs after the merge. When a `Publish` job is red, the commit has no image
for that service and cannot be deployed. When only `Deploy to staging` is red, the images exist, and the
log says which release runs. Packages are private: pulling needs
`docker login ghcr.io` with a token that has `read:packages`.

## Releases

[`release.yml`](../../.github/workflows/release.yml) runs on every `vX.Y.Z` tag, in `Chezrush/AREA`
only. It checks that `CHANGELOG.md` has a section for the tag
([`release-notes.sh`](../../.github/scripts/release-notes.sh)), then calls `images.yml` and builds the
Android APK, then creates the GitHub Release, then deploys the images to production and
serves the APK on production and staging. A failure stops what follows. [`release-body.sh`](../../.github/scripts/release-body.sh) writes the notes: the CHANGELOG section,
each image with its digest, and the commits since the previous tag. The procedure is in [`HOWTOCONTRIBUTE.md`](../../HOWTOCONTRIBUTE.md#release-a-version).

## Image scan

[`scan-image.sh`](../../.github/scripts/scan-image.sh) runs Trivy on a local image and fails on a
`HIGH` or `CRITICAL` finding. Pull requests run it on the images they build, and `images.yml` runs it
before it pushes. A finding that cannot be fixed is accepted in a reviewed pull request: its
identifier in [`.trivyignore`](../../.trivyignore) and its reason in
[`security/accepted-findings.md`](security/accepted-findings.md).

```sh
docker build -f web/Dockerfile -t area-web:scan --pull --no-cache .
bash .github/scripts/scan-image.sh area-web:scan
```

## TypeScript packages

`web/`, `mobile/` and every folder of `packages/` is checked as soon as it has a `package.json`.

- `lint`, `typecheck` and `test` scripts are **mandatory**: the job fails if one is missing.
- `lint` runs Biome. The package must be listed in `files.includes` of the root `biome.json`, or have
  its own `biome.json`, or Biome finds no file and fails.
- `gen` and `build` are run when the package has them.

## Secret scan

gitleaks runs with its default rules. The only exceptions are listed in
[`security/accepted-findings.md`](security/accepted-findings.md).

When it reports a real secret, **revoke it first**: the repository is public, so a pushed secret is
compromised. Removing it in a later commit is not enough, since the history is scanned:

- **on a branch**, replace the branch with one that never held it;
- **on `main`**, which is never rewritten, every later run fails: once the secret is revoked, add the
  fingerprint that gitleaks prints to `.gitleaksignore` and record it in
  [`security/accepted-findings.md`](security/accepted-findings.md).

## Run the checks locally

From the root of a clone (`buf breaking` and gitleaks read `.git`, which is only a file in a Git
worktree):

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

Do not scan your working folder with `gitleaks dir`: it would read your local `.env` files.

## Pinned versions

The actions that every workflow except `mirror.yml` calls are pinned by commit SHA, with the version in a
comment, and the gitleaks image, the buf image of the `Protobuf` job and the Trivy image of
`scan-image.sh` by tag and digest. Dependabot proposes the updates of the actions
([dependencies](security/dependencies.md)). Update the images by hand, and keep the buf version of
`server/Makefile` in step.

Not pinned that far: `make proto` and `make sqlc` pull their images by tag (`server/Makefile`), and
`govulncheck-action` installs the latest govulncheck.

## Not covered yet

- `sqlclosecheck`, `gocritic`, `misspell`, `revive` and `gofumpt`, which the code contract lists in
  section 6 but neither `server/.golangci.yml` nor `authkit/.golangci.yml` enables.
- Coverage threshold of the critical packages (section 13).
- The main journey of the web client against the real server (#37), and the Android APK build.
