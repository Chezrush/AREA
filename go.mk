# Go checks shared by the modules of the repository (server/ and authkit/), included by their Makefile.
# They run through Docker: neither Go nor golangci-lint has to be installed. With Go installed,
# `make <target> LOCAL=1` runs them locally.

GO_IMAGE   := golang:1.27-alpine
LINT_IMAGE := golangci/golangci-lint:v2.15.0

# Only the two Go modules and the prompts, which the tests read, are mounted, side by side as in the
# repository: one module reaches the other by a relative replace directive, and the tools never see the
# rest (the .env of the root included).
# No $(notdir) nor $(abspath): they split a path that holds a space.
DOCKER_RUN = docker run --rm -v "$(CURDIR)/../server":/src/server -v "$(CURDIR)/../authkit":/src/authkit \
	-v "$(CURDIR)/../prompts":/src/prompts:ro \
	-w /src/$(lastword $(subst /, ,$(CURDIR))) \
	-v area-gomod:/go/pkg/mod -v area-gocache:/root/.cache/go-build

# Les tests lancent PostgreSQL avec testcontainers : le conteneur de test reçoit le socket Docker
# et joint les conteneurs qu'il crée par l'hôte.
TEST_DOCKER := -v /var/run/docker.sock:/var/run/docker.sock \
	-e TESTCONTAINERS_HOST_OVERRIDE=host.docker.internal --add-host=host.docker.internal:host-gateway

ifdef LOCAL
GO   :=
LINT :=
else
GO    = $(DOCKER_RUN) $(GO_IMAGE)
LINT  = $(DOCKER_RUN) $(LINT_IMAGE)
endif

.PHONY: test lint vuln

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
