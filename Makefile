# Single entry point of the project (code contract, section 3).
# Server targets are delegated to server/Makefile, which runs its tools through Docker.
#
#   make dev     start the stack and rebuild on change
#   make check   lint, tests, vulnerabilities and generated-code check
#   make test    tests only
#   make gen     regenerate the code from the contracts

JS_PACKAGES := $(wildcard web/package.json mobile/package.json packages/*/package.json)

.PHONY: dev check test gen migrate migration apk

dev:
	docker compose up --build --watch

check:
	$(MAKE) -C server check
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run check
endif

test:
	$(MAKE) -C server test
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run test
endif

gen:
	$(MAKE) -C server generate
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run gen
endif

migrate migration apk:
	@echo "make $@ is not available yet: it comes with the first database migrations and the mobile client." >&2
	@exit 1
