SHELL := /bin/sh
BIN := bin/sandpost
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMPOSE := docker compose -f deploy/docker-compose.yml --env-file deploy/.env

.PHONY: help build test test-gate lint openapi migrate dev dev-nodb sqlc seed loadtest web web-dev web-check docker-build e2e clean

help:
	@echo "targets: build test lint openapi migrate dev dev-nodb sqlc seed loadtest web web-dev web-check docker-build e2e clean"

# Build the UI and embed it (internal/webui/dist) in the binary.
build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o $(BIN) ./cmd/sandpost

test:
	go test -race -cover ./...

# Regression gate: race tests, fails on any skipped test or a package under COVER_MIN (default 80).
test-gate:
	./scripts/test-gate.sh

lint:
	golangci-lint run ./...

# Check docs/openapi.yaml against the registered routes and lint it.
openapi:
	go test -run 'OpenAPI' -count=1 ./internal/api/
	npx --yes @redocly/cli@2.64.1 lint docs/openapi.yaml

# Apply migrations to $$DATABASE_URL (see deploy/.env.example, or run `make dev`).
migrate:
	go run ./cmd/sandpost migrate up

sqlc:
	sqlc generate

web/node_modules: web/package-lock.json
	cd web && npm ci
	@touch web/node_modules

# Build the SvelteKit app and copy it where go:embed picks it up.
web: web/node_modules
	cd web && npm run build
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
	cp -R web/build/. internal/webui/dist/

# UI with hot reload on :5173, proxying the API of `make dev` on :8080.
web-dev: web/node_modules
	cd web && npm run dev

web-check:
	cd web && npm ci && npm run check

deploy/.env:
	@printf 'SECRET_KEY=%s\nPOSTGRES_PASSWORD=sandpost\n' "$$(openssl rand -hex 32)" > $@
	@echo "created $@ with a random SECRET_KEY"

# Start Postgres in Docker, migrate, and run the server locally. The dev targets
# default COOKIE_SECURE to false (plain http, works in every browser and on LAN
# addresses); set COOKIE_SECURE=true in the environment to test the Secure cookie.
dev: deploy/.env web
	$(COMPOSE) up -d --wait db
	set -a; . deploy/.env; set +a; \
	export DATABASE_URL="postgres://sandpost:$$POSTGRES_PASSWORD@127.0.0.1:$${POSTGRES_PORT:-5432}/sandpost?sslmode=disable"; \
	export COOKIE_SECURE="$${COOKIE_SECURE:-false}"; \
	go run ./cmd/sandpost migrate up && go run ./cmd/sandpost serve

# Run the server against an external Postgres (no Docker). Requires DATABASE_URL;
# SECRET_KEY and DATABASE_URL come from deploy/.env (created if missing) or the environment.
dev-nodb: deploy/.env web
	set -a; . deploy/.env; set +a; \
	test -n "$$DATABASE_URL" || { echo "DATABASE_URL is required (environment or deploy/.env), e.g. postgres://user:pass@host:5432/db?sslmode=disable"; exit 1; }; \
	export COOKIE_SECURE="$${COOKIE_SECURE:-false}"; \
	go run ./cmd/sandpost migrate up && go run ./cmd/sandpost serve

seed:
	./scripts/seed.sh

# Load test against a running instance (see scripts/loadtest/README.md). Not part of `make test`.
# LOADTEST_ARGS passes flags, e.g. make loadtest LOADTEST_ARGS="-scenarios ingest -duration 60s".
# Reads LOADTEST_BASE_URL, LOADTEST_SMTP_ADDR, LOADTEST_ADMIN_EMAIL, LOADTEST_ADMIN_PASSWORD, LOADTEST_DATABASE_URL.
loadtest:
	go run -tags loadtest ./scripts/loadtest $(LOADTEST_ARGS)

docker-build:
	docker build -f deploy/Dockerfile --build-arg VERSION=$(VERSION) -t sandpost:dev .

# Playwright E2E against a throwaway compose stack (own project name, volume, secrets and
# ports, so it never touches `make dev` data or deploy/.env). The stack is always torn down,
# with its logs saved to e2e/logs first. Host ports are free ones picked at start, set
# E2E_HTTP_PORT, E2E_SMTP_PORT, E2E_PG_PORT to pin them. Extra Playwright arguments:
# make e2e E2E_ARGS="--headed".
E2E_ARGS ?=
E2E_COMPOSE = docker compose -p sandpost-e2e -f deploy/docker-compose.yml

e2e/node_modules: e2e/package-lock.json
	cd e2e && npm ci
	@touch e2e/node_modules

e2e: e2e/node_modules
	cd e2e && npx playwright install $${CI:+--with-deps} chromium
	@set -eu; \
	free_port() { node -e "const s=require('net').createServer().listen(0,'127.0.0.1',()=>{console.log(s.address().port);s.close()})"; }; \
	E2E_HTTP_PORT="$${E2E_HTTP_PORT:-$$(free_port)}"; E2E_SMTP_PORT="$${E2E_SMTP_PORT:-$$(free_port)}"; \
	E2E_PG_PORT="$${E2E_PG_PORT:-$$(free_port)}"; \
	export SECRET_KEY="$$(openssl rand -hex 32)" POSTGRES_PASSWORD="$$(openssl rand -hex 8)" \
	  HTTP_PORT="$$E2E_HTTP_PORT" SMTP_PORT="$$E2E_SMTP_PORT" POSTGRES_PORT="$$E2E_PG_PORT" \
	  ADMIN_EMAIL=admin@e2e.test ADMIN_PASSWORD="bootstrap-$$(openssl rand -hex 8)"; \
	export E2E_BASE_URL="http://localhost:$$E2E_HTTP_PORT" E2E_SMTP_PORT="$$E2E_SMTP_PORT" \
	  E2E_ADMIN_EMAIL="$$ADMIN_EMAIL" E2E_ADMIN_PASSWORD="$$ADMIN_PASSWORD"; \
	mkdir -p e2e/logs; \
	trap '$(E2E_COMPOSE) logs --no-color > e2e/logs/stack.log 2>&1 || true; $(E2E_COMPOSE) down -v --remove-orphans' EXIT INT TERM; \
	$(E2E_COMPOSE) up -d --build; \
	(cd e2e && npx playwright test $(E2E_ARGS))

clean:
	rm -rf bin web/build web/.svelte-kit
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
