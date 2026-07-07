.DEFAULT_GOAL := help

BACKEND_DIR := backend
FRONTEND_DIR := frontend

# Load .env for Make variable expansion (e.g. redis-check), but do not export
# to child processes — PORT=8080 would make Next.js bind the backend port.
ifneq (,$(wildcard ./.env))
include .env
endif

define RUN_WITH_ENV
	set -a && [ -f .env ] && . ./.env && set +a && $(1)
endef

.PHONY: help setup env dev dev-backend dev-frontend stop \
        install install-backend install-frontend \
        build build-backend build-frontend \
        test test-backend test-frontend lint \
        docker-up docker-down docker-build docker-logs \
        redis-check clean

help: ## Show available commands
	@grep -hE '^[a-zA-Z0-9_-]+:.*##' Makefile | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

setup: env install ## Bootstrap local dev (env files + dependencies)
	@echo "Setup complete. Run: make dev"

env: ## Create .env and frontend/.env.local from examples if missing
	@test -f .env || cp .env.example .env
	@test -f $(FRONTEND_DIR)/.env.local || cp $(FRONTEND_DIR)/.env.local.example $(FRONTEND_DIR)/.env.local

install: install-backend install-frontend ## Install all dependencies

install-backend: ## Download Go modules
	cd $(BACKEND_DIR) && go mod download

install-frontend: ## Install npm packages
	cd $(FRONTEND_DIR) && npm install

dev: stop ## Run backend and frontend concurrently
	$(MAKE) -j2 dev-backend dev-frontend

stop: ## Stop local dev servers on ports 3000 and 8080
	@for port in 3000 8080; do \
		pids=$$(lsof -t -i:$$port 2>/dev/null); \
		if [ -n "$$pids" ]; then \
			echo "Stopping port $$port (PID $$pids)"; \
			kill $$pids 2>/dev/null || true; \
		fi; \
	done

dev-backend: ## Run Go API server (loads .env)
	@$(call RUN_WITH_ENV,cd $(BACKEND_DIR) && go run ./cmd/server)

dev-frontend: ## Run Next.js dev server (port 3000)
	cd $(FRONTEND_DIR) && PORT=3000 npm run dev

build: build-backend build-frontend ## Build backend binary and frontend app

build-backend: ## Build Go server binary
	@$(call RUN_WITH_ENV,cd $(BACKEND_DIR) && go build -o bin/server ./cmd/server)

build-frontend: ## Build Next.js for production
	cd $(FRONTEND_DIR) && npm run build

test: test-backend test-frontend ## Run all tests

test-backend: ## Run Go unit tests
	cd $(BACKEND_DIR) && go test ./... -count=1

test-frontend: ## Run frontend lint and e2e tests
	cd $(FRONTEND_DIR) && npm run lint && npm run test:e2e

lint: ## Lint frontend
	cd $(FRONTEND_DIR) && npm run lint

docker-up: ## Start full stack with Docker Compose
	docker compose up --build

docker-down: ## Stop Docker Compose stack
	docker compose down

docker-build: ## Build Docker images without starting
	docker compose build

docker-logs: ## Follow Docker Compose logs
	docker compose logs -f

redis-check: ## Test Redis connection using REDIS_URL from .env
	@test -n "$(REDIS_URL)" || (echo "REDIS_URL is empty — set it in .env" && exit 1)
	@echo "REDIS_URL=$(REDIS_URL)"
	@redis-cli -u "$(REDIS_URL)" ping

clean: ## Remove build artifacts
	rm -rf $(BACKEND_DIR)/bin
	rm -rf $(FRONTEND_DIR)/.next $(FRONTEND_DIR)/test-results
