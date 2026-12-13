# Continuous integration

`.github/workflows/ci.yml` runs on every pull request and on every push to `main` (code contract,
section 14). It runs in `Chezrush/AREA` only: its jobs are skipped in the Epitech mirror. `mirror.yml`
is the mirroring itself, not a check.

## Jobs

The workflow has no path filter. Its first job finds which areas changed, and the others are skipped
when they do not apply. A push to `main` counts every area as changed.

| Check | Runs when | What it does |
| --- | --- | --- |
| `Detect changed areas` | always | Tests `.github/scripts/changed-areas.sh`, then runs it |
| `Lint (golangci-lint)` | server | golangci-lint with `server/.golangci.yml`, gosec included |
| `Tests (-race) et contrat OpenAPI` | server | `go vet`, `go test -race`, OpenAPI conformance test included |
| `Code généré à jour` | server | Regenerates from OpenAPI, proto and SQL; fails if the result differs from what is committed |
| `Protobuf (buf lint, buf breaking)` | server | `buf lint`, and `buf breaking` against the base branch |
| `Vulnérabilités (govulncheck)` | server | govulncheck |
| `Images Docker et Compose (<service>)` | server or deployment | Validates `compose.yaml` with every profile and builds each service image |
| `TypeScript (<package>)` | that package | Generated code up to date, Biome, `tsc`, tests, build |
| `Vulnerabilities (pnpm audit)` | a TypeScript package | `pnpm audit`, fails from the `high` severity |
| `Web Docker image` | web, once `web/Dockerfile` exists | Builds the web image |
| `Secret scan (gitleaks)` | always | Scans the history of the branch and its content |
| `CI gate` | always | Fails if any job above failed or was cancelled |

## What triggers what

| Changed path | Areas |
| --- | --- |
| `server/` | server, images |
| `server/api/` | server, images, every TypeScript package (they use the generated API client) |
| `deploy/`, `compose*.yaml`, `.env.example` | images |
| `web/`, `.dockerignore` | web |
| `mobile/` | mobile |
| `packages/`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `biome.json`, `tsconfig*.json`, `.npmrc` | every TypeScript package |
| `.github/workflows/`, `.github/scripts/`, `.mise.toml`, `.gitignore` | everything |
| anything else (documentation, templates) | none: only the secret scan runs |

A new folder or root file that a job depends on must be added to
`.github/scripts/changed-areas.sh`, with a case in `changed-areas.test.sh`. A path that no rule
matches runs no build job.

## Required checks of `main`

Require **`CI gate`**, and `Changelog updated` once it exists. Require no other job of this workflow:
a skipped matrix job reports its name without the matrix value (`Images Docker et Compose`, not
`Images Docker et Compose (gateway)`), so a required matrix check would stay pending for ever.
`Mirror CI/CD` must not be required.

A new job must be added to the `needs` list of `CI gate`, or its failure does not block a merge.

## TypeScript packages

`web/`, `mobile/` and every folder of `packages/` is checked as soon as it has a `package.json`.

- `lint`, `typecheck` and `test` scripts are **mandatory**: the job fails if one is missing.
- `lint` runs Biome. The package must be listed in `files.includes` of `biome.json`, or Biome finds
  no file and fails.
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
# Server: generation, lint, tests and govulncheck.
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

The actions that `ci.yml` calls are pinned by commit SHA, with the version in a comment, and the
gitleaks image and the buf image of the `Protobuf` job by tag and digest. No bot updates these pins
yet: update them by hand, SHA and comment together, and keep the buf version of `server/Makefile` in
step.

Not pinned that far: `make proto` and `make sqlc` pull their images by tag (`server/Makefile`), and
`govulncheck-action` installs the latest govulncheck.

## Not covered yet

- Changelog check (`Changelog updated`): #111.
- Image scan with Trivy and image publication: #94.
- `sqlclosecheck`, `gocritic`, `misspell`, `revive` and `gofumpt`, which the code contract lists in
  section 6 but `server/.golangci.yml` does not enable.
- The check of environment variables against the `.env.example` files (section 15).
- Coverage threshold of the critical packages and the end-to-end Compose test (section 13).
- Playwright and axe tests of the web client (section 11), and the Android APK build.
