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

.PHONY: help db-up db-down db-volume-down db-reset migrate-up migrate-down migrate-new migrate-status run start test lint install-tools build generate-mocks
help: ## shows available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+.*:.*## / {sub(/[ \t]*$$/, "", $$1); printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

db-up: ## starts database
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

db-down: ## stops database
	@docker compose stop $(POSTGRES_SERVICE)

migrate-up: ## applies migrations
	@go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" up

migrate-down: ## rolls back migrations
	@go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" down

migrate-new: ## creates a new goose migration (e.g. make migrate-new name=create_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: 'name' variable is required. Usage: make migrate-new name=migration_name"; \
		exit 1; \
	fi
	@go tool goose -dir $(MIGRATIONS_DIR) create $(name) sql

migrate-status: ## shows status of currently applied migrations
	@go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" status

run: cmd/server/main.go ## builds project and runs the binary file
	@go run cmd/server/main.go 

start: db-up migrate-up run ## starts an application

db-volume-down: ## stops database and deletes existing db volumes
	@docker compose down -v

db-reset: db-volume-down db-up migrate-up ## resets database

test: ## runs tests
	@echo Testing...
 
install-tools: ## installs tools, required for the project
	@go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

lint: ## runs linter
	golangci-lint run ./...

build: cmd/server/main.go ## builds project
	@mkdir -p bin
	@go build -o bin/main cmd/server/main.go
	@./bin/main

generate-mocks: ## generates mocks for testing the project
	@find . -name "deps.go" -type f | while read -r file; do \
		dir="$$(dirname "$$file")"; \
		mock_file="$$dir/deps_mock.go"; \
		echo "Generating mock for $$file -> $$mock_file"; \
		rm -f "$$mock_file"; \
		mockgen -source="$$file" -destination="$$mock_file" -package="$$(basename "$$dir")"; \
	done
	@echo "All mocks generated successfully."
