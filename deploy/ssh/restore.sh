#!/usr/bin/env bash
# Lists or restores the database backups of one environment of the host, over SSH (docs/en/backups.md).
#
#   deploy/ssh/restore.sh <staging|production> list
#   deploy/ssh/restore.sh <staging|production> <latest|file name>
#
# Environment: that of deploy.sh.
set -euo pipefail

usage="usage: restore.sh <staging|production> <list|latest|file name>"
environment=${1:?$usage}
copy=${2:?$usage}
[[ $environment == staging || $environment == production ]] || { echo "$usage" >&2; exit 2; }
[[ $copy =~ ^(list|latest|(area|replaced)-[0-9]{8}T[0-9]{6}Z\.dump)$ ]] || { echo "$usage" >&2; exit 2; }
: "${DEPLOY_HOST:?set DEPLOY_HOST}"
# shellcheck source=deploy/ssh/connection.sh
source "$(dirname "${BASH_SOURCE[0]}")/connection.sh"

ssh "${options[@]}" "$target" bash -s -- "$environment" "$copy" <<'REMOTE'
set -euo pipefail
main() {
  cd "/opt/area/$1"
  export COMPOSE_PROJECT_NAME=area-$1 COMPOSE_FILE=compose.yaml:compose.prod.yaml COMPOSE_ENV_FILES=.env,release.env
  if [[ $2 == list ]]; then
    docker compose run --rm --no-deps -T --entrypoint /bin/sh backup /backup.sh list </dev/null
    return
  fi

  # deploy.sh takes the same lock: it would start the services again in the middle of the restore.
  exec 9>lock
  flock -n 9 || { echo "a deployment or another restore is running" >&2; exit 1; }
  # Apart from this connection: when it is lost, the restore still ends and the product starts again.
  : >restore.log
  setsid bash deploy/compose/restore.sh "$2" >restore.log 2>&1 </dev/null &
  local restore=$! result=0
  tail -n +1 -f restore.log 9>&- &
  local output=$!
  disown "$output"
  wait "$restore" || result=$?
  sleep 1 # The last lines.
  kill "$output" 2>/dev/null || true # It has already ended when the connection is lost.
  exit "$result"
}
main "$@"
REMOTE
