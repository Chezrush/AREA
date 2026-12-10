# syntax=docker/dockerfile:1
#
# Image du client web : build Vite, puis fichiers statiques servis par nginx (non root).
#
#   docker build -t area-web .
#   docker build --build-arg VITE_API_URL=https://api.example.com -t area-web .

FROM node:24-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci

COPY . .
# Adresse de l'API, figée dans le bundle au build (voir .env.example).
ARG VITE_API_URL=/api
ENV VITE_API_URL=${VITE_API_URL}
RUN npm run build

# Image finale : nginx sans root, et seulement le résultat du build (ni Node, ni sources).
FROM nginxinc/nginx-unprivileged:1.30-alpine
COPY nginx/default.conf /etc/nginx/conf.d/default.conf
COPY nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
