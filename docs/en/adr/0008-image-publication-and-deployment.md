# ADR 0008: Image publication and deployment

- **Status**: Proposed, accepted when the group approves the pull request that adds it
- **Date**: 2026-12-14
- **Deciders**: the group
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

The product must be deployable in a reproducible way, and the code contract (section 5) asks that
each image is built once per commit, published with the commit SHA as its tag, and never built on the
machine that runs it. The repository is public and GitHub Actions is available on it. The target is
one VPS, shared with another project, reached over SSH, where Docker and Compose are installed.
Staging and production both run on it.

## Options considered

**Where images are built and stored**

1. **Build on the VPS** from a clone. No registry, but each deployment compiles on the production
   machine, and staging and production can run different binaries for the same commit.
2. **GHCR**, filled by GitHub Actions. The workflow token is enough to publish, and no other account
   or secret is needed. The host needs a read-only token to pull private packages.
3. **Docker Hub**. Works, but adds an account and a long-lived secret to the repository, and limits
   anonymous pulls.

**How the host is updated**

1. **A script over SSH** that runs `docker compose pull` and `up` with a given commit SHA.
2. **A watcher on the host** (Watchtower) that follows a moving tag. Deploys without a workflow run,
   needs the Docker socket, and nothing says which commit is running or whether it started.
3. **Kubernetes**. Studied for the final product (SYS-K8S), not to run one host for the MVP.

## Decision

- **GHCR**, one image per service (`area-gateway`, `area-identity`, `area-connector`,
  `area-workflow`, `area-engine`, `area-web`), private packages.
- [`images.yml`](../../../.github/workflows/images.yml) builds them on every push to `main` and tags
  them with the full commit SHA. A `vX.Y.Z` tag only adds its name to the image of the tagged commit,
  and fails when `main` never published one.
- Each image is **scanned with Trivy**, on the pull request and again before it is pushed; a `HIGH`
  or `CRITICAL` finding blocks. The scanner is pinned by digest and reads an archive, without the
  Docker socket (Trivy was the target of a supply chain attack in March 2026, CVE-2026-33634).
- Deployment is **a script over SSH** ([`deploy.sh`](../../../deploy/ssh/deploy.sh)) that starts the
  images of one commit SHA, with the Compose files of that commit: staging on `main`, production on a
  `vX.Y.Z` tag (#101, #105). A release that does not answer is replaced by the previous one (#388), and
  any earlier release can be deployed again from the Actions tab (#389).
- A `vX.Y.Z` tag deploys to production **without a manual approval**: only an administrator can create
  such a tag, which is the approval. An approval on the `production` environment would add a second one,
  also for a rollback, when time matters.
- [`compose.prod.yaml`](../../../compose.prod.yaml) is applied **on top of** `compose.yaml`, so that a
  new service or variable is described once. The host already has a Traefik that terminates TLS: the
  product publishes no port, and only its own proxy joins the shared network. That proxy reaches the
  gateway and the web client by names of its environment, because another product of the host may
  have a `gateway` or a `web` on the same network.

## Consequences

- Staging and production run the same bytes.
- A vulnerability published after a merge can stop a publication although no code changed. The fix
  is a new commit that updates the dependency or the base image; without a published fix, the
  finding is accepted in `.trivyignore` with its reason in `docs/en/security/accepted-findings.md`.
- The Android APK is not one of these images. The release workflow builds it, attaches it to the GitHub
  Release and copies it to the volume that the web client serves, on both environments (#386). Between two
  releases, staging therefore offers the APK of the last one, not that of `main`.
- Staging and production are two Compose projects with their own volumes and secrets on one host:
  they do not share data, but they share its memory and its disk.
- The web image upgrades its base packages at build time, because the nginx base image lags behind
  its own fixes. Two builds of one commit could differ, which is why a commit is built only once.
- A scanner compares version numbers: moving to another release branch can hide a finding without
  fixing it. Check the advisory of the vendor before accepting such a change.
- Deploying by SHA makes a rollback the same command with an older SHA. Database migrations are not
  undone by it.
