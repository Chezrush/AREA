#!/usr/bin/env bash
# Decides which jobs of .github/workflows/ci.yml must run.
#
# Reads the changed paths on stdin, each ended by a NUL byte (git diff -z), and prints GitHub Actions
# outputs.
# With --all, every area counts as changed (pushes to main).
# Run it from the repository root: a TypeScript package is listed only once it has a package.json.
set -euo pipefail
shopt -s nullglob

server=false
images=false
web=false
mobile=false
clients=false # anything both clients depend on
everything=false

if [[ ${1:-} == --all ]]; then
  everything=true
else
  while IFS= read -r -d '' path; do
    case $path in
      # A change to the CI itself must be proven by every job.
      .github/workflows/* | .github/actions/* | .github/scripts/* | .mise.toml) everything=true ;;
      # The generated-code checks and Biome read it.
      .gitignore) everything=true ;;
      # The image scans read it.
      .trivyignore) everything=true ;;
      # The clients are generated from the API contract.
      server/api/*) server=true images=true clients=true ;;
      # The public pages of the web client describe the services and the templates.
      server/internal/connector/providers/*/manifest.yaml | server/templates/*.json)
        server=true images=true web=true
        ;;
      server/*) server=true images=true ;;
      # The identity library is built into the server images.
      authkit/* | go.mk) server=true images=true ;;
      # The server tests read the prompts and Compose mounts them.
      prompts/*) server=true images=true ;;
      deploy/* | compose*.yaml | .env.example) images=true ;;
      packages/* | tools/* | package.json | pnpm-lock.yaml | pnpm-workspace.yaml | biome.json* | tsconfig*.json | .npmrc)
        clients=true
        ;;
      web/* | .dockerignore) web=true ;;
      mobile/*) mobile=true ;;
    esac
  done
fi

if [[ $everything == true ]]; then
  server=true images=true clients=true
fi
if [[ $clients == true ]]; then
  web=true mobile=true
fi

packages=()
for dir in web mobile packages/*; do
  [[ -f $dir/package.json ]] || continue
  case $dir in
    web) [[ $web == true ]] || continue ;;
    mobile) [[ $mobile == true ]] || continue ;;
    *) [[ $clients == true ]] || continue ;;
  esac
  packages+=("\"$dir\"")
done

web_image=false
if [[ $web == true && -f web/Dockerfile ]]; then
  web_image=true
fi

echo "server=$server"
echo "images=$images"
(IFS=, && echo "typescript=[${packages[*]-}]")
echo "web_image=$web_image"
