# Compose deployment files

Files that only deployment needs. The development stack is `compose.yaml` at the repository root.

- `db-init.sh`: creates one PostgreSQL role and schema per service, the `identity_retention` role, which alone deletes audit entries, and the `grafana` role, which reads the run views and no table (`GRAFANA_DB_PASSWORD`; without it the role cannot log in). The `db-init` service runs it at every start, so an existing volume does not need to be reset. With `METRICS_DB_PASSWORD`, it also enables `pg_stat_statements` and creates the `metrics` role (`pg_monitor`) of `postgres-exporter`.
- `backup.sh` and `restore.sh`: the copies of the database, made by the `backup` service, and the command that restores one ([`docs/en/backups.md`](../../docs/en/backups.md)).
