#!/usr/bin/env bash
# Fails when a pull request changes code or configuration without touching CHANGELOG.md (code
# contract, section 5). Used by .github/workflows/changelog.yml.
#
# Reads the changed paths on stdin, each ended by a NUL byte (git diff -z).
set -euo pipefail

covered=()
updated=false
while IFS= read -r -d '' path; do
  case $path in
    # Not an exit: git would be cut off while it writes a long list, and the step would fail.
    CHANGELOG.md) updated=true ;;
    *.md) ;; # documentation, also next to the code
    server/* | authkit/* | go.mk | web/* | mobile/* | packages/* | deploy/* | compose*.yaml | .github/workflows/* | .github/actions/* | .env.example)
      covered+=("$path")
      ;;
  esac
done

if [[ $updated == true ]]; then
  echo "CHANGELOG.md is updated."
  exit 0
fi
if ((${#covered[@]} == 0)); then
  echo "No code or configuration changed: no CHANGELOG entry needed."
  exit 0
fi
echo "::error::CHANGELOG.md is not updated, but this pull request changes ${covered[0]} (${#covered[@]} covered files). Add an entry under the unreleased section of CHANGELOG.md, or the label skip-changelog if it only changes tooling."
exit 1
