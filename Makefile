# ===========================================
# Wallet Agent - Makefile
# ===========================================
# Run `make help` to see all available commands
# ===========================================

.PHONY: help setup dev dev-backend dev-frontend build test lint clean docker-up docker-down

# Default target
help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---------------------------
# Setup
# ---------------------------

setup: ## Install all dependencies (Go + Node)
	@echo "==> Installing Go dependencies..."
	cd backend && go mod download
	@echo "==> Installing Node dependencies..."
	cd frontend && npm install
	@echo "==> Setup complete! Copy .env.example to .env and add your API keys."
	@echo "    cp .env.example .env"

# ---------------------------
# Development
# ---------------------------

dev: ## Start both frontend and backend for local development
	@echo "Starting backend and frontend..."
	@make dev-backend &
	@make dev-frontend &
	@wait

dev-backend: ## Start Go backend server (hot-reload with go run)
	cd backend && go run ./cmd/server

dev-frontend: ## Start React frontend dev server
	cd frontend && npm run dev

# ---------------------------
# Build
# ---------------------------

build: build-backend build-frontend ## Build both backend and frontend

build-backend: ## Build Go backend binary
	cd backend && go build -o ./server ./cmd/server

build-frontend: ## Build React frontend for production
	cd frontend && npm run build

# ---------------------------
# Test & Lint
# ---------------------------

test: ## Run all tests
	cd backend && go test ./... -v -race

lint: lint-backend lint-frontend ## Run linters for both backend and frontend

lint-backend: ## Run Go linter
	cd backend && go vet ./...

lint-frontend: ## Run frontend linter
	cd frontend && npm run lint

# ---------------------------
# Docker
# ---------------------------

docker-up: ## Start services with Docker Compose
	docker compose up --build

docker-down: ## Stop Docker Compose services
	docker compose down

# ---------------------------
# Cleanup
# ---------------------------

clean: ## Remove build artifacts
	rm -f backend/server
	rm -rf frontend/dist
	@echo "Cleaned build artifacts."
