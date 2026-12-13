# Commandes du serveur. Elles passent par Docker : il n'est pas nécessaire d'installer Go,
# buf ou golangci-lint sur sa machine. Avec Go installé, `make <cible> LOCAL=1` les lance en local.
#
#   make generate   régénère le code (OpenAPI → Go, proto → Go, SQL → Go avec sqlc)
#   make test       tests avec détecteur de data races
#   make lint       golangci-lint
#   make vuln       govulncheck (vulnérabilités connues des dépendances)
#   make check      tout ce que la CI vérifie

GO_IMAGE   := golang:1.27-alpine
LINT_IMAGE := golangci/golangci-lint:v2.15.0
BUF_IMAGE  := bufbuild/buf:1.76.0
SQLC_IMAGE := sqlc/sqlc:1.31.1

DOCKER_RUN := docker run --rm -v "$(CURDIR)":/src -w /src \
	-v area-gomod:/go/pkg/mod -v area-gocache:/root/.cache/go-build

# Les tests lancent PostgreSQL avec testcontainers : le conteneur de test reçoit le socket Docker
# et joint les conteneurs qu'il crée par l'hôte.
TEST_DOCKER := -v /var/run/docker.sock:/var/run/docker.sock \
	-e TESTCONTAINERS_HOST_OVERRIDE=host.docker.internal --add-host=host.docker.internal:host-gateway

ifdef LOCAL
GO   :=
LINT :=
else
GO   := $(DOCKER_RUN) $(GO_IMAGE)
LINT := $(DOCKER_RUN) $(LINT_IMAGE)
endif

.PHONY: generate proto sqlc test lint vuln check

generate: proto sqlc
	$(GO) go generate ./...

proto:
	@if [ -n "$$(find proto -name '*.proto' 2>/dev/null)" ]; then \
		docker run --rm -v "$(CURDIR)":/workspace -w /workspace $(BUF_IMAGE) lint && \
		docker run --rm -v "$(CURDIR)":/workspace -w /workspace $(BUF_IMAGE) generate; \
	fi

sqlc:
	docker run --rm -v "$(CURDIR)":/src -w /src $(SQLC_IMAGE) generate

test:
ifdef LOCAL
	go test -race -count=1 ./...
else
	$(DOCKER_RUN) $(TEST_DOCKER) $(GO_IMAGE) sh -c 'apk add --no-cache -q build-base && CGO_ENABLED=1 go test -race -count=1 ./...'
endif

lint:
	$(LINT) golangci-lint run ./...

vuln:
	$(GO) go run golang.org/x/vuln/cmd/govulncheck@latest ./...

check: generate lint test vuln
	@if [ -n "$$(git status --porcelain -- gen '*.gen.go')" ]; then \
		git status --short -- gen '*.gen.go'; \
		echo "Code généré obsolète : lancer make generate et commiter." >&2; exit 1; \
	fi
