# Commandes du serveur. Elles passent par Docker : il n'est pas nécessaire d'installer Go,
# buf ou golangci-lint sur sa machine. Avec Go installé, `make <cible> LOCAL=1` les lance en local.
#
#   make generate   régénère le code (OpenAPI → Go, proto → Go, SQL → Go avec sqlc)
#   make test       tests avec détecteur de data races
#   make lint       golangci-lint
#   make vuln       govulncheck (vulnérabilités connues des dépendances)
#   make check      tout ce que la CI vérifie
#   make prompt-compare A=v1 B=v2   compare two versions of a prompt (prompts/README.md)

BUF_IMAGE  := bufbuild/buf:1.76.0
SQLC_IMAGE := sqlc/sqlc:1.31.1

include ../go.mk

.DEFAULT_GOAL := generate

.PHONY: generate proto sqlc check prompt-compare

generate: proto sqlc
	$(GO) go generate ./...

proto:
	@if [ -n "$$(find proto -name '*.proto' 2>/dev/null)" ]; then \
		docker run --rm -v "$(CURDIR)":/workspace -w /workspace $(BUF_IMAGE) lint && \
		docker run --rm -v "$(CURDIR)":/workspace -w /workspace $(BUF_IMAGE) generate; \
	fi

sqlc:
	docker run --rm -v "$(CURDIR)":/src -w /src $(SQLC_IMAGE) generate

check: generate lint test vuln
	@if [ -n "$$(git status --porcelain -- gen '*.gen.go')" ]; then \
		git status --short -- gen '*.gen.go'; \
		echo "Code généré obsolète : lancer make generate et commiter." >&2; exit 1; \
	fi

prompt-compare:
	@$(GO) go run ./internal/connector/providers/ai/promptcompare -name "$(or $(NAME),sort_messages)" \
		-a "$(or $(A),$(error A=<version> is missing))" -b "$(or $(B),$(error B=<version> is missing))"
