# syntax=docker/dockerfile:1
#
# Web client image: Vite build in the pnpm workspace, then static files served by nginx (non-root).
# The build context is the repository root, where the workspace and its lockfile live:
#
#   docker build -f web/Dockerfile -t area-web .

FROM node:26-alpine AS build
WORKDIR /repo

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# Node 26 no longer ships corepack: install the pnpm version pinned in packageManager.
RUN npm install -g --no-fund "$(node -p "require('./package.json').packageManager")"

COPY web/package.json web/
COPY packages/api-client/package.json packages/api-client/
COPY packages/ui/package.json packages/ui/
COPY packages/ui-tokens/package.json packages/ui-tokens/
COPY packages/ui-email/package.json packages/ui-email/
# "web..." also installs the workspace packages web depends on (API client, UI and tokens).
RUN --mount=type=cache,id=pnpm-store,target=/pnpm-store \
    pnpm install --frozen-lockfile --filter "web..." --store-dir /pnpm-store

COPY packages/api-client/ packages/api-client/
COPY packages/ui/ packages/ui/
COPY packages/ui-tokens/ packages/ui-tokens/
# The images and the font of the emails, drawn during the build and served under /brand/.
COPY packages/ui-email/ packages/ui-email/
COPY packages/ui-native/fonts/ packages/ui-native/fonts/
# The services and the templates that the public pages describe.
COPY server/ server/
COPY web/ web/
RUN pnpm --filter web build

# Final image: non-root nginx and the build output only (no Node, no sources).
FROM nginxinc/nginx-unprivileged:1.30-alpine AS runtime
# The base image lags behind the fixes of its packages, nginx included, which it pins to one exact
# version. Stay on the stable 1.30 branch and take its latest release from the signed nginx.org
# repository (key already in the image), drop the modules this client does not use, upgrade the
# rest, then drop root again. The image scan of images.yml fails when this is not enough.
USER root
RUN apk del --no-cache nginx-module-geoip nginx-module-image-filter nginx-module-njs nginx-module-xslt \
    && apk add --no-cache --upgrade \
       --repository "https://nginx.org/packages/alpine/v$(cut -d. -f1,2 /etc/alpine-release)/main" \
       'nginx~1.30' \
    && apk upgrade --no-cache
# The error page of the base image would be a page of the site.
RUN rm /usr/share/nginx/html/50x.html
USER 101
COPY web/nginx/default.conf /etc/nginx/conf.d/default.conf
# Run by the entrypoint of the base image at each start.
COPY --chmod=755 web/nginx/app-links.sh /docker-entrypoint.d/40-app-links.sh
COPY --chmod=755 web/nginx/site.sh /docker-entrypoint.d/41-site.sh
COPY web/nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /repo/web/dist/app /usr/share/nginx/html
COPY --from=build /repo/web/dist/site /usr/share/nginx/site
EXPOSE 8080
