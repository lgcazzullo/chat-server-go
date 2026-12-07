.DEFAULT_GOAL := help

BIN := bin/server
# The sqlc version the committed sqlcgen code was generated with; CI installs it.
SQLC_VERSION := v1.31.1

# Load .env if present and export its variables to every recipe. Make reads
# values literally: no quotes, and write a literal `$` as `$$`. Values here
# override the shell environment; a command-line `make run VAR=...` still wins.
-include .env
export HTTP_ADDR DATABASE_URL JWT_SECRET

# E2E_DATABASE_URL (optional): use an existing Postgres for the e2e suite
# instead of starting a testcontainers one. Exported to `go test` when set.
export E2E_DATABASE_URL

# How many tests of one package run at once. Each e2e test starts its own
# server, and each server hashes up to GOMAXPROCS argon2id passwords at once
# (19 MiB each), so without a cap the suite can exhaust a small machine's
# memory and requests time out. Override with `make test TEST_PARALLEL=8`.
TEST_PARALLEL ?= 4

.PHONY: help
help: ## List the available targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Run the server (needs DATABASE_URL and JWT_SECRET; HTTP_ADDR defaults to :8080)
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL is required, e.g. make run DATABASE_URL=postgres://..."; exit 1; }
	@test -n "$(JWT_SECRET)" || { echo "JWT_SECRET is required (at least 32 bytes), e.g. from: openssl rand -hex 32"; exit 1; }
	go run ./cmd/server

.PHONY: db-up
db-up: ## Start the local Postgres (docker compose) and wait until it is healthy
	docker compose up -d --wait postgres

.PHONY: db-down
db-down: ## Stop the local Postgres (keeps the data volume)
	docker compose down

.PHONY: db-reset
db-reset: ## Stop the local Postgres and delete its data volume
	docker compose down -v

.PHONY: db-logs
db-logs: ## Follow the local Postgres logs
	docker compose logs -f postgres

.PHONY: db-psql
db-psql: ## Open psql inside the local Postgres container
	docker compose exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

.PHONY: build
build: ## Build the server binary into bin/server
	go build -o $(BIN) ./cmd/server

.PHONY: generate
generate: ## Regenerate every feature's sqlc code from migrations and its queries.sql
	sqlc generate -f sqlc.yaml

.PHONY: check-generated
check-generated: ## Fail if sqlcgen differs from what sqlc generates (hand edits, stale code)
	sqlc diff -f sqlc.yaml

.PHONY: tools
tools: ## Install the pinned sqlc
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

.PHONY: test
test: ## Run every in-process test (unit, arch, e2e); not the smoke test
	go test ./... -count=1 -parallel $(TEST_PARALLEL)

.PHONY: test-arch
test-arch: ## Run the architecture rules tests
	go test ./test/arch/... -count=1

.PHONY: test-e2e
test-e2e: ## Run the e2e suite (testcontainers, or E2E_DATABASE_URL if set)
	go test ./test/e2e/... -count=1 -parallel $(TEST_PARALLEL)

.PHONY: test-smoke
test-smoke: ## Build the binary and run the black-box smoke test against it (testcontainers, or E2E_DATABASE_URL if set)
	go test -tags smoke ./test/smoke/... -count=1

.PHONY: fmt
fmt: ## Format the code with gofmt
	gofmt -w cmd internal test

.PHONY: vet
vet: ## Run go vet (smoke test included)
	go vet -tags smoke ./...

.PHONY: tidy
tidy: ## Tidy go.mod and go.sum
	go mod tidy

.PHONY: check
check: ## Fail on unformatted code or stale sqlc code, then vet and run every test, smoke test included
	@out=$$(gofmt -l cmd internal test); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }
	$(MAKE) --no-print-directory check-generated
	go vet -tags smoke ./...
	go test ./... -count=1 -parallel $(TEST_PARALLEL)
	$(MAKE) --no-print-directory test-smoke

.PHONY: clean
clean: ## Remove build output
	rm -rf bin
