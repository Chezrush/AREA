#!/usr/bin/env bash
# Prints the CHANGELOG section of a release tag, without its heading: the body of the GitHub Release.
# Fails when the section is missing or has no entry. Used by .github/workflows/release.yml.
#
#   .github/scripts/release-notes.sh vX.Y.Z [CHANGELOG.md]
set -euo pipefail

usage="usage: release-notes.sh vX.Y.Z [changelog]"
tag=${1:?$usage}
changelog=${2:-CHANGELOG.md}
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "$usage" >&2; exit 2; }

# The heading is compared as text, with its closing bracket: 0.1.1 is not 0.1.10.
notes=$(awk -v heading="## [${tag#v}]" '
  /^## / { if (found) exit; found = ($0 == heading || index($0, heading " ") == 1); next }
  found && (started || NF) { started = 1; print }
' "$changelog")

# Subheadings alone ("### Added") announce nothing.
if ! grep -qvE '^(###.*|[[:space:]]*)$' <<<"$notes"; then
  echo "::error::$changelog has no entry under '## [${tag#v}]': no release for $tag." >&2
  exit 1
fi
printf '%s\n' "$notes"
