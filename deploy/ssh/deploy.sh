#!/usr/bin/env bash
# Deploys the images of one commit to one environment of the host, over SSH (ADR 0008). Nothing is
# built there. The Compose files are those of the deployed commit, so an older SHA is a rollback
# (database migrations are not undone). Run it from a clone.
#
# A release that does not start or does not answer is replaced by the one that ran before it, and the
# script still exits with an error.
#
#   deploy/ssh/deploy.sh <staging|production> <full commit SHA>
#
# Environment: DEPLOY_HOST (required), DEPLOY_USER (default: deploy), DEPLOY_SSH_KEY_FILE and
# DEPLOY_KNOWN_HOSTS_FILE (default: the SSH configuration of the caller).
set -euo pipefail

usage="usage: deploy.sh <staging|production> <full commit SHA>"
environment=${1:?$usage}
sha=${2:?$usage}
[[ $environment == staging || $environment == production ]] || { echo "$usage" >&2; exit 2; }
[[ $sha =~ ^[0-9a-f]{40}$ ]] || { echo "$usage" >&2; exit 2; }
: "${DEPLOY_HOST:?set DEPLOY_HOST}"
# shellcheck source=deploy/ssh/connection.sh
source "$(dirname "${BASH_SOURCE[0]}")/connection.sh"
directory=/opt/area/$environment

proxy_config=$(git rev-parse "$sha:deploy/traefik")
paths=(compose.yaml compose.prod.yaml deploy/compose deploy/traefik)
# A commit from before the prompts has none, and git archive refuses a missing path.
if git cat-file -e "$sha:prompts" 2>/dev/null; then
  paths+=(prompts)
fi
# The files land in next/: the running release keeps its own until its images are pulled.
git archive "$sha" "${paths[@]}" |
  ssh "${options[@]}" "$target" "rm -rf $directory/next && mkdir $directory/next && tar -x -C $directory/next"

ssh "${options[@]}" "$target" bash -s -- "$environment" "$sha" "$proxy_config" <<'REMOTE'
set -euo pipefail

compose() {
  docker compose --project-name "$project" --project-directory . \
    --env-file .env --env-file "$release" "${files[@]}" "$@"
}

# Starts the release whose files are in place, then checks that the product answers. Container health
# is not enough: the web page and the catalogue cross the proxy, the web server, the gateway and
# connector, and /health reports every internal service and the database. The first connections of a
# new stack are cold: try again.
start() {
  local attempt path answered
  compose up --detach --no-build --wait --wait-timeout 180 --remove-orphans || return 1
  for attempt in 1 2 3 4 5; do
    ((attempt == 1)) || sleep 3
    answered=true
    for path in / /api/about.json /api/health; do
      if ! compose exec -T web wget -q -T 10 -O /dev/null "http://edge$path" </dev/null; then
        answered=false
        break
      fi
    done
    [[ $answered == false ]] || return 0
  done
  echo "$path does not answer 200" >&2
  return 1
}

# A function, so that bash has read the whole script before a command can read its standard input.
main() {
  cd "/opt/area/$1"
  [[ -f .env ]] || { echo "missing $PWD/.env: see docs/en/deployment.md" >&2; exit 1; }
  # restore.sh takes the same lock.
  exec 9>lock
  flock -w 600 9 || { echo "a restore or another deployment is still running" >&2; exit 1; }
  printf 'AREA_ENVIRONMENT=%s\nAREA_SHA=%s\nAREA_PROXY_CONFIG=%s\n' "$1" "$2" "$3" >release.env.next
  project=area-$1
  release=release.env.next
  files=(-f next/compose.yaml -f next/compose.prod.yaml)
  compose pull --quiet

  # "deploying" is there from the change of the files until a release answers. When it is left over, the
  # last deployment was interrupted or broken: previous/ still holds the last release that answered.
  if [[ ! -e deploying ]]; then
    rm -rf previous
    if [[ -f release.env ]]; then
      mkdir previous
      cp -R release.env compose.yaml compose.prod.yaml deploy previous/
      # The running release may be older than the prompts.
      [[ ! -d prompts ]] || cp -R prompts previous/
    fi
  fi
  touch deploying
  cp -R next/. .
  rm -rf next
  mv release.env.next release.env
  release=release.env
  files=(-f compose.yaml -f compose.prod.yaml)
  if start; then
    rm deploying
    return
  fi

  compose ps --all >&2 || true
  if [[ ! -d previous ]]; then
    echo "$1: $2 failed, and no earlier release can be put back" >&2
    exit 1
  fi
  cp -R previous/. .
  back=$(sed -n 's/^AREA_SHA=//p' release.env)
  if start; then
    rm deploying
    echo "$1: $2 failed, the previous release $back is back" >&2
  else
    compose ps --all >&2 || true
    echo "$1: $2 failed, and the previous release $back does not answer either" >&2
  fi
  exit 1
}
main "$@"
REMOTE

echo "$environment runs $sha"
