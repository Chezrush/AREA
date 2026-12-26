#!/usr/bin/env bash
# Prints the body of the GitHub Release of a tag: its CHANGELOG section, the references of its images,
# then the commits since the previous tag, grouped by their Conventional Commits type. Needs the whole
# history. Used by .github/workflows/release.yml.
#
#   .github/scripts/release-body.sh vX.Y.Z <images file, "reference digest" per line> [CHANGELOG.md]
set -euo pipefail

usage="usage: release-body.sh vX.Y.Z <images file> [changelog]"
tag=${1:?$usage}
images=${2:?$usage}
changelog=${3:-CHANGELOG.md}

bash "$(dirname "$0")/release-notes.sh" "$tag" "$changelog"

printf '\n## Images\n\n| Image | Digest |\n| --- | --- |\n'
while read -r reference digest; do
  [[ $digest =~ ^sha256:[0-9a-f]{64}$ ]] || { echo "::error::No digest for $reference" >&2; exit 1; }
  printf '| `%s` | `%s` |\n' "$reference" "$digest"
done <"$images"

if previous=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$tag^" 2>/dev/null); then
  range=$previous..$tag
  printf '\n## Commits since %s\n' "$previous"
else
  range=$tag
  printf '\n## Commits\n'
fi
subjects=$(git log --no-merges --format=%s "$range")
# group <heading> <extended regular expression of the types>; group <heading> prints the rest.
known='feat|fix|perf|docs'
group() {
  local lines
  if [[ -n ${2:-} ]]; then
    lines=$(grep -E "^($2)(\([^)]*\))?!?: " <<<"$subjects" || true)
  else
    lines=$(grep -vE "^($known)(\([^)]*\))?!?: " <<<"$subjects" || true)
  fi
  [[ -z $lines ]] || printf '\n### %s\n\n%s\n' "$1" "$(sed 's/^/- /' <<<"$lines")"
}
group Features feat
group Fixes 'fix|perf'
group Documentation docs
group "Other changes"
