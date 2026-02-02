# Makefile for Go gRPC Monorepo

.PHONY: help build run test clean docker-build docker-run docker-stop deps

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# Dependencies
deps: ## Download Go dependencies
	cd go && go mod download

# Build
build: ## Build all Go services
	cd go && go build -o bin/restaurant ./restaurant
	cd go && go build -o bin/order ./order

build-restaurant: ## Build restaurant service
	cd go && go build -o bin/restaurant ./restaurant

build-order: ## Build order service
	cd go && go build -o bin/order ./order

# Development
run-restaurant: ## Run restaurant service
	cd go && go run ./restaurant

run-order: ## Run order service
	cd go && go run ./order

# Testing
test: ## Run all tests
	cd go && go test ./...

test-restaurant: ## Test restaurant service
	cd go && go test ./restaurant/...

test-order: ## Test order service
	cd go && go test ./order/...

# Docker
docker-build: ## Build Docker images
	docker-compose -f go/docker-compose.yml build

docker-run: ## Run services with Docker Compose
	docker-compose -f go/docker-compose.yml up

docker-run-detached: ## Run services in background
	docker-compose -f go/docker-compose.yml up -d

docker-stop: ## Stop Docker services
	docker-compose -f go/docker-compose.yml down

docker-logs: ## Show Docker logs
	docker-compose -f go/docker-compose.yml logs -f

# Cleanup
clean: ## Clean build artifacts
	rm -rf go/bin
	docker-compose -f go/docker-compose.yml down --rmi all --volumes --remove-orphans

# Health checks
health-check: ## Check if services are running
	@echo "Checking restaurant service..."
	@curl -s http://localhost:50051 || echo "Restaurant gRPC service not responding"
	@echo "Checking order service..."
	@curl -s http://localhost:3001/order -X POST -H "Content-Type: application/json" -d '{"orderId":"test","item":"test","quantity":1}' || echo "Order REST API not responding"

# Development helpers
fmt: ## Format Go code
	cd go && go fmt ./...

vet: ## Run go vet
	cd go && go vet ./...

lint: deps ## Run golangci-lint (requires golangci-lint to be installed)
	cd go && golangci-lint run

# CI/CD
ci: deps fmt vet test ## Run CI pipeline locally