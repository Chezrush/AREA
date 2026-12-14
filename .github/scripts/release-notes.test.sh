#!/usr/bin/env bash
# Tests release-notes.sh on a small changelog. Run it from the repository root.
set -euo pipefail

script=.github/scripts/release-notes.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cat >"$work/CHANGELOG.md" <<'CHANGELOG'
# Changelog

## [Non publié]

## [0.2.0] - 2026-12-20

### Added

## [0.1.10] - 2026-12-16

- Tenth patch.

## [0.1.1] - 2026-12-15

### Fixed

- A fix with `$(id)` and a \backslash.

### Added

- An addition.

## [0.1.0]

- First release.
CHANGELOG

failed=0
# check <name> <tag> <expected exit code> <expected output>
check() {
  local name=$1 tag=$2 want_code=$3 want=$4 got code=0
  got=$(bash "$script" "$tag" "$work/CHANGELOG.md" 2>/dev/null) || code=$?
  if [[ $code != "$want_code" || $got != "$want" ]]; then
    printf 'FAIL %s: exit %s, want %s\n--- want\n%s\n--- got\n%s\n' "$name" "$code" "$want_code" "$want" "$got"
    failed=1
  fi
}

# 0.1.10 comes first in the file: 0.1.1 must not take its section.
check "version that is a prefix of another" v0.1.1 0 '### Fixed

- A fix with `$(id)` and a \backslash.

### Added

- An addition.'
check "longer version" v0.1.10 0 "- Tenth patch."
check "last section of the file, without date" v0.1.0 0 "- First release."
check "missing section" v0.3.0 1 ""
check "missing section, prefix of a present one" v0.1.100 1 ""
check "section with subheadings only" v0.2.0 1 ""
check "not a version tag" 0.1.0 2 ""
check "unreleased section" "Non publié" 2 ""

printf '## [0.4.0] - 2026-12-21\n\n\n## [0.1.0]\n\n- First release.\n' >"$work/CHANGELOG.md"
check "empty section" v0.4.0 1 ""
printf '## [0.4.0]\n' >"$work/CHANGELOG.md"
check "empty last section" v0.4.0 1 ""

[[ $failed == 0 ]] && echo "release-notes.sh: all cases pass"
exit "$failed"
