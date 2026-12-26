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
   `CONNECTOR_TOKEN_KEY` the stored third-party tokens cannot be read, and a new `POSTGRES_PASSWORD`
   does not open the existing database.
6. **Providers**: put the client ids and secrets in `env/connector.env`, with the names of
   [`server/cmd/connector/.env.example`](../../server/cmd/connector/.env.example), and register
   `https://<host name>/api/v1/oauth/callback` as a redirect URI at each provider. The other optional
   variables of a service go in `env/<service>.env`.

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
  `GATEWAY_REGISTER_IP_LIMIT` (and `GATEWAY_CONFIRM_IP_LIMIT`) in `env/gateway.env` if needed.
- `AREA_PROXY_HOPS=3` without that change on the host puts everyone in one bucket: the header then
  holds fewer addresses than expected, and the gateway counts the address of `edge`.
- IPv6 addresses are counted per /64, and one /48 holds 65,536 of them.
- Another container on the shared `proxy` network can reach `edge` and forge `X-Forwarded-For`.

## Deploy

From a clone that has the commit, once its `images` run is green:

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/deploy.sh staging "$(git rev-parse origin/main)"
```

The script sends the Compose files of that commit, pulls the images, starts the stack and waits for
the health checks and for `/api/health`, which it asks up to five times, 3 s apart. It exits with an
error otherwise. When the pull fails, the
running release and its files are left as they were. Running it twice with the same commit changes
nothing. Run one deployment of an environment at a time.

Check it from outside: `curl https://<host name>/api/health` answers `200`.

**Roll back** by deploying an older commit. Database migrations are not undone.

On the host, `release.env` names the last commit that was started, and Compose commands need both
environment files:

```sh
cd /opt/area/staging
docker compose -p area-staging --env-file .env --env-file release.env \
  -f compose.yaml -f compose.prod.yaml ps
```

## Limits

- No workflow or script deploys the Android APK: `deploy.sh` leaves the `apk` volume that `web`
  serves on `/download/area.apk` as it is, and nginx answers 404 while that volume is empty.
- Nothing backs up the database.
- The Traefik of the host may log the OAuth callback with its code in the query. The proxy of the
  product does not.
- There is no automatic deployment yet (#105).
