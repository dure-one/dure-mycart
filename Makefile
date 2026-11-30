# NOTE: This Makefile requires GNU Make
# On OpenBSD: use 'gmake' instead of 'make'

.PHONY: help setup reinstall deps-check swagger-generate dev dev-fast
.PHONY: build build-sqlc build-both build-admin build-site build-all
.PHONY: test test-unit test-sqlite test-postgres test-all
.PHONY: test-queries-raw-sqlite test-queries-raw-postgres
.PHONY: test-queries-sqlc-sqlite test-queries-sqlc-postgres test-queries-all
.PHONY: install-sqlc sqlc-generate sqlc-verify sqlc
.PHONY: e2e-all
.PHONY: migrate-up migrate-down
.PHONY: docker-build-test

# Detect OS and conditionally enable race detector (not supported on OpenBSD)
UNAME_S := $(shell uname -s)
ifeq ($(UNAME_S),OpenBSD)
RACE_FLAG :=
else
RACE_FLAG := -race
endif

# sqlc: pinned so generated code is identical locally and in CI. `go install`
# puts it in $(go env GOPATH)/bin, which is often not on PATH.
SQLC_VERSION := v1.31.1
SQLC := $(shell command -v sqlc 2>/dev/null || echo $$(go env GOPATH)/bin/sqlc)

# Load environment variables from .env if it exists
-include .env
export $(shell [ -f .env ] && sed 's/=.*//' .env)

# Version metadata for ldflags injection
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/-g/-/' || echo v0.0.0)
GIT_COMMIT ?= $(shell git rev-parse --short=8 HEAD 2>/dev/null || echo 00000000)
BUILD_DATE ?= $(shell date -u +%Y-%m-%d)
LDFLAGS    := -X main.version=$(VERSION) -X main.gitCommit=$(GIT_COMMIT) -X main.buildDate=$(BUILD_DATE)

# Default target
help:
	@echo "Available targets:"
	@echo ""
	@echo "Setup:"
	@echo "  setup                    - Install all prerequisites (npm, go) - RUN THIS FIRST"
	@echo "  reinstall                - Reinstall npm dependencies"
	@echo "  deps-check               - Verify all dependencies are installed"
	@echo ""
	@echo "Development:"
	@echo "  dev                      - Run development server (SQLite, hot reload)"
	@echo "  dev-fast                 - Clean cache, rebuild frontends, run server (skip swagger/setup)"
	@echo ""
	@echo "Backend Build:"
	@echo "  build                    - Build with raw SQL backend (default)"
	@echo "  build-sqlc               - Build with sqlc backend"
	@echo "  build-both               - Build both backends"
	@echo ""
	@echo "Frontend Build:"
	@echo "  build-admin              - Build admin panel"
	@echo "  build-site               - Build storefront"
	@echo "  build-all                - Build both frontends"
	@echo ""
	@echo "sqlc Code Generation:"
	@echo "  install-sqlc             - Install sqlc code generator"
	@echo "  sqlc-generate            - Generate sqlc code (with verification)"
	@echo "  sqlc-verify              - Verify generated code builds"
	@echo "  sqlc                     - Quick generate (no verification)"
	@echo ""
	@echo "Backend Tests:"
	@echo "  test                     - Run all Go tests (unit + integration with SQLite)"
	@echo "  test-unit                - Run only unit tests (fast)"
	@echo "  test-sqlite              - Run integration tests (SQLite)"
	@echo "  test-postgres            - Run integration tests (PostgreSQL)"
	@echo "  test-all                 - Run tests against both SQLite and PostgreSQL"
	@echo ""
	@echo "Backend Tests (Query Layer):"
	@echo "  test-queries-raw-sqlite  - Test raw SQL backend with SQLite"
	@echo "  test-queries-raw-postgres - Test raw SQL backend with PostgreSQL"
	@echo "  test-queries-sqlc-sqlite - Test sqlc backend with SQLite"
	@echo "  test-queries-sqlc-postgres - Test sqlc backend with PostgreSQL"
	@echo "  test-queries-all         - Run 4-mode query test matrix"
	@echo ""
	@echo "Frontend Tests:"
	@echo "  e2e-all                  - Run all frontend e2e tests"
	@echo ""
	@echo "Database:"
	@echo "  migrate-up               - Run migrations (up)"
	@echo "  migrate-down             - Run migrations (down)"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build-test        - Build and push Docker image to ghcr.io test registry"

# Setup targets
setup:
	@echo "🔧 Installing prerequisites..."
	@echo ""
	@echo "📦 Installing npm dependencies..."
	@if [ ! -d "node_modules" ] || [ ! -f "node_modules/.bin/patchright" ]; then \
		npm install --legacy-peer-deps; \
	else \
		echo "✓ npm dependencies already installed"; \
	fi
	@echo ""
	@echo "🐹 Installing Go dependencies..."
	@go mod download
	@go mod tidy
	@echo ""
	@echo "✅ Setup complete! You can now run 'make dev' or 'make e2e-all'"

reinstall:
	@echo "Reinstalling npm dependencies..."
	node ./scripts/postinstall-openbsd-natives.js
	cd web/admin && rm -rf package-lock.json node_modules/ && npm install --legacy-peer-deps
	cd web/site && rm -rf package-lock.json node_modules/ && npm install --legacy-peer-deps
	node ./scripts/postinstall-openbsd-natives.js
	git checkout web/admin/package.json web/site/package.json

deps-check:
	@echo "🔍 Checking dependencies..."
	@echo ""
	@echo -n "Node.js: "
	@command -v node >/dev/null 2>&1 && node --version || echo "❌ NOT FOUND"
	@echo -n "npm: "
	@command -v npm >/dev/null 2>&1 && npm --version || echo "❌ NOT FOUND"
	@echo -n "Go: "
	@command -v go >/dev/null 2>&1 && go version || echo "❌ NOT FOUND"
	@echo -n "patchright: "
	@[ -f "node_modules/.bin/patchright" ] && echo "✓ installed" || echo "❌ NOT FOUND (run 'make setup')"
	@echo -n "Go modules: "
	@go list -m >/dev/null 2>&1 && echo "✓ installed" || echo "❌ NOT FOUND (run 'make setup')"
	@echo -n "sqlc generated: "
	@[ -d "internal/queries/sqlcgen/sqlite" ] && echo "✓ generated" || echo "❌ NOT FOUND (run 'make sqlc-generate')"

# Swagger documentation generation
swagger-generate:
	@echo "📝 Generating Swagger documentation..."
	@if ! command -v swag >/dev/null 2>&1; then \
		echo "Installing swag..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
	fi
	@$(shell go env GOPATH)/bin/swag init \
		-g cmd/main.go \
		--output docs/swagger \
		--parseDependency \
		--parseInternal
	@echo "📦 Setting up Swagger UI..."
	@if [ ! -f docs/swagger/index.html ]; then \
		SWAGGER_UI_VERSION=5.11.0; \
		curl -sL https://github.com/swagger-api/swagger-ui/archive/refs/tags/v$$SWAGGER_UI_VERSION.tar.gz -o /tmp/swagger-ui.tar.gz; \
		cd /tmp && tar -xzf swagger-ui.tar.gz; \
		cp -r /tmp/swagger-ui-$$SWAGGER_UI_VERSION/dist/* $(CURDIR)/docs/swagger/; \
		sed -i 's|https://petstore.swagger.io/v2/swagger.json|./swagger.json|g' $(CURDIR)/docs/swagger/swagger-initializer.js 2>/dev/null || \
		sed -i '' 's|https://petstore.swagger.io/v2/swagger.json|./swagger.json|g' $(CURDIR)/docs/swagger/swagger-initializer.js 2>/dev/null || true; \
		rm -rf /tmp/swagger-ui-$$SWAGGER_UI_VERSION /tmp/swagger-ui.tar.gz; \
		echo "✓ Swagger UI installed"; \
	fi
	@echo "✓ Swagger docs ready at docs/swagger/"

# Development target
dev-fast: swagger-generate setup
	@echo "Starting development server..."
	go run -ldflags "$(LDFLAGS)" ./cmd serve --dev

# Fast development target (clean cache + rebuild frontends before go serve)
dev:
	@echo "🧹 Cleaning build cache..."
	@rm -rf web/admin/.svelte-kit web/admin/build
	@rm -rf web/site/.svelte-kit web/site/build
	@rm -rf build/
	@echo "🔨 Building frontends..."
	@$(MAKE) build-all
	@echo "🚀 Starting development server..."
	go run -ldflags "$(LDFLAGS)" ./cmd serve --dev

# Backend build targets
build:
	@echo "Building with raw SQL backend..."
	@mkdir -p build/raw
	@go build -ldflags "$(LDFLAGS)" -o build/raw/dure-mycart ./cmd
	@echo "✓ Built build/raw/dure-mycart (raw SQL)"

build-sqlc: sqlc-generate
	@echo "Building with sqlc backend..."
	@mkdir -p build/sqlc
	@go build -ldflags "$(LDFLAGS)" -tags sqlc -o build/sqlc/dure-mycart ./cmd
	@echo "✓ Built build/sqlc/dure-mycart"

build-both: build build-sqlc
	@echo "✓ Built both backends"
	@ls -lh build/raw/dure-mycart build/sqlc/dure-mycart

# Frontend build targets
build-admin:
	@echo "Building admin panel..."
	cd web/admin && npx vite build 

build-site:
	@echo "Building storefront..."
	cd web/site && npx vite build

build-all: build-admin build-site

# sqlc code generation
install-sqlc:
	@[ "$$($(SQLC) version 2>/dev/null)" = "$(SQLC_VERSION)" ] || { \
		echo "Installing sqlc $(SQLC_VERSION)..."; \
		go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION); \
	}
	@echo "sqlc installed: $$($(SQLC) version)"

# Regenerates the SQLite schema dump from migrations/, then the Go code.
sqlc-generate: install-sqlc
	@echo "Dumping SQLite schema from migrations..."
	@go test -tags sqlc ./internal/queries/sqlcgen -run TestSQLiteSchemaCurrent -update -count=1 >/dev/null
	@echo "Generating sqlc code..."
	@$(SQLC) generate
	@echo "✓ Generated internal/queries/sqlcgen/{postgres,sqlite}"

# Fails if generated code or the schema dump is stale, or the sqlc build breaks.
sqlc-verify: install-sqlc
	@go test -tags sqlc ./internal/queries/sqlcgen -run TestSQLiteSchemaCurrent -count=1
	@$(SQLC) diff
	@go build -tags sqlc ./...
	@go vet -tags sqlc ./...
	@echo "✓ sqlc code verified"

# Quick sqlc generation without the schema dump or verification
sqlc:
	@echo "Generating sqlc code..."
	$(SQLC) generate

# Backend test targets - General
test:
	@echo "Running tests with SQLite..."
	gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...

test-unit:
	@echo "Running unit tests..."
	gotestsum --format short-verbose -- -short -count=1 $(RACE_FLAG) ./...

test-sqlite:
	@echo "Running integration tests with SQLite..."
	TEST_DB_DRIVER=sqlite gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...

test-postgres:
	@echo "Running integration tests with PostgreSQL..."
	@echo "Note: Requires TEST_POSTGRES_DSN environment variable (see .env.example)"
	@if [ -f .env ]; then \
		echo "Loading environment from .env..."; \
		export $$(grep -v '^\#' .env | xargs); \
		if [ "$$TEST_POSTGRES_ADMIN" = "0" ]; then \
			echo "Table-level mode detected (TEST_POSTGRES_ADMIN=0), running tests sequentially..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 -p 1 ./...; \
		else \
			echo "Admin mode detected, running tests in parallel..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...; \
		fi \
	else \
		if [ -z "$$TEST_POSTGRES_DSN" ]; then \
			echo "ERROR: TEST_POSTGRES_DSN not set. Create .env file or export variables"; \
			exit 1; \
		fi; \
		if [ "$$TEST_POSTGRES_ADMIN" = "0" ]; then \
			echo "Table-level mode detected (TEST_POSTGRES_ADMIN=0), running tests sequentially..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 -p 1 ./...; \
		else \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...; \
		fi \
	fi

test-all:
	@echo "Running tests against SQLite..."
	TEST_DB_DRIVER=sqlite gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...
	@echo ""
	@echo "Running tests against PostgreSQL..."
	@echo "Note: Requires TEST_POSTGRES_DSN environment variable (see .env.example)"
	@if [ -f .env ]; then \
		echo "Loading environment from .env..."; \
		export $$(grep -v '^\#' .env | xargs); \
		if [ "$$TEST_POSTGRES_ADMIN" = "0" ]; then \
			echo "Table-level mode detected (TEST_POSTGRES_ADMIN=0), running tests sequentially..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 -p 1 ./...; \
		else \
			echo "Admin mode detected, running tests in parallel..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...; \
		fi \
	else \
		if [ -z "$$TEST_POSTGRES_DSN" ]; then \
			echo "ERROR: TEST_POSTGRES_DSN not set. Create .env file or export variables"; \
			exit 1; \
		fi; \
		if [ "$$TEST_POSTGRES_ADMIN" = "0" ]; then \
			echo "Table-level mode detected (TEST_POSTGRES_ADMIN=0), running tests sequentially..."; \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 -p 1 ./...; \
		else \
			export TEST_DB_DRIVER=postgres; \
			gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./...; \
		fi \
	fi

# Backend test targets - Query layer specific
test-queries-raw-sqlite:
	@echo "Testing raw SQL backend with SQLite..."
	@TEST_DB_DRIVER=sqlite gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./internal/queries/...

test-queries-raw-postgres:
	@echo "Testing raw SQL backend with PostgreSQL..."
	@if [ -z "$$TEST_POSTGRES_DSN" ]; then \
		echo "ERROR: TEST_POSTGRES_DSN not set. Set it in your environment or .env file"; \
		exit 1; \
	fi
	@TEST_DB_DRIVER=postgres \
	gotestsum --format short-verbose -- -count=1 $(RACE_FLAG) ./internal/queries/...

test-queries-sqlc-sqlite:
	@echo "Testing sqlc backend with SQLite..."
	@TEST_DB_DRIVER=sqlite gotestsum --format short-verbose -- -tags sqlc -count=1 $(RACE_FLAG) ./internal/queries/...

test-queries-sqlc-postgres:
	@echo "Testing sqlc backend with PostgreSQL..."
	@if [ -z "$$TEST_POSTGRES_DSN" ]; then \
		echo "ERROR: TEST_POSTGRES_DSN not set. Set it in your environment or .env file"; \
		exit 1; \
	fi
	@TEST_DB_DRIVER=postgres \
	gotestsum --format short-verbose -- -tags sqlc -count=1 $(RACE_FLAG) ./internal/queries/...

# 4-mode query test matrix (raw+sqlc × SQLite+PostgreSQL)
test-queries-all: test-queries-raw-sqlite test-queries-raw-postgres \
                  test-queries-sqlc-sqlite test-queries-sqlc-postgres
	@echo "✓ All 4-mode query tests passed"

# Frontend test targets
e2e-all:
	@echo "Running e2e tests..."
	npx patchright test

# Database migration targets
migrate-up:
	@echo "Running migrations..."
	go run ./cmd migrate up

migrate-down:
	@echo "Rolling back migrations..."
	go run ./cmd migrate down

# Docker targets
docker-build-test:
	@echo "Building and pushing Docker image to ghcr.io test registry..."
	@echo "Note: Requires 'docker login ghcr.io' with GitHub PAT (write:packages scope)"
	@echo "Note: Building amd64 only (CI builds multi-arch)"
	docker buildx build \
		--platform linux/amd64 \
		--build-arg VERSION=$(VERSION) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		--tag ghcr.io/dure-one/prosody-mycart:test \
		--push \
		-f prosody-mycart-stack/dure-mycart/Dockerfile \
		.
