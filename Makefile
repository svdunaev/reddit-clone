-include .env
export

.DEFAULT_GOAL: help

# mockgen is run via `go run` so the version is pinned by go.mod (no global install needed).
# Override with `make mocks MOCKGEN=mockgen` to use a binary on your PATH.
MOCKGEN   ?= go run go.uber.org/mock/mockgen
MOCKS_DIR := internal/mocks
MOCK_PKG  := mocks

POSTGRES_SERVICE ?= postgres
POSTGRES_DB ?= reddit_clone_db
POSTGRES_HOST ?= localhost
POSTGRES_PORT ?= 5432
POSTGRES_SSL ?= disable

MIGRATIONS_DIR ?= ./migrations

DB_DSN := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSL)


GOLANGCI_LINT_VERSION := v2.12.0

# Third-party interfaces mocked in program (reflect) mode: "import/path:Interface".
# These live outside the project so they can't be auto-discovered from source.
EXTERNAL_MOCKS := k8s.io/utils/clock:Clock

.PHONY: help
help: ## shows available commands
	@grep -E '^[a-zA-Z_-]+:.*##' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*##"}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: postgres-up
db-up:
	@docker compose up -d $(POSTGRES_SERVICE)
	@echo "Waiting for postgres to be ready..."
	@i=0; \
	until docker compose exec -T $(POSTGRES_SERVICE) pg_isready -U $(POSTGRES_USER) > /dev/null 2>&1; do \
		i=$$((i+1)); \
		if [ $$i -ge 30 ]; then \
			echo "postgres did not become ready in time"; \
			exit 1; \
		fi; \
		sleep 1; \
	done
	@echo "Postgres is Up"

.PHONY: migrate-up
migrate-up:
	@go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" up

run: cmd/server/main.go ## builds project and runs the binary file
	@go run cmd/server/main.go 

.PHONY: start
start: db-up migrate-up run

test: ## runs tests
	@echo Testing...


.PHONY: lint install-tools
 
install-tools:
	@go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

lint: ## runs linter
	golangci-lint run ./...

build: cmd/server/main.go ## builds project
	@mkdir -p bin
	@go build -o bin/main cmd/server/main.go
	@./bin/main

.PHONY: generate-mocks
generate-mocks:
	@find . -name "deps.go" -type f | while read -r file; do \
		dir="$$(dirname "$$file")"; \
		mock_file="$$dir/deps_mock.go"; \
		echo "Generating mock for $$file -> $$mock_file"; \
		rm -f "$$mock_file"; \
		mockgen -source="$$file" -destination="$$mock_file" -package="$$(basename "$$dir")"; \
	done
	@echo "All mocks generated successfully."
