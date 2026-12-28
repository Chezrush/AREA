#!/usr/bin/env bash
# Starts the product as someone who has just cloned the repository does, with nothing but the example
# files, then checks that it answers. Run it from the root of a clone without .env files: it refuses
# to overwrite one. Then it rehearses the loss of the database: back up, destroy, restore. It removes the stack, its volumes and the files it created. Used by ci.yml.
set -euo pipefail

export COMPOSE_PROJECT_NAME=area-fresh
created=()
cleanup() {
  code=$?
  if ((code != 0 && ${#created[@]} > 0)); then
    docker compose ps --all || true
    docker compose logs --tail 40 || true
  fi
  docker compose down --volumes --remove-orphans || true
  rm -f ${created[@]+"${created[@]}"}
  exit "$code"
}

for example in .env.example server/cmd/*/.env.example; do
  [[ ! -e ${example%.example} ]] || { echo "${example%.example} exists: use a fresh clone" >&2; exit 1; }
done
trap cleanup EXIT
for example in .env.example server/cmd/*/.env.example; do
  cp "$example" "${example%.example}"
  created+=("${example%.example}")
done

# A variable that Compose needs and .env.example lacks is an error, or a warning when it has no
# default: neither is accepted.
if ! warnings=$(docker compose config --quiet 2>&1) || [[ -n $warnings ]]; then
  echo "::error::.env.example does not configure compose.yaml: $warnings"
  exit 1
fi

docker compose up --build --detach --wait --wait-timeout 180
base=http://localhost:$(docker compose port traefik 80 | sed 's/.*://')
answers() {
  for path in / /api/health /api/about.json; do
    curl --fail --silent --show-error --output /dev/null --retry 5 --retry-delay 3 --retry-all-errors "$base$path"
    echo "$path answers"
  done
}
sql() { docker compose exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -v ON_ERROR_STOP=1 -qAt -d "$1" -c "$2"' _ "$@"; }
accounts() { sql area "SELECT count(*) FROM identity.users WHERE email = 'backup@example.com'"; }
answers

curl --fail --silent --show-error --output /dev/null --json \
  '{"email":"backup@example.com","password":"a long enough password"}' "$base/api/v1/auth/register"
[[ $(accounts) == 1 ]]
docker compose exec -T backup sh /backup.sh create
sql postgres 'DROP DATABASE area WITH (FORCE)'
if curl --fail --silent --output /dev/null "$base/api/health"; then
  echo "::error::/api/health answers without a database" && exit 1
fi
restored() {
  bash deploy/compose/restore.sh latest
  [[ $(accounts) == 1 ]] || { echo "::error::the account is not back after the restore" && exit 1; }
  answers
}
restored
# The same with a database that is still there, but lost its data.
sql area 'TRUNCATE identity.users CASCADE'
restored
