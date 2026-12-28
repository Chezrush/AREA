# Backups

The `backup` service of [`compose.yaml`](../../compose.yaml) copies the PostgreSQL database on a schedule, in
development and on a server. One command restores a copy.

| What | Value |
| --- | --- |
| Schedule | One copy every 6 hours (`BACKUP_INTERVAL_HOURS`), and one when the stack starts without a recent copy |
| **Worst-case data loss** | **6 hours**, plus the 5 minutes between two checks and the time of the copy |
| Retention | 14 days (`BACKUP_RETENTION_DAYS`); old copies are deleted only after a new one succeeds |
| Content | The whole database: accounts, connections, workflows, runs and queued jobs |
| Location in development | The `backups` volume. `docker compose down --volumes` deletes it with the database |
| Location on a server | `/opt/area/backups/<environment>` on the disk of the host, outside every volume |

A copy is a `pg_dump` file named after its UTC time, such as `area-20261227T060000Z.dump`. It gets this name
only once `pg_dump` has succeeded and `pg_restore` can read its table of contents.

## Restore

In development:

```sh
make backup                                        # copy now
docker compose exec backup sh /backup.sh list      # list the copies
make restore BACKUP=latest                         # or the name of a copy
```

On a server, from a clone:

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/restore.sh production list
DEPLOY_HOST=<VPS address> deploy/ssh/restore.sh production area-20261227T060000Z.dump
```

[`restore.sh`](../../deploy/compose/restore.sh) reads the table of contents of the copy, stops the services
that write, restores and starts the stack again, even after a failure. The product is unavailable meanwhile: about
20 seconds with an almost empty database on a development machine, more with more data.

- **The copy fills a new database**, which replaces the current one only once it is complete. When it cannot be
  restored, the data does not change and the product starts again on it.
- **The replaced data is copied first**, as `replaced-<time>.dump`: restore that file to undo. `latest` never
  means one of these.
- **A damaged database is replaced all the same.** When it cannot be copied, it stays on the server under the
  name `area_kept_<id>`, which the command prints. Delete it by hand once it is no longer useful.
- **The restored data is copied at the end**, so `latest` then means it.
- **The schedule keeps copying after an incident**, and copies an empty database as soon as the stack starts on a
  lost volume. `latest` may then lack the data: list the copies and name one from before the incident.
- **An older copy works with the current release**: the migrations run when the stack starts. A copy made by a
  *newer* release than the one that runs is not supported.
- **Reactions can run twice.** The product forgets what it did after the copy: an event detected since then can
  start its workflow again, and a job queued in the copy runs again.
- **What was deleted since the copy comes back**: accounts, sessions that were closed. Delete those accounts again.
- **Some connections must be made again**: a service that replaces its refresh token at each use refuses the
  older one of the copy.

On a server, a restore and a deployment wait for or refuse each other. A restore works after a deployment that
failed, which is when it is needed. When the SSH connection is lost, it goes on: its output is in
`/opt/area/<environment>/restore.log`.

## Rehearse

CI does it on every change of the server or of the deployment, in the job `Start from a fresh clone`
([`fresh-start.sh`](../../.github/scripts/fresh-start.sh)): it creates an account, copies the database, destroys
it, restores the copy and finds the account again. Other tests cover the copies that cannot be restored
([`backup.test.sh`](../../deploy/compose/backup.test.sh)). By hand, on a development stack with an account and a workflow:

```sh
make backup
docker compose exec postgres psql -U area -d postgres -c 'DROP DATABASE area WITH (FORCE)'
make restore BACKUP=latest
```

Between the last two commands, `/api/health` answers `503`. After them, log in: the workflows and their runs are
back.

## What protects the copies

- The OAuth tokens and secrets of the connections are encrypted in the database, so in the copies too. The key,
  `CONNECTOR_TOKEN_KEY`, is in `.env` and never in a copy. **Keep `.env` somewhere else as well**: without the key,
  a restored product works, but every user must connect their services again. The same goes for
  `IDENTITY_TOTP_KEY`, which encrypts the TOTP secrets ([second factor](second-factor.md)).
- Passwords are argon2id hashes, and sessions and confirmation links are digests.
- **The rest is readable**: e-mail addresses, workflows and the data of the runs. Only the administrator of the
  host can read the files (mode `600`).
- An account deleted by its user stays in the copies until the end of the retention.

## Limits

- **The copies of a server are on the same disk as its database.** They cover a mistake, a bad migration or a lost
  volume, not the loss of the host. Nothing sends them elsewhere yet.
- Nothing alerts when a backup fails. The log says it (`docker compose logs backup`), and the service tries again
  five minutes later.
- **A release up to v0.2.0 has no `backup` service.** Going back to one stops the copies and removes the restore
  command; the files stay in `/opt/area/backups`.
- `.env` and the Android APK are not copied. Redis holds only caches and rate limits.
