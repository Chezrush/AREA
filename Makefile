# Single entry point of the project (code contract, section 3).
# Go targets are delegated to server/Makefile and authkit/Makefile, which run their tools through Docker.
#
#   make dev     start the stack and rebuild on change
#   make check   lint, tests, vulnerabilities and generated-code check
#   make test    tests only
#   make gen     regenerate the code from the contracts
#   make prompt-compare A=v1 B=v2   measure two versions of a prompt on the same inputs
#   make backup  copy the database now; make restore BACKUP=<latest|file name> puts a copy back
#   make apk     build the Android APK, then served by web on /download/area.apk

JS_PACKAGES := $(wildcard web/package.json mobile/package.json packages/*/package.json)

.PHONY: dev check test gen migrate migration apk backup restore prompt-compare

dev:
	docker compose up --build --watch

check:
	$(MAKE) -C authkit check
	$(MAKE) -C server check
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run check
endif

test:
	$(MAKE) -C authkit test
	$(MAKE) -C server test
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run test
endif

gen:
	$(MAKE) -C server generate
	$(MAKE) -C authkit generate
ifneq ($(JS_PACKAGES),)
	pnpm -r --if-present run gen
endif

prompt-compare:
	@$(MAKE) --no-print-directory -C server prompt-compare

backup:
	docker compose exec backup sh /backup.sh create

restore:
	deploy/compose/restore.sh $(or $(BACKUP),$(error BACKUP=<latest or a name from: docker compose exec backup sh /backup.sh list>))

apk:
	docker compose --profile apk build mobile-builder
	docker compose --profile apk run --rm mobile-builder
	@echo "APK ready: http://localhost:8080/download/area.apk (served by the web container)"

migrate migration:
	@echo "make $@ is not available yet: it comes with the first database migrations." >&2
	@exit 1
