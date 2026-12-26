#!/usr/bin/env bash
# Tests release-body.sh on a small repository. Run it from the repository root.
set -euo pipefail

script=$PWD/.github/scripts/release-body.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
digest=sha256:$(printf 'a%.0s' {1..64})
echo "ghcr.io/chezrush/area-web:v0.2.0 $digest" >images.txt
printf '## [0.2.0]\n\n- Second release.\n\n## [0.1.0]\n\n- First release.\n' >CHANGELOG.md

export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.com
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git init -q .
commit() { git commit -q --allow-empty -m "$1"; }
commit "feat: before the first release"
git tag v0.1.0
commit "feat(web): a page (#2)"
commit "fix!: a breaking fix"
commit "chore: a tool"
commit "features are not a type"
git tag v0.2.0
commit "feat: after the release"

failed=0
# check <name> <expected exit code> <expected output> <arguments...>
check() {
  local name=$1 want_code=$2 want=$3 got code=0
  shift 3
  got=$(bash "$script" "$@" 2>/dev/null) || code=$?
  if [[ $code != "$want_code" || ($code == 0 && $got != "$want") ]]; then
    printf 'FAIL %s: exit %s, want %s\n--- want\n%s\n--- got\n%s\n' "$name" "$code" "$want_code" "$want" "$got"
    failed=1
  fi
}

check "release after another" 0 "- Second release.

## Images

| Image | Digest |
| --- | --- |
| \`ghcr.io/chezrush/area-web:v0.2.0\` | \`$digest\` |

## Commits since v0.1.0

### Features

- feat(web): a page (#2)

### Fixes

- fix!: a breaking fix

### Other changes

- features are not a type
- chore: a tool" v0.2.0 images.txt
check "first release" 0 "- First release.

## Images

| Image | Digest |
| --- | --- |
| \`ghcr.io/chezrush/area-web:v0.2.0\` | \`$digest\` |

## Commits

### Features

- feat: before the first release" v0.1.0 images.txt
check "no CHANGELOG section" 1 "" v0.3.0 images.txt
echo "ghcr.io/chezrush/area-web:v0.2.0" >images.txt
check "image without digest" 1 "" v0.2.0 images.txt

[[ $failed == 0 ]] && echo "release-body.sh: all cases pass"
exit "$failed"
