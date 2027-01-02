#!/bin/sh
# Writes the public pages (docs/en/adr/0030-public-pages.md) with the address of this host, since one
# image serves every host. SITE_ORIGIN is the origin of canonical links, share images and the sitemap.
# Search engines may index the pages only where SITE_ENVIRONMENT is "production". The nginx entrypoint
# runs it at each start (docker-entrypoint.d).
set -eu

source=${SITE_SOURCE:-/usr/share/nginx/site}
out=${SITE_DIR:-/tmp/site}
environment=${SITE_ENVIRONMENT:-development}
origin=${SITE_ORIGIN:-}
if [ -z "$origin" ] && [ "$environment" != production ]; then
  origin=http://localhost:8080
fi

# One line only: the value goes into sed and into the pages.
if ! printf '%s' "$origin" | tr '\n' ' ' | grep -Eqx 'https?://[A-Za-z0-9.-]+(:[0-9]+)?'; then
  echo "site: SITE_ORIGIN is not an origin such as https://area.example: pages not indexed" >&2
  origin=http://localhost:8080
  environment=development
fi

rm -rf "$out"
mkdir -p "$out"
cp -R "$source/." "$out/"
find "$out" -type f -exec sed -i "s|https://area\.invalid|$origin|g" {} +

# Read by default.conf, which answers "noindex" without this file.
if [ "$environment" = production ]; then
  echo '"" "";' >"$out/robots.map"
fi
echo "site: pages written for $origin ($environment)"
