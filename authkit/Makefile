# Identity library (ADR 0027). Targets: generate, test, lint, vuln, check (all that the CI verifies).
SQLC_IMAGE := sqlc/sqlc:1.31.1

include ../go.mk

.DEFAULT_GOAL := generate

.PHONY: generate sqlc check

generate: sqlc

sqlc:
	docker run --rm -v "$(CURDIR)":/src -w /src $(SQLC_IMAGE) generate

check: generate lint test vuln
	@if [ -n "$$(git status --porcelain -- '*.gen.go')" ]; then \
		git status --short -- '*.gen.go'; \
		echo "Code généré obsolète : lancer make generate et commiter." >&2; exit 1; \
	fi
