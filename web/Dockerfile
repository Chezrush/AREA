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
# "web..." also installs the workspace packages web depends on (the shared API client).
RUN --mount=type=cache,id=pnpm-store,target=/pnpm-store \
    pnpm install --frozen-lockfile --filter "web..." --store-dir /pnpm-store

COPY packages/api-client/ packages/api-client/
COPY web/ web/
RUN pnpm --filter web build

# Final image: non-root nginx and the build output only (no Node, no sources).
FROM nginxinc/nginx-unprivileged:1.30-alpine
COPY web/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY web/nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /repo/web/dist /usr/share/nginx/html
EXPOSE 8080
