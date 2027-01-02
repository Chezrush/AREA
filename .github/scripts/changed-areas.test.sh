#!/usr/bin/env bash
# Tests of changed-areas.sh, run by the first job of the CI and by hand.
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/changed-areas.sh"
sandbox=$(mktemp -d)
trap 'rm -rf "$sandbox"' EXIT
cd "$sandbox"
failures=0

# check <name> <server> <images> <typescript> <web_image> [changed path...]
check() {
  local name=$1 want got
  want=$(printf 'server=%s\nimages=%s\ntypescript=%s\nweb_image=%s' "$2" "$3" "$4" "$5")
  shift 5
  if [[ ${1:-} == --all ]]; then
    got=$(bash "$script" --all </dev/null)
  else
    got=$(printf '%s\0' "$@" | bash "$script")
  fi
  if [[ $got != "$want" ]]; then
    printf 'FAIL %s\n--- want\n%s\n--- got\n%s\n' "$name" "$want" "$got" >&2
    failures=$((failures + 1))
  fi
}

# Before the clients exist: folders without a package.json are not packages.
mkdir -p web mobile packages/api-client
check "everything, no TypeScript package yet" true true '[]' false --all
check "web conventions only" false false '[]' false web/CONVENTIONS.md

touch web/package.json web/Dockerfile mobile/package.json
check "documentation only" false false '[]' false docs/en/ci.md README.md
check "server code" true true '[]' false server/internal/gateway/app/app.go
check "identity library alone" true true '[]' false authkit/doc.go
check "shared Go targets" true true '[]' false go.mk
check "prompt alone" true true '[]' false prompts/sort_messages/v2.yaml
check "gRPC contract" true true '[]' false server/proto/area/engine/v1/engine.proto
check "API contract reaches both clients" true true '["web","mobile"]' true server/api/openapi.yaml
check "Compose file" false true '[]' false compose.yaml
check "root environment example" false true '[]' false .env.example
check "deployment files" false true '[]' false deploy/traefik/dynamic.yml
check "web client" false false '["web"]' true web/src/app/App.tsx
check "template of the Store" true true '["web"]' true server/templates/tell-everyone.json
check "manifest of a service" true true '["web"]' true \
  server/internal/connector/providers/github/manifest.yaml
check "web image context" false false '["web"]' true .dockerignore
check "mobile client" false false '["mobile"]' false mobile/app/index.tsx
check "lockfile" false false '["web","mobile"]' true pnpm-lock.yaml
check "shared package" false false '["web","mobile"]' true packages/api-client/README.md
check "client generator" false false '["web","mobile"]' true tools/openapi-gen/package.json
check "workflow" true true '["web","mobile"]' true .github/workflows/ci.yml
check "detection script" true true '["web","mobile"]' true .github/scripts/changed-areas.sh
check "deployment action" true true '["web","mobile"]' true .github/actions/deploy/action.yml
check "issue template" false false '[]' false .github/ISSUE_TEMPLATE/bug.yml
check "several areas" true true '["mobile"]' false mobile/app.json server/go.mod
check "ignore rules" true true '["web","mobile"]' true .gitignore
check "accepted image findings" true true '["web","mobile"]' true .trivyignore
# git would quote this path without -z, and no rule would match it.
check "quote in a file name" true true '[]' false 'server/a"b.go'

touch packages/api-client/package.json
check "shared package once it is one" false false '["web","mobile","packages/api-client"]' true packages/api-client/src/index.ts
check "client generator reaches the client" false false '["web","mobile","packages/api-client"]' true tools/openapi-gen/package.json
check "web client leaves the shared package alone" false false '["web"]' true web/index.html

if ((failures > 0)); then
  echo "$failures test(s) failed" >&2
  exit 1
fi
echo "changed-areas: all tests passed"
