#!/usr/bin/env bash
# Tests of changelog-required.sh. Run it from the repository root.
set -euo pipefail

script=.github/scripts/changelog-required.sh
failed=0
# check <name> <expected exit code> <changed path...>
check() {
  local name=$1 want=$2 got=0 output
  shift 2
  output=$({ (($# == 0)) || printf '%s\0' "$@"; } | bash "$script") || got=$?
  if [[ $got != "$want" ]]; then
    echo "FAIL $name: exit $got, want $want"
    failed=1
  elif [[ $want == 1 && ($output != *CHANGELOG.md* || $output != *skip-changelog*) ]]; then
    echo "FAIL $name: the message names neither the file nor the label"
    failed=1
  fi
}

for path in server/go.mod authkit/doc.go go.mk web/src/main.tsx mobile/app.json packages/ui/src/index.ts deploy/ssh/deploy.sh \
  compose.yaml compose.prod.yaml .github/workflows/ci.yml .env.example 'server/a"b.go'; do
  check "$path alone" 1 "$path"
  check "$path with an entry" 0 "$path" CHANGELOG.md
done
check "documentation only" 0 docs/en/ci.md README.md
check "documentation next to the code" 0 web/CONVENTIONS.md
check "documentation and code" 1 docs/en/ci.md server/go.mod
check "a changelog that is not ours" 1 server/go.mod docs/CHANGELOG.md
check "nothing changed" 0

# The list of a very large pull request does not fit in the buffer of a pipe.
if ! { printf 'CHANGELOG.md\0'; for ((i = 0; i < 5000; i++)); do printf 'server/internal/some/long/path/file%d.go\0' "$i"; done; } |
  bash "$script" >/dev/null; then
  echo "FAIL very large pull request with an entry"
  failed=1
fi

[[ $failed == 0 ]] && echo "changelog-required.sh: all cases pass"
exit "$failed"
