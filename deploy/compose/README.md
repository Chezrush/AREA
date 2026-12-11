# Compose deployment files

Files that only deployment needs. The development stack is `compose.yaml` at the repository root.

- `db-init.sh`: creates one PostgreSQL role and schema per service. The `db-init` service runs it at every start, so an existing volume does not need to be reset.
