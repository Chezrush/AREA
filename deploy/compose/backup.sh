#!/bin/sh
# shellcheck shell=busybox
# Backs up and restores the database (docs/en/backups.md). Runs in the backup service of Compose, which
# starts this file again every five minutes.
#
#   backup.sh due              back up, unless a copy is younger than BACKUP_INTERVAL_HOURS
#   backup.sh create           back up now
#   backup.sh list             list the copies, oldest first
#   backup.sh check <copy>     print the name of a copy ("latest" or a file name) after reading it
#   backup.sh restore <copy>   replace the database by a copy; restore.sh stops the services first
#
# Environment: PGHOST, PGUSER, PGPASSWORD, PGDATABASE, BACKUP_INTERVAL_HOURS, BACKUP_RETENTION_DAYS.
set -eu
umask 077 # The copies hold e-mail addresses and password hashes.

directory=${BACKUP_DIRECTORY:-/backups}

# dump <prefix>: a copy gets its final name only once it is complete and readable.
dump() {
  local name partial
  name=$1-$(date -u +%Y%m%dT%H%M%SZ).dump
  # Two copies of the same second: the second one would replace the first.
  while [ -e "$directory/$name" ]; do
    sleep 1
    name=$1-$(date -u +%Y%m%dT%H%M%SZ).dump
  done
  partial=$(mktemp "$directory/partial-XXXXXX") || return 1
  if ! pg_dump --format=custom --file="$partial" || ! pg_restore --list "$partial" >/dev/null; then
    rm -f "$partial"
    echo "backup: FAILED, no copy was made" >&2
    return 1
  fi
  mv "$partial" "$directory/$name" || return 1
  echo "backup: $name, $(wc -c <"$directory/$name") bytes"
}

create() {
  # "return": set -e does nothing when the caller tests the result. A backup that keeps failing never
  # deletes the last good copies.
  dump area || return 1
  find "$directory" -type f -name '*.dump' -mmin "+$((BACKUP_RETENTION_DAYS * 1440))" -delete
  find "$directory" -type f -name 'partial-*' -mmin +1440 -delete # Left by a container that was killed.
}

due() {
  local recent
  recent=$(find "$directory" -type f -name 'area-*.dump' -mmin "-$((BACKUP_INTERVAL_HOURS * 60))")
  [ -n "$recent" ] || create
}

list() {
  find "$directory" -type f -name '*.dump' | sed 's#.*/##' | sort -t - -k 2
}

check() {
  local name=$1
  # "latest" is a scheduled copy, never the state that an earlier restore replaced.
  [ "$name" != latest ] || name=$(list | grep '^area-' | tail -n 1)
  case $name in
    '' | */*) echo "backup: no such copy" >&2; return 1 ;;
  esac
  if ! pg_restore --list "$directory/$name" >/dev/null; then
    echo "backup: $name is missing or unreadable" >&2
    return 1
  fi
  echo "$name"
}

admin() { psql -q -X -A -t -v ON_ERROR_STOP=1 -v database="$PGDATABASE" "$@" -d postgres; }

restore() {
  local copy exists role id new old keep
  copy=$(check "$1")
  # Names of this run only: a second restore at the same time makes one of the two fail, and never puts
  # an empty database in place.
  id=$(cut -c 1-8 /proc/sys/kernel/random/uuid)
  new=area_restoring_$id
  old=area_replaced_$id
  keep=false
  exists=$(echo "SELECT 1 FROM pg_database WHERE datname = :'database';" | admin)
  if [ -n "$exists" ] && ! dump replaced; then
    # A damaged database cannot be copied, and this is when a restore is needed most.
    old=area_kept_$id
    keep=true
  fi

  # A new server has no role yet. db-init gives them their password when the stack starts.
  for role in identity identity_retention connector workflow engine grafana metrics; do
    echo "SELECT 'CREATE ROLE $role NOLOGIN'
      WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '$role') \\gexec" | admin
  done

  # The copy fills a new database, which takes the place of the current one only once it is complete.
  admin -v new="$new" <<'SQL'
SELECT format('DROP DATABASE %I WITH (FORCE)', datname) FROM pg_database
  WHERE datname LIKE 'area\_restoring\_%' OR datname LIKE 'area\_replaced\_%' \gexec
CREATE DATABASE :"new";
SQL
  if ! pg_restore --exit-on-error --single-transaction --dbname="$new" "$directory/$copy"; then
    echo 'DROP DATABASE :"new" WITH (FORCE);' | admin -v new="$new"
    echo "backup: $copy could not be restored, the database did not change" >&2
    return 1
  fi
  psql -q -X -v ON_ERROR_STOP=1 -d "$new" -c ANALYZE
  if [ -n "$exists" ]; then
    admin -v new="$new" -v old="$old" <<'SQL'
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = :'database' \g /dev/null
BEGIN;
ALTER DATABASE :"database" RENAME TO :"old";
ALTER DATABASE :"new" RENAME TO :"database";
COMMIT;
SQL
  else
    echo 'ALTER DATABASE :"new" RENAME TO :"database";' | admin -v new="$new"
  fi
  echo "backup: $copy is restored"

  # The copy is in place: nothing below makes the restore fail.
  if $keep; then
    echo "backup: the replaced data could not be copied, it stays in the database $old" >&2
  elif [ -n "$exists" ]; then
    echo 'DROP DATABASE :"old" WITH (FORCE);' | admin -v old="$old" ||
      echo "backup: the next restore deletes the database $old" >&2
  fi
  # So that "latest" means the restored data, and not the data that was just replaced.
  create || true
}

# In braces: the shell reads all of it first, and a deployment may replace this file meanwhile.
{
  case ${1:-} in
    due | create | list) "$1" ;;
    check | restore) "$1" "${2:?usage: backup.sh $1 <latest|file name>}" ;;
    *) echo "usage: backup.sh due|create|list|check <copy>|restore <copy>" >&2; exit 2 ;;
  esac
  exit
}
