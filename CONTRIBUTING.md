# Contributing

This document describes how a change reaches the project, from the idea to the merge. It applies to everyone, group members included.

To add a service, an Action, a REAction or a node type, see also [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md).

## Course of a contribution

1. **One task = one issue.** Each issue has an owner, at least one `type:*` label and one `area:*` label, a milestone (`Plan`, `MVP` or `Final Product`), a status in the [GitHub Project Area Main](https://github.com/users/Chezrush/projects/19) and its dependencies. The issue is created from the provided templates.
2. **One issue = one branch**, created from an up-to-date `main` (see [Branches](#branches)). The issue status moves to `In progress`.
3. **Commits in the Conventional Commits format** (see [Commits](#commits)).
4. **A pull request linked to the issue**, with `Closes #N` in the description, following the PR template. The issue status moves to `In review`.
5. **Review by another group member.** Nobody merges their own PR without a review.
6. **Merge** only when the checks are green and the review is approved. The issue closes automatically. The repository only allows squash and merge: the title of the pull request becomes the commit on `main`, so it follows Conventional Commits.

Nobody pushes directly to `main`. As long as the branch is not protected on GitHub (only the repository administrator can do it), it is up to us to respect this.

## Branches

The strategy is deliberately simple (*trunk-based*):

- `main` is the only long-lived branch, and it always stays working.
- Every change goes through a short branch, named `<type>/<issue-number>-<short-description>`:

| Prefix | Use | Example |
| --- | --- | --- |
| `feat/` | New feature | `feat/14-builder-condition` |
| `fix/` | Bug fix | `fix/27-refresh-token-expire` |
| `docs/` | Documentation | `docs/3-fichiers-depot` |
| `ci/` | Pipeline, Docker Compose, deployment | `ci/8-pipeline` |
| `test/` | Tests only | `test/31-contrat-openapi` |
| `refactor/` | Restructuring with no change of behaviour | `refactor/40-registre-noeuds` |
| `chore/` | Tooling, configuration, dependencies | `chore/1-claude-code` |

A branch lives only as long as its PR. It is deleted after the merge.

## Commits

We use [Conventional Commits](https://www.conventionalcommits.org/en/):

```text
<type>(<optional scope>): <description in the imperative>
```

Examples:

```text
feat(engine): reject references to undeclared keys on save
fix(mobile): keep the server address after restart
docs(doc): add persistence technology decision
test(api): check the OpenAPI description against the routes
```

Types: `feat`, `fix`, `docs`, `test`, `ci`, `refactor`, `perf`, `chore`, `build`. A commit must stay small and coherent: it does one thing. The history serves as evidence in the individual defence: a clear message helps to explain one's contribution.

## Before opening a pull request

- [ ] Lint, tests and build pass locally.
- [ ] Inputs are **validated on the server**, and both the success and failure paths are tested.
- [ ] The **OpenAPI description** covers every endpoint added or changed, error responses included.
- [ ] A visible feature exists on **both clients**, or an issue is open for the missing client. The least complete client is the one that counts.
- [ ] Every interface respects **accessibility** (WCAG AA), and its texts are translated into every supported language.
- [ ] The **documentation** is updated in the same PR:
  - new service, Action, REAction or node type → [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md) if the procedure changes;
  - architecture choice → new ADR in `docs/en/adr/`;
  - catalogue feature → where each acceptance criterion can be observed;
  - security protection (`SEC-*`) → evidence sheet.
- [ ] An entry is added to [`CHANGELOG.md`](CHANGELOG.md), section « Non publié », for every notable change. CI requires it when code or configuration changes; the label `skip-changelog` exempts a pull request that only changes tooling.
- [ ] No secret is added (token, password, key), and no token appears in the logs. Every new environment variable is documented in [`.env.example`](.env.example) (Compose) or in `server/cmd/<service>/.env.example` (one service).
- [ ] If an AI tool contributed notably, the section « Usage de l'IA » of the [README](README.md) is up to date.

## Continuous integration

CI runs with GitHub Actions on this repository and reports its results as checks on pull requests. Its jobs, and how to run them locally, are described in [`docs/en/ci.md`](docs/en/ci.md).

If a check fails, **fix the cause**. Never disable a test, never add a `skip` and never turn off a lint rule to make the CI pass. If the cause is out of the PR's reach, say so in the PR and open an issue. **A PR without checks is not a green PR.**

## Review

The reviewer checks:

- that the change answers the issue, and only that issue;
- that the code is readable and tested, with no dead code or orphan file;
- that the business logic stays on the server and that the engine was not changed to add a connector;
- that security holds: inputs validated, tokens protected, no secret;
- the OpenAPI contract, accessibility, translations and documentation.

The reviewer leaves precise, constructive comments, then approves or requests changes.

## Versions

Versions follow [semantic versioning](https://semver.org/). At each milestone (Plan, MVP, Final Product):

- the « Non publié » section of `CHANGELOG.md` is moved under a version number;
- a `vX.Y.Z` tag is set on `main`.

The steps are in [Release a version](HOWTOCONTRIBUTE.md#release-a-version).
