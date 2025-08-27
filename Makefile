.PHONY: build run test docker-up docker-down migrate-up migrate-down lint fmt tidy help

# Build variables
BINARY_NAME=otel-demo
DOCKER_IMAGE=otel-demo:latest
DOCKER_COMPOSE_FILE=docker-compose.yml

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOMOD=$(GOCMD) mod
GOTEST=$(GOCMD) test
GOFMT=gofmt
GOLINT=golangci-lint

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application binary
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) -o bin/$(BINARY_NAME) -v cmd/main.go

run: ## Run the application locally
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run cmd/main.go

test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

test-short: ## Run short tests
	@echo "Running short tests..."
	$(GOTEST) -v -short ./...

benchmark: ## Run benchmarks
	@echo "Running benchmarks..."
	$(GOTEST) -v -bench=. -benchmem ./...

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-up: ## Start all services with Docker Compose
	@echo "Starting services with Docker Compose..."
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

docker-down: ## Stop all services
	@echo "Stopping services..."
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

docker-logs: ## Show logs from all services
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

docker-restart: docker-down docker-up ## Restart all services

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d otel_demo -f /docker-entrypoint-initdb.d/001_create_users_table.sql

migrate-down: ## Run database migrations down
	@echo "Running migrations down..."
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d otel_demo -c "DROP TABLE IF EXISTS users CASCADE;"

migrate-status: ## Check migration status
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U postgres -d otel_demo -c "\dt"

lint: ## Run linter
	@echo "Running linter..."
	$(GOLINT) run

fmt: ## Format Go code
	@echo "Formatting code..."
	$(GOFMT) -s -w .

tidy: ## Tidy go modules
	@echo "Tidying modules..."
	$(GOMOD) tidy
	$(GOMOD) verify

vendor: ## Download dependencies to vendor folder
	@echo "Vendoring dependencies..."
	$(GOMOD) vendor

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf coverage.out coverage.html
	docker-compose -f $(DOCKER_COMPOSE_FILE) down --volumes --remove-orphans
	docker system prune -f

dev: ## Start development environment
	@echo "Starting development environment..."
	make docker-up
	@echo "Waiting for services to be ready..."
	sleep 10
	make migrate-up

load-test: ## Run load test (requires hey tool)
	@echo "Running load test..."
	@if ! command -v hey >/dev/null 2>&1; then \
		echo "hey is not installed. Install with: go install github.com/rakyll/hey@latest"; \
		exit 1; \
	fi
	hey -n 1000 -c 10 -m GET http://localhost:8080/health

generate-sample-data: ## Generate sample data
	@echo "Generating sample users..."
	@for i in $$(seq 1 10); do \
		curl -X POST http://localhost:8080/api/v1/users \
			-H "Content-Type: application/json" \
			-d "{\"name\":\"User $$i\",\"email\":\"user$$i@example.com\"}"; \
		echo ""; \
	done

health-check: ## Check if services are healthy
	@echo "Checking service health..."
	@curl -f http://localhost:8080/health || echo "App is not healthy"
	@curl -f http://localhost:9090/-/healthy || echo "Prometheus is not healthy"
	@curl -f http://localhost:3100/ready || echo "Loki is not healthy"
	@curl -f http://localhost:3000/api/health || echo "Grafana is not healthy"

logs-app: ## Show application logs
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f app

logs-db: ## Show database logs
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f postgres

dashboard: ## Open Grafana dashboard
	@echo "Opening Grafana dashboard..."
	@echo "URL: http://localhost:3000"
	@echo "Username: admin"
	@echo "Password: admin"
	@if command -v open >/dev/null 2>&1; then \
		open http://localhost:3000; \
	fi

jaeger: ## Open Jaeger UI
	@echo "Opening Jaeger UI..."
	@echo "URL: http://localhost:16686"
	@if command -v open >/dev/null 2>&1; then \
		open http://localhost:16686; \
	fi

prometheus: ## Open Prometheus UI
	@echo "Opening Prometheus UI..."
	@echo "URL: http://localhost:9090"
	@if command -v open >/dev/null 2>&1; then \
		open http://localhost:9090; \
	fi

install-deps: ## Install development dependencies
	@echo "Installing development dependencies..."
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	@if ! command -v hey >/dev/null 2>&1; then \
		go install github.com/rakyll/hey@latest; \
	fi

all: tidy fmt lint test build ## Run all checks and build