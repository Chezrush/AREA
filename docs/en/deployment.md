# Deployment

Staging and production run on one VPS, behind the Traefik that the host already has, with the images
that `main` published ([ADR 0008](adr/0008-image-publication-and-deployment.md)). Each one is a
Compose project in `/opt/area/<environment>`, with its own database, volumes and secrets. Nothing is
built on the host.

The host needs Docker with Compose 2.24.4 or later, and a Traefik that listens on 80 and 443, reads
Docker labels, has an external network `proxy`, an entry point `websecure` and a certificate resolver
`le`. It must be 3.3 or later.

## Prepare an environment, once

1. **DNS**: an `A` record of the host name to the VPS. Behind the Cloudflare proxy, set the TLS mode
   to "Full (strict)".
2. **Resend**: verify the sending domain (SPF and DKIM records), then create an API key with the
   "sending access" permission.
3. **Directory**, on the host:

   ```sh
   sudo install -d -o deploy -g deploy /opt/area /opt/area/staging /opt/area/production
   ```

4. **Registry**: the packages are private. As `deploy`, `docker login ghcr.io` with a token that has
   `read:packages` only.
5. **Secrets**: copy [`init-env.sh`](../../deploy/ssh/init-env.sh) to the host, then run it as `deploy`
   in the directory of the environment. It writes `.env` with new keys and passwords, readable by its owner
   only, and never replaces one.

   ```sh
   cd /opt/area/staging
   bash ~/init-env.sh <host name> <sender address>
   ```

   Then set `RESEND_API_KEY` in `.env`. Keep a copy of the whole `.env` outside the host: without
   `CONNECTOR_TOKEN_KEY` the stored third-party tokens cannot be read, without `IDENTITY_TOTP_KEY` the
   TOTP secrets cannot, and a new `POSTGRES_PASSWORD` does not open the existing database.

   An environment set up before `IDENTITY_TOTP_KEY` existed does not deploy until it is added, once:

   ```sh
   printf 'IDENTITY_TOTP_KEY=%s\n' "$(openssl rand -base64 32)" >>.env
   ```
6. **Providers**: put the client ids and secrets in `env/connector.env`, with the names of
   [`server/cmd/connector/.env.example`](../../server/cmd/connector/.env.example), and register
   `https://<host name>/api/v1/oauth/callback` as a redirect URI at each provider. The other optional
   variables of a service go in `env/<service>.env`. Once the mobile app connects services, set
   `CONNECTOR_MOBILE_RETURN_URLS` there to its verified `https` link only: any app of a phone can claim the
   default, `area://services` ([why](architecture/README.md)).

## Client addresses

Login and registration are limited per client address, which the gateway reads from
`X-Forwarded-For`. By default it expects two proxies, the one of the host and `edge`
(`AREA_PROXY_HOPS=2`), and the proxy of the host must not trust the header of just anyone, which is
the default of Traefik. Behind the Cloudflare proxy, the address seen this way is that of a
Cloudflare server, shared by many users: list the Cloudflare ranges in
`forwardedHeaders.trustedIPs` of the `websecure` entry point of the host, then set
`AREA_PROXY_HOPS=3` in `.env`.

After deploying, check the `client_ip` of the `authentication attempt` lines of the gateway: it is
the address that is counted.

Known limits:

- Behind Cloudflare, the counted address is one of Cloudflare's until the proxy of the host trusts
  its ranges, so many users share one limit. Meanwhile, raise `GATEWAY_LOGIN_IP_LIMIT` and
  `GATEWAY_REGISTER_IP_LIMIT` (and `GATEWAY_CONFIRM_IP_LIMIT`, `GATEWAY_SECOND_STEP_IP_LIMIT`,
  `GATEWAY_TOTP_CONFIRM_IP_LIMIT`) in `env/gateway.env` if needed.
- `AREA_PROXY_HOPS=3` without that change on the host puts everyone in one bucket: the header then
  holds fewer addresses than expected, and the gateway counts the address of `edge`.
- IPv6 addresses are counted per /64, and one /48 holds 65,536 of them.
- Another container on the shared `proxy` network can reach `edge` and forge `X-Forwarded-For`.

## Connect GitHub Actions, once

Do it in this order: whoever can push a `v*` tag, or start a job of an environment that is not limited to
its references, can read the key. First apply the two rulesets of `.github/rulesets/`
([continuous integration](ci.md)), then create the environments with their references, then add the
secrets. Only the repository administrator can.

The two GitHub environments use "Selected branches and tags" as their deployment policy. A job reads the secrets of its
environment only, and only from the references listed here:

| Environment | Runs from | Protected by |
| --- | --- | --- |
| `staging` | `main` and tags `v*.*.*` | the protection of `main`, and only an administrator can create a `v*` tag |
| `production` | `main` and tags `v*.*.*` | the same |

Each one holds three secrets and one variable:

| Name | Value |
| --- | --- |
| `DEPLOY_HOST` (secret) | Address of the host. A secret, so that logs hide it |
| `DEPLOY_SSH_KEY` (secret) | Private key made for GitHub Actions only (`ssh-keygen -t ed25519`). Its public key is in `~deploy/.ssh/authorized_keys`, after the word `restrict` |
| `DEPLOY_KNOWN_HOSTS` (secret) | The `known_hosts` line of the host, checked against the fingerprint read on the host itself |
| `PUBLIC_URL` (variable) | Address of the product, shown next to the deployment |

The `deploy` account is in the `docker` group, which gives full control of the host: whoever holds the
key controls it. To revoke it, delete its line in `authorized_keys`, then replace the secret.

## Deploy

| When | What is deployed | By |
| --- | --- | --- |
| A pull request is merged into `main` | Its commit, to staging, once its six images are published | [`images.yml`](../../.github/workflows/images.yml) |
| A tag `vX.Y.Z` is pushed | The images of the tagged commit, to production, once the GitHub Release exists, and its Android APK, to both | [`release.yml`](../../.github/workflows/release.yml) |
| Someone starts `redeploy` | An earlier release and its APK, to either one | [`redeploy.yml`](../../.github/workflows/redeploy.yml) |

All three run [`deploy.sh`](../../deploy/ssh/deploy.sh). Two deployments of one environment never run
together (an APK can be sent during one: it touches nothing else), and staging ignores a commit that is no longer the last one of `main`.

The script sends the Compose files of the commit, pulls its images, starts the stack and waits for the
health checks of the containers. Then it asks the product, through its own proxy, for the web page,
`/api/about.json` and `/api/health`, up to five times, 3 s apart.

- **The pull fails**: the running release and its files are left as they were.
- **The release does not start or does not answer**: the release that ran before is started again with
  its own files, and the job fails with a message that names both commits. The web page and the
  catalogue are enough to detect a broken release, without `/api/health`.
- **Same commit twice**: nothing changes.

The Android APK does not follow the commits of `main`, only the releases.
[`publish-apk.sh`](../../deploy/ssh/publish-apk.sh) sends the one attached to the GitHub Release to the `apk`
volume, which `web` serves on `/download/area.apk`: on production after the deployment, on staging without a
deployment. It replaces the previous file only once its checksum is right, and nothing restarts. A release
without an APK (`v0.1.0`) leaves the file as it is.

Check it from outside: `curl https://<host name>/api/health` answers `200`.

To deploy without GitHub Actions, from a clone that has the commit, while no workflow deploys to the same
environment:

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/deploy.sh staging "$(git rev-parse origin/main)"
DEPLOY_HOST=<VPS address> deploy/ssh/publish-apk.sh staging area-vX.Y.Z.apk
```

## Roll back

**Actions > redeploy > Run workflow**, with the tag of the release and the environment, or:

```sh
gh workflow run redeploy.yml -f tag=vX.Y.Z -f environment=production
```

A tag that does not exist fails before anything is deployed. The next merge into `main` replaces a
release put back on staging, but its APK stays until the next release. The APK comes after the deployment: when
only the APK fails, the job is red, its message says so, and the release runs.

**Database migrations are never undone**, by this workflow or by the automatic return to the previous
release. Every migration must therefore leave a schema that the previous release can still use: add
first, and remove a column or a table only in a release after the one that stopped using it. When a
migration has damaged the data, [restore a backup](backups.md#restore).

## On the host

`release.env` names the commit that runs, and `previous/` the files that a failed deployment puts back.
A file named `deploying` means that the last deployment was interrupted or that no release answered. Compose
commands need both environment files:

```sh
cd /opt/area/staging
docker compose -p area-staging --env-file .env --env-file release.env \
  -f compose.yaml -f compose.prod.yaml ps
```

## Limits

- A new environment answers 404 on `/download/area.apk` until a release, or `redeploy`, gives it an APK.
  When a failed deployment puts the previous release back, the APK does not change either.
- Cloudflare tells browsers to keep the APK for four hours, although `web` answers `no-cache`: who has just
  downloaded the previous one may get it again.
- Images of earlier releases stay on the disk of the host: remove them by hand when it fills up.
- A connection lost during a deployment can leave it half done: run it again. If it fails, the last
  release that answered is put back.
- The [backups](backups.md) of the database stay on the same host.
- The Traefik of the host may log the OAuth callback with its code in the query. The proxy of the
  product does not.
