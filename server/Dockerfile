# syntax=docker/dockerfile:1
#
# Image d'un service du serveur. Un seul Dockerfile pour tous les services : le service à
# construire est choisi par l'argument SERVICE (gateway, identity...), qui correspond à cmd/<SERVICE>.
#
#   docker build --build-arg SERVICE=gateway -t area-gateway .

FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG SERVICE
ARG VERSION=dev
ARG COMMIT=none
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    test -n "${SERVICE}" || { echo "argument de build SERVICE manquant" >&2; exit 1; } && \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
      -o /out/service "./cmd/${SERVICE}"

# Image finale : binaire statique seul, sans shell ni gestionnaire de paquets, utilisateur non root.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/service /service
USER nonroot:nonroot
ENTRYPOINT ["/service"]
