#!/bin/sh
# Creates one role and one schema per service (code contract, section 1: data ownership).
# Run by the db-init Compose service at every start: each statement is safe to run again, so an
# existing database volume gets new roles and changed passwords without being reset.
set -eu

for service in identity connector workflow engine; do
  upper=$(echo "$service" | tr '[:lower:]' '[:upper:]')
  eval "password=\${${upper}_DB_PASSWORD:?${upper}_DB_PASSWORD is required}"
  # The password goes through the environment: a psql argument would show in the process list.
  ROLE_PASSWORD="$password" psql -q -v ON_ERROR_STOP=1 -v role="$service" <<'SQL'
\getenv password ROLE_PASSWORD
SELECT format('CREATE ROLE %I', :'role')
  WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'role') \gexec
SELECT format('ALTER ROLE %I LOGIN PASSWORD %L', :'role', :'password') \gexec
SELECT format('CREATE SCHEMA IF NOT EXISTS %I AUTHORIZATION %I', :'role', :'role') \gexec
SELECT format('ALTER ROLE %I SET search_path = %I', :'role', :'role') \gexec
SQL
done
