# Vulnerable dependencies

How a known vulnerability in a dependency is found, what it blocks and who learns about it. The workflows
are described in [continuous integration](../ci.md).

## Scanners and thresholds

| Scanner | Reads | Blocks from |
| --- | --- | --- |
| `govulncheck` | The Go modules, and whether the code reaches the vulnerable function | Any vulnerability that the code reaches |
| `pnpm audit` | `pnpm-lock.yaml`, development dependencies included | `high` |
| Trivy | The system packages and libraries of each image | `HIGH` |

| When | What is scanned | Effect of a finding |
| --- | --- | --- |
| Pull request | What the pull request touches | `CI gate` fails: the merge is refused |
| Push to `main` | Everything, and each image before it is published | The image is not published, so not deployed |
| Every day at 05:17 UTC | `main` and its latest published images ([`scheduled-scan.yml`](../../../.github/workflows/scheduled-scan.yml)) | The run fails and an issue is opened |

A finding that cannot be fixed is accepted in a reviewed pull request, with its reason, in
[accepted findings](accepted-findings.md). None is accepted today for a dependency.

## The current report

[Actions > scheduled-scan](https://github.com/Chezrush/AREA/actions/workflows/scheduled-scan.yml), last
run: the artifacts `report-go`, `report-npm` and `report-images`. The npm report lists every severity,
also those that do not block. To scan again now, use **Run workflow**. Locally:

```sh
make -C server check     # includes govulncheck
make -C authkit check    # the identity library
pnpm audit
```

`server/` builds `authkit/` from the folder next to it. After a change to `authkit/go.mod`, run
`go mod tidy` in `server/` too, or the server build asks for it.

## Runs that blocked

- [CI of `main`, 21 December 2026](https://github.com/Chezrush/AREA/actions/runs/50917503053): `pnpm audit`
  failed on two high advisories published after the last merge, in `plist` (GHSA-rwwr-mcmf-whxp) and
  `parse5` (GHSA-wp8c-jm64-5g84). [A pull request](https://github.com/Chezrush/AREA/actions/runs/51040763419)
  open at that moment was blocked too. Fixed by #213 (ticket #212).
- `golang.org/x/net` (GO-2026-7051), reported by `govulncheck`: fixed by #119 (ticket #118).

## The most severe open finding

State on 26 December 2026: `govulncheck` finds nothing. `pnpm audit` reports seven `moderate` findings and
nothing above:

| Package | Findings | Reached through | Why it is not urgent |
| --- | --- | --- | --- |
| `minimatch`, `glob` | 4, among them a denial of service by a crafted pattern (GHSA-g3hv-75wg-m249, GHSA-c859-jr93-m5j4) | Jest, in the tests of the mobile client | Runs on developer machines and in CI, on patterns written by the team. Not in the APK |
| `css-what` | 3: a selector that is crafted or deeply nested | `react-native-svg`, in `packages/ui-native` and `mobile` | It parses the selectors of the SVG files of the team, never a text of a user |

The versions that fix them are major ones that Jest and `react-native-svg` do not accept yet.

## How a new vulnerability reaches us

Point 1 and the security updates of point 3 are settings of the repository (Settings > Advanced Security),
not files.

1. **Dependabot alerts** (Security tab): GitHub compares the lockfiles with its advisory database, and
   notifies the people who watch the security alerts of the repository.
2. **The daily scan** opens the issue "Scheduled dependency scan failed", or comments on it when it is
   already open. Everyone who watches the repository is notified. It also covers the system packages of
   the images, which Dependabot does not read.
3. **Dependabot pull requests** ([`dependabot.yml`](../../../.github/dependabot.yml)): one group of updates
   per week for Go, npm and GitHub Actions, and a security update as soon as a fix exists. They go through
   the same review and the same checks. For Go and npm, a member adds the `CHANGELOG.md` entry that
   `Changelog updated` asks for.

Then: read the advisory, check that the product uses the vulnerable part, update the dependency, or pin a
fixed version in `overrides` (`pnpm-workspace.yaml`) with its reason, and add an entry to `CHANGELOG.md`.
For a deployed release, merge the fix and publish a patch version
([release a version](../../../HOWTOCONTRIBUTE.md#release-a-version)).

## Code that is not part of the product

`docs/` keeps the code of the spikes and benchmarks behind the technology choices. It is never built nor
deployed, and its versions are those that were measured. Dependabot therefore proposes no update there
(`ignore` in `dependabot.yml`), and the alerts on these files are dismissed. GitHub does not read that second
rule from a file: an administrator creates it in Settings > Advanced Security > Dependabot rules, on the
manifest paths of `docs/`.

## Limits

- `govulncheck` only knows Go code. `pnpm audit` does not say whether the code is reached.
- The daily scan reads the images of `main`, not those of the release in production.
- The images named in the Compose files (PostgreSQL, Redis, Traefik) are not scanned.
