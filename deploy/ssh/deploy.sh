#!/usr/bin/env bash
# Deploys the images of one commit to one environment of the host, over SSH (ADR 0008). Nothing is
# built there. The Compose files are those of the deployed commit, so an older SHA is a rollback
# (database migrations are not undone). Run it from a clone.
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

options=(-o BatchMode=yes -o ConnectTimeout=15)
if [[ -n ${DEPLOY_SSH_KEY_FILE:-} ]]; then
  options+=(-i "$DEPLOY_SSH_KEY_FILE" -o IdentitiesOnly=yes)
fi
if [[ -n ${DEPLOY_KNOWN_HOSTS_FILE:-} ]]; then
  options+=(-o "UserKnownHostsFile=$DEPLOY_KNOWN_HOSTS_FILE" -o StrictHostKeyChecking=yes)
fi
target=${DEPLOY_USER:-deploy}@$DEPLOY_HOST
directory=/opt/area/$environment

proxy_config=$(git rev-parse "$sha:deploy/traefik")
# The files land in next/: the running release keeps its own until its images are pulled.
git archive "$sha" compose.yaml compose.prod.yaml deploy/compose/db-init.sh deploy/traefik |
  ssh "${options[@]}" "$target" "rm -rf $directory/next && mkdir $directory/next && tar -x -C $directory/next"

ssh "${options[@]}" "$target" bash -s -- "$environment" "$sha" "$proxy_config" <<'REMOTE'
set -euo pipefail
cd "/opt/area/$1"
[[ -f .env ]] || { echo "missing $PWD/.env: see docs/en/deployment.md" >&2; exit 1; }
printf 'AREA_ENVIRONMENT=%s\nAREA_SHA=%s\nAREA_PROXY_CONFIG=%s\n' "$1" "$2" "$3" >release.env.next
project=area-$1
release=release.env.next
files=(-f next/compose.yaml -f next/compose.prod.yaml)
compose() {
  docker compose --project-name "$project" --project-directory . \
    --env-file .env --env-file "$release" "${files[@]}" "$@"
}
compose pull --quiet
cp -R next/. .
rm -rf next
mv release.env.next release.env
release=release.env
files=(-f compose.yaml -f compose.prod.yaml)
if ! compose up --detach --no-build --wait --wait-timeout 180 --remove-orphans; then
  compose ps --all >&2
  exit 1
fi
# Container health does not say that the product answers: /health reports every internal service and
# the database. Its deadline is short and the first connections of a new stack are cold: try again.
attempt=1
until compose exec -T web wget -q -O /dev/null http://edge/api/health; do
  if ((attempt == 5)); then
    echo "/api/health does not answer 200" >&2
    compose ps --all >&2
    exit 1
  fi
  ((attempt += 1))
  sleep 3
done
REMOTE

echo "$environment runs $sha"
