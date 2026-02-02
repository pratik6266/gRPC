# Makefile for gRPC Monorepo

.PHONY: help install build test clean docker-build docker-run docker-stop lint format

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# Installation
install: ## Install all dependencies
	yarn install

install-ci: ## Install dependencies for CI (frozen lockfile)
	yarn install --frozen-lockfile

# Development
dev-restaurant: ## Start restaurant service in development
	yarn workspace @grpc-monorepo/restaurant start

dev-order: ## Start order service in development
	yarn workspace @grpc-monorepo/order start

dev: ## Start all services in development (requires tmux or similar)
	@echo "Starting services... Run these in separate terminals:"
	@echo "  make dev-restaurant"
	@echo "  make dev-order"

# Testing
test: ## Run tests for all packages
	yarn workspaces foreach run test

test-order: ## Run tests for order service
	yarn workspace @grpc-monorepo/order test

test-restaurant: ## Run tests for restaurant service
	yarn workspace @grpc-monorepo/restaurant test

test-utils: ## Run tests for utils package
	yarn workspace @grpc-monorepo/utils test

# Linting and Formatting
lint: ## Run linting across all packages
	yarn workspaces foreach run lint

format: ## Format code across all packages
	yarn workspaces foreach run format

# Docker
docker-build: ## Build Docker images
	docker-compose build

docker-run: ## Run services with Docker Compose
	docker-compose up

docker-run-detached: ## Run services in background with Docker Compose
	docker-compose up -d

docker-stop: ## Stop Docker services
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f

# Cleanup
clean: ## Clean node_modules and build artifacts
	yarn workspaces foreach run clean
	rm -rf node_modules

clean-docker: ## Clean Docker containers and images
	docker-compose down --rmi all --volumes --remove-orphans

# Health checks
health-check: ## Check if services are running
	@echo "Checking restaurant service..."
	@curl -s http://localhost:50051 || echo "Restaurant gRPC service not responding"
	@echo "Checking order service..."
	@curl -s http://localhost:3000/order -X POST -H "Content-Type: application/json" -d '{"orderId":"test","item":"test","quantity":1}' || echo "Order REST API not responding"

# CI/CD
ci: install-ci lint test ## Run CI pipeline locally