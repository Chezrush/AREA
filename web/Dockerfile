# syntax=docker/dockerfile:1
#
# Web client image: Vite build in the pnpm workspace, then static files served by nginx (non-root).
# The build context is the repository root, where the workspace and its lockfile live:
#
#   docker build -f web/Dockerfile -t area-web .
#   docker build -f web/Dockerfile --build-arg VITE_API_URL=https://api.example.com -t area-web .

FROM node:26-alpine AS build
WORKDIR /repo

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# Node 26 no longer ships corepack: install the pnpm version pinned in packageManager.
RUN npm install -g --no-fund "$(node -p "require('./package.json').packageManager")"

COPY web/package.json web/
RUN --mount=type=cache,id=pnpm-store,target=/pnpm-store \
    pnpm install --frozen-lockfile --filter web --store-dir /pnpm-store

COPY web/ web/
# API base URL, baked into the bundle at build time (see web/.env.example).
ARG VITE_API_URL=/api
ENV VITE_API_URL=${VITE_API_URL}
RUN pnpm --filter web build

# Final image: non-root nginx and the build output only (no Node, no sources).
FROM nginxinc/nginx-unprivileged:1.30-alpine
COPY web/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY web/nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /repo/web/dist /usr/share/nginx/html
EXPOSE 8080
