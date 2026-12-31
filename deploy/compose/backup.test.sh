#!/usr/bin/env bash
# Tests backup.sh on a throwaway PostgreSQL: the schedule, the retention, and above all that a failure
# leaves the database and the good copies as they were. Run it from the repository root.
# .github/scripts/fresh-start.sh rehearses restore.sh on the whole product.
set -euo pipefail

container=$(docker run --rm --detach --network none --tmpfs /backups \
  -e POSTGRES_USER=area -e POSTGRES_HOST_AUTH_METHOD=trust \
  -e PGHOST=127.0.0.1 -e PGUSER=area -e PGDATABASE=area \
  -e BACKUP_INTERVAL_HOURS=6 -e BACKUP_RETENTION_DAYS=14 \
  -v "$PWD/deploy/compose/backup.sh:/backup.sh:ro" -v "$PWD/deploy/compose/db-init.sh:/db-init.sh:ro" \
  postgres:18-alpine)
trap 'docker rm --force --volumes "$container" >/dev/null' EXIT
run() { docker exec "$container" "$@"; }
sql() { run psql -qAtX -v ON_ERROR_STOP=1 -d "${2:-area}" -c "$1"; }
# Over TCP: the server that initialises the volume listens on its socket only.
for _ in $(seq 60); do run pg_isready -q && break || sleep 0.5; done

failed=0
fail() {
  echo "FAIL $1"
  failed=1
}
# check <name> <expected exit code> <arguments of backup.sh...>
check() {
  local name=$1 want=$2 got=0
  shift 2
  output=$(run sh /backup.sh "$@" 2>&1) || got=$?
  [[ $got == "$want" ]] || fail "$name: exit $got, want $want: $output"
}
copies() { run sh -c "ls /backups | grep -c '^$1' || true"; }
notes() { sql 'SELECT string_agg(body, $$,$$ ORDER BY body) FROM workflow.notes'; }

run env IDENTITY_DB_PASSWORD=x CONNECTOR_DB_PASSWORD=x WORKFLOW_DB_PASSWORD=x ENGINE_DB_PASSWORD=x sh /db-init.sh
# Run again, as on every start of an existing database.
run env IDENTITY_DB_PASSWORD=x CONNECTOR_DB_PASSWORD=x WORKFLOW_DB_PASSWORD=x ENGINE_DB_PASSWORD=x sh /db-init.sh
[[ $(sql "SELECT pg_has_role('identity', 'identity_retention', 'SET') AND NOT pg_has_role('identity', 'identity_retention', 'USAGE')") == t ]] ||
  fail "db-init: identity cannot take the retention role, or inherits it"
sql 'SET ROLE workflow; CREATE TABLE workflow.notes (body text); GRANT SELECT ON workflow.notes TO grafana;
  INSERT INTO workflow.notes VALUES ($$kept$$)'

check "unknown command" 2 destroy
check "no copy yet" 1 restore latest
check "first backup" 0 due
[[ $(copies area-) == 1 ]] || fail "first backup: $(copies area-) copies, want 1"
check "too early" 0 due
[[ $(copies area-) == 1 ]] || fail "too early: $(copies area-) copies, want 1"
[[ $(run sh -c 'stat -c %a /backups/*.dump') == 600 ]] || fail "first backup: readable by others"
good=$(run ls /backups)

# The interval has passed, and one copy has reached the end of the retention.
run sh -c "touch -d '$(run date -u -d "@$(($(date +%s) - 7 * 3600))" '+%Y-%m-%d %H:%M:%S')' /backups/$good
  cp /backups/$good /backups/area-20200101T000000Z.dump && touch -d '2020-01-01 00:00:00' /backups/area-20200101T000000Z.dump"
PGDATABASE_BROKEN=$(run env PGDATABASE=missing sh /backup.sh due 2>&1) && fail "failed backup: exit 0"
[[ $PGDATABASE_BROKEN == *FAILED* ]] || fail "failed backup: not reported"
[[ $(copies area-) == 2 ]] || fail "failed backup: $(copies area-) copies, want the 2 earlier ones"
check "second backup" 0 due
[[ $(copies area-) == 2 ]] || fail "second backup: the expired copy is still there, or a good one is not"
[[ $(copies area-2020) == 0 ]] || fail "second backup: the expired copy is still there"

# Copies that cannot be restored: the data stays. The first one is readable until its data, so it fails
# in the middle of the restore.
sql 'INSERT INTO workflow.notes VALUES ($$later$$)'
sql 'CREATE TABLE workflow.large AS SELECT md5(n::text) FROM generate_series(1, 20000) n'
check "backup of later data" 0 create
large=$(run sh /backup.sh check latest)
sql 'DROP TABLE workflow.large'
run sh -c "head -c \$((\$(wc -c </backups/$large) * 6 / 10)) /backups/$large >/backups/area-20260101T000000Z.dump
  echo text >/backups/area-20260102T000000Z.dump"
check "truncated copy is readable" 0 check area-20260101T000000Z.dump
for copy in area-20260101T000000Z.dump area-20260102T000000Z.dump area-20260103T000000Z.dump ../etc/passwd; do
  check "bad copy $copy" 1 restore "$copy"
  [[ $(notes) == kept,later ]] || fail "bad copy $copy: the data changed"
done
databases() { sql "SELECT count(*) FROM pg_database WHERE datname LIKE 'area\_%'"; }
[[ $(databases) == 0 ]] || fail "bad copy: a database is left over"

# A client stays connected, as Grafana would.
docker exec --detach "$container" psql -d area -c 'SELECT pg_sleep(60)'
check "restore" 0 restore "$good"
[[ $(notes) == kept ]] || fail "restore: found $(notes), want kept"
[[ $(sql "SELECT tableowner || has_table_privilege('grafana', 'workflow.notes', 'SELECT') FROM pg_tables WHERE tablename = 'notes'") == workflowtrue ]] ||
  fail "restore: owner or privileges lost"

[[ $(databases) == 0 ]] || fail "restore: a database is left over"

# The replaced data was copied, and "latest" is now the restored data.
replaced=$(run sh -c 'ls /backups | grep ^replaced- | tail -n 1')
check "latest" 0 restore latest
[[ $(notes) == kept ]] || fail "latest: found $(notes), want kept"
check "undo" 0 restore "$replaced"
[[ $(notes) == kept,later ]] || fail "undo: found $(notes), want kept,later"

# A damaged database: pg_dump fails, the copy is restored all the same, and the damaged data is kept.
run sh -c 'mkdir /broken && printf "#!/bin/sh\nexit 1\n" >/broken/pg_dump && chmod +x /broken/pg_dump'
files=$(run ls /backups)
output=$(run sh -c "PATH=/broken:\$PATH sh /backup.sh restore $good" 2>&1) || fail "damaged database: $output"
[[ $(notes) == kept ]] || fail "damaged database: found $(notes), want kept"
kept=$(sql "SELECT datname FROM pg_database WHERE datname LIKE 'area\_kept\_%'")
[[ $(sql 'SELECT count(*) FROM workflow.notes' "$kept") == 2 && $output == *"$kept"* ]] ||
  fail "damaged database: the replaced data is not kept"
[[ $(run ls /backups) == "$files" ]] || fail "damaged database: the copies changed"

# A server that lost everything, roles included.
sql 'DROP DATABASE area WITH (FORCE)' postgres
sql "DROP DATABASE $kept" postgres
sql 'DROP ROLE identity, identity_retention, connector, workflow, engine, grafana' postgres
check "empty server" 0 restore "$good"
[[ $(notes) == kept ]] || fail "empty server: found $(notes), want kept"

[[ $failed == 0 ]] && echo "backup.sh: all cases pass"
exit "$failed"
