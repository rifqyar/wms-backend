# ============================================================
# WMS Backend — Makefile
# ============================================================
# Usage:
#   make help         Show this help
#   make run          Run locally (no reload)
#   make run-air      Run API with Air live reload
#   make build        Build the binary
#   make test         Run all tests
#   make docker-up    Start full Docker stack
#   make migrate-up   Apply database migrations
# ============================================================

BINARY_NAME     := wms-backend
BINARY_PATH     := ./bin/$(BINARY_NAME)
MAIN_PATH       := ./cmd/api/main.go
DOCKER_COMPOSE  := docker-compose.yml
MIGRATION_DIR   := ./migrations
DB_URL_CORE     ?= postgres://postgres:postgres@localhost:5432/wms_core?sslmode=disable
DB_URL_IAM      ?= postgres://postgres:postgres@localhost:5433/wms_iam?sslmode=disable

# Go settings.
GOFLAGS     := -trimpath
LDFLAGS     := -w -s
CGO_ENABLED := 0

.PHONY: help build run run-air seed-base seed-users seed-demo seed-master test lint fmt vet tidy clean \
        docker-up docker-down docker-logs docker-rebuild \
        migrate-up migrate-down migrate-create \
        mock generate install-tools check-tools

# ---- Default target -------------------------------------------
.DEFAULT_GOAL := help

help: ## Show available make targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---- Build ----------------------------------------------------
build: ## Compile the binary
	@echo ">> Building $(BINARY_NAME)..."
	@mkdir -p ./bin
	CGO_ENABLED=$(CGO_ENABLED) go build $(GOFLAGS) \
		-ldflags "$(LDFLAGS)" \
		-o $(BINARY_PATH) $(MAIN_PATH)
	@echo ">> Binary: $(BINARY_PATH)"

build-race: ## Build with race detector enabled
	go build -race -o $(BINARY_PATH) $(MAIN_PATH)

# ---- Run -------------------------------------------------------
run: ## Run the application locally
	go run $(MAIN_PATH)

run-air: ## Run API with live reload (requires: make install-tools)
	air

seed-base: ## Apply migrations and seed production-safe base data (no users)
	SEED_MODE=base go run ./cmd/seeder/

seed-users: ## Apply migrations and seed demo/login users manually
	SEED_MODE=users go run ./cmd/seeder/

seed-demo: ## Apply migrations and seed transactional demo data manually
	SEED_MODE=demo go run ./cmd/seeder/

seed-master: ## Apply migrations and seed base data, users, and demo data
	SEED_MODE=all go run ./cmd/seeder/

# ---- Test ------------------------------------------------------
test: ## Run all unit tests
	go test -v -race -count=1 ./...

test-cover: ## Run tests with coverage report
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo ">> Coverage report: coverage.html"

test-integration: ## Run integration tests (requires running DB)
	go test -v -race -tags=integration ./test/...

# ---- Code Quality ----------------------------------------------
lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format all Go source files
	gofmt -s -w .
	goimports -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy and verify go modules
	go mod tidy
	go mod verify

# ---- Cleanup ---------------------------------------------------
clean: ## Remove build artifacts
	@rm -rf ./bin ./coverage.out ./coverage.html
	@echo ">> Cleaned build artifacts"

# ---- Docker ----------------------------------------------------
docker-up: ## Start the full Docker Compose stack
	docker compose -f $(DOCKER_COMPOSE) up -d
	@echo ">> Stack started. API: http://localhost:8080"
	@echo ">> Health: http://localhost:8080/health/ready"
	@echo ">> Metrics: http://localhost:8080/metrics"

docker-down: ## Stop and remove containers
	docker compose -f $(DOCKER_COMPOSE) down

docker-logs: ## Follow application logs
	docker compose -f $(DOCKER_COMPOSE) logs -f wms-backend

docker-rebuild: ## Rebuild and restart the application container
	docker compose -f $(DOCKER_COMPOSE) up -d --build wms-backend

docker-clean: ## Stop containers and remove volumes (DESTRUCTIVE)
	docker compose -f $(DOCKER_COMPOSE) down -v --remove-orphans

# ---- Migrations (requires golang-migrate CLI) ------------------
migrate-up: ## Apply all pending migrations (core DB)
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL_CORE)" up

migrate-down: ## Rollback last migration (core DB)
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL_CORE)" down 1

migrate-status: ## Show migration status
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL_CORE)" version

migrate-create: ## Create new migration files (usage: make migrate-create NAME=add_xxx)
	@if [ -z "$(NAME)" ]; then echo "ERROR: NAME is required. Usage: make migrate-create NAME=add_xxx"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(NAME)

migrate-iam-up: ## Apply migrations to IAM database
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL_IAM)" up

# ---- Code Generation -------------------------------------------
mock: ## Generate mocks (requires mockery)
	mockery --all --dir ./internal --output ./test/mocks --outpkg mocks

generate: ## Run go generate
	go generate ./...

# ---- Utilities -------------------------------------------------
check-tools: ## Verify required tools are installed
	@which go         || (echo "ERROR: go not found"         && exit 1)
	@which docker     || (echo "ERROR: docker not found"     && exit 1)
	@which migrate    || (echo "WARN: golang-migrate not found (optional)")
	@which golangci-lint || (echo "WARN: golangci-lint not found (optional)")
	@echo ">> Tool check complete"

install-tools: ## Install development tools
	go install github.com/air-verse/air@latest
	go install github.com/vektra/mockery/v2@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo ">> Tools installed"
