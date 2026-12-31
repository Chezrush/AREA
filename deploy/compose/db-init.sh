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

# Deletes audit entries, which the identity role cannot (audit_events trigger). No login: identity
# takes it with SET ROLE to purge, and does not inherit its privileges. Created before the migrations,
# which grant it the table.
psql -q -v ON_ERROR_STOP=1 <<'SQL'
SELECT 'CREATE ROLE identity_retention NOLOGIN'
  WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'identity_retention') \gexec
GRANT identity_retention TO identity WITH INHERIT FALSE, SET TRUE;
SQL

# Grafana reads the views that the migrations grant to it, never a table. The role always exists, so
# that the grants apply; it can log in only while a password is set.
psql -q -v ON_ERROR_STOP=1 <<'SQL'
SELECT 'CREATE ROLE grafana NOLOGIN'
  WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') \gexec
ALTER ROLE grafana SET default_transaction_read_only = on;
ALTER ROLE grafana SET statement_timeout = '10s';
SQL
if [ -n "${GRAFANA_DB_PASSWORD:-}" ]; then
  ROLE_PASSWORD="$GRAFANA_DB_PASSWORD" psql -q -v ON_ERROR_STOP=1 <<'SQL'
\getenv password ROLE_PASSWORD
SELECT format('ALTER ROLE grafana LOGIN PASSWORD %L', :'password') \gexec
SQL
else
  psql -q -v ON_ERROR_STOP=1 -c 'ALTER ROLE grafana NOLOGIN PASSWORD NULL'
fi

# postgres-exporter reads the server statistics, and no table of a service. Only with its password, so
# that a host without the observability profile gets neither the role nor the extension.
if [ -n "${METRICS_DB_PASSWORD:-}" ]; then
  ROLE_PASSWORD="$METRICS_DB_PASSWORD" psql -q -v ON_ERROR_STOP=1 <<'SQL'
\getenv password ROLE_PASSWORD
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
SELECT 'CREATE ROLE metrics' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'metrics') \gexec
SELECT format('ALTER ROLE metrics LOGIN PASSWORD %L', :'password') \gexec
GRANT pg_monitor TO metrics;
SQL
else
  psql -q -v ON_ERROR_STOP=1 -c "DO \$\$ BEGIN IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'metrics') THEN ALTER ROLE metrics NOLOGIN PASSWORD NULL; END IF; END \$\$"
fi
