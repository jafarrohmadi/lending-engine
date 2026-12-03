# ---- Variables ----
APP_NAME := crediq-server
DOCKER_COMPOSE := docker compose -f ../docker-compose.yml
GO := go

.PHONY: help build run test lint clean docker-up docker-down docker-build docker-logs

# ---- Help ----
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---- Go Commands ----
build: ## Build the Go binary
	$(GO) build -o bin/$(APP_NAME) ./cmd/server

run: ## Run the application locally
	$(GO) run ./cmd/server

test: ## Run all tests
	$(GO) test ./... -v -count=1

test-coverage: ## Run tests with coverage report
	$(GO) test ./... -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -html=coverage.out -o coverage.html

lint: ## Run golangci-lint
	golangci-lint run ./...

tidy: ## Tidy and verify dependencies
	$(GO) mod tidy
	$(GO) mod verify

fmt: ## Format Go code
	$(GO) fmt ./...

clean: ## Remove build artifacts
	rm -rf bin/ coverage.out coverage.html

# ---- Docker Commands ----
docker-up: ## Start all services (postgres, redis, server)
	$(DOCKER_COMPOSE) up -d --build

docker-down: ## Stop all services
	$(DOCKER_COMPOSE) down

docker-down-volumes: ## Stop all services and remove volumes
	$(DOCKER_COMPOSE) down -v

docker-build: ## Build Docker images without starting
	$(DOCKER_COMPOSE) build

docker-logs: ## Tail logs from all services
	$(DOCKER_COMPOSE) logs -f

docker-logs-server: ## Tail server logs only
	$(DOCKER_COMPOSE) logs -f server

docker-ps: ## Show running containers
	$(DOCKER_COMPOSE) ps

docker-restart: ## Restart all services
	$(DOCKER_COMPOSE) restart

# ---- Database ----
db-shell: ## Connect to PostgreSQL shell
	$(DOCKER_COMPOSE) exec postgres psql -U postgres -d crediq

redis-cli: ## Connect to Redis CLI
	$(DOCKER_COMPOSE) exec redis-core redis-cli

# ---- Development ----
dev: docker-up ## Start dev environment (services + watch)
	@echo "Services started. Run 'make run' to start the server locally."

dev-down: docker-down-volumes ## Tear down dev environment completely