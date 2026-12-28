#!/usr/bin/env bash
# Restores a backup in one command: stops the services that write, replaces the database, starts the
# stack again (docs/en/backups.md). Run it from the directory of the Compose files.
#
#   deploy/compose/restore.sh <latest|file name>
#
# On a deployed environment, deploy/ssh/restore.sh runs it with the variables Compose needs there.
set -euo pipefail

copy=${1:?usage: restore.sh <latest|file name>}

backup() { docker compose run --rm --no-deps -T --entrypoint /bin/sh backup /backup.sh "$@" </dev/null; }

docker compose up --detach --wait postgres
# Read before anything stops: a wrong name costs no downtime.
copy=$(backup check "$copy")

# Whatever happens from here, even a closed terminal, the product starts again. db-init and the
# migrations run first, so an older copy gets the current schema.
finish() {
  local result=$?
  trap '' HUP INT TERM PIPE
  docker compose up --detach --no-build --wait --wait-timeout 180 || result=1
  if ((result != 0)); then
    echo "The restore FAILED: see above. The database is the one it had or the whole copy, never a mix." >&2
  else
    echo "The product runs on $copy."
  fi
  exit "$result"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM PIPE

echo "Restoring $copy: the product is stopped meanwhile."
docker compose stop gateway identity connector workflow engine-api engine-scheduler engine-worker backup
backup restore "$copy"
