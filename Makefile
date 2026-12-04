.DEFAULT_GOAL := help

BIN := bin/server

# E2E_DATABASE_URL (optional): use an existing Postgres for the e2e suite
# instead of starting a testcontainers one. Exported to `go test` when set.
export E2E_DATABASE_URL

.PHONY: help
help: ## List the available targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: run
run: ## Run the server (needs DATABASE_URL and JWT_SECRET; HTTP_ADDR defaults to :8080)
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL is required, e.g. make run DATABASE_URL=postgres://..."; exit 1; }
	@test -n "$(JWT_SECRET)" || { echo "JWT_SECRET is required (at least 32 bytes), e.g. from: openssl rand -hex 32"; exit 1; }
	DATABASE_URL="$(DATABASE_URL)" JWT_SECRET="$(JWT_SECRET)" go run ./cmd/server

.PHONY: build
build: ## Build the server binary into bin/server
	go build -o $(BIN) ./cmd/server

.PHONY: generate
generate: ## Regenerate sqlc code from migrations and queries.sql
	go generate ./...

.PHONY: test
test: ## Run every test (arch + e2e)
	go test ./... -count=1

.PHONY: test-arch
test-arch: ## Run the architecture rules tests
	go test ./test/arch/... -count=1

.PHONY: test-e2e
test-e2e: ## Run the e2e suite (testcontainers, or E2E_DATABASE_URL if set)
	go test ./test/e2e/... -count=1

.PHONY: fmt
fmt: ## Format the code with gofmt
	gofmt -w cmd internal test

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: tidy
tidy: ## Tidy go.mod and go.sum
	go mod tidy

.PHONY: check
check: ## Fail on unformatted code, then vet and run every test
	@out=$$(gofmt -l cmd internal test); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }
	go vet ./...
	go test ./... -count=1

.PHONY: clean
clean: ## Remove build output
	rm -rf bin
