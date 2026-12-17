APP_NAME := api
MODULE   := github.com/ghalitsar-coder/backend-ifter
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Resolve the Go-installed CLI when it is outside the shell PATH.
MIGRATE ?= $(shell command -v migrate 2>/dev/null || printf '%s/bin/migrate' "$$(go env GOPATH)")
DATABASE_URL ?= postgres://app:app@localhost:5432/app?sslmode=disable

# Keep Git metadata and archived checkouts out of formatting.
find_go_sources = find . -name .git -prune -o -type f -name '*.go' -exec

.PHONY: test-restore seed-demo seed help run dev build test test-integration fmt fmt-check vet lint tidy check tools db-up db-down migrate-up migrate-down migrate-create sqlc token

help: ## List available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-18s %s\n", $$1, $$2}'

run: ## Run the API locally, loading .env when present
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; go run ./cmd/api

dev: ## One command: start Postgres, migrate, seed, run the API
	docker compose up -d postgres
	@printf 'waiting for postgres'; \
	until docker compose exec -T postgres pg_isready -U app -d app >/dev/null 2>&1; do \
		printf '.'; sleep 1; \
	done; echo ' ready'
	"$(MIGRATE)" -path db/migrations -database "$(DATABASE_URL)" up
	@$(MAKE) --no-print-directory seed
	@echo 'API on http://localhost:8080'
	@$(MAKE) --no-print-directory run

seed: ## Load local dev data (idempotent: safe to run on every make dev)
	@docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/demo.sql >/dev/null
	@docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/demo-roles.sql >/dev/null
	@docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/master-students.sql >/dev/null
	@echo 'seed loaded (demo accounts + master data + students)'

seed-demo: ## Load sample data for local testing
	@docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/demo.sql >/dev/null
	@docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U app -d app < db/seed/demo-roles.sql >/dev/null

build: ## Build the API binary into bin/
	go build -trimpath -ldflags "-s -w -X $(MODULE)/internal/app.Version=$(VERSION)" -o bin/$(APP_NAME) ./cmd/api

test: ## Run all tests (integration tests skip without TEST_DATABASE_URL)
	go test ./...

test-integration: ## Run integration tests against DATABASE_URL
	TEST_DATABASE_URL="$(DATABASE_URL)" go test -count=1 ./...

fmt: ## Format the code
	$(find_go_sources) gofmt -w {} +

fmt-check: ## Fail when the code is not gofmt-ed
	@files="$$($(find_go_sources) gofmt -l {} +)" || exit 1; \
	test -z "$$files" || { printf '%s\n' "$$files"; exit 1; }

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint
	golangci-lint run

tidy: ## Tidy go.mod and go.sum
	go mod tidy

check: fmt-check vet test build ## Fast local gate: format, vet, test, build

tools: ## Install local CLI tools
	go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

db-up: ## Start local Postgres
	docker compose up -d postgres

db-down: ## Stop local services
	docker compose down

migrate-up: ## Apply all migrations
	"$(MIGRATE)" -path db/migrations -database "$(DATABASE_URL)" up

migrate-down: ## Roll back one migration
	"$(MIGRATE)" -path db/migrations -database "$(DATABASE_URL)" down 1

migrate-create: ## Create a migration: make migrate-create name=add_x
	@if [ -z "$(name)" ]; then echo "usage: make migrate-create name=add_x"; exit 1; fi
	"$(MIGRATE)" create -ext sql -dir db/migrations -seq "$(name)"

sqlc: ## Regenerate the typed data layer
	sqlc generate

token: ## Mint a dev token: make token LOGIN=guru1
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; go run ./cmd/token -username "$(or $(LOGIN),guru1)"

test-restore: ## Restore a snapshot into a temporary database and compare its data
	docker compose exec -T postgres sh -s < scripts/restore-drill.sh
