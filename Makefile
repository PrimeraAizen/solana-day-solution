# JitoFlow Backend Makefile

# Variables
BINARY_NAME=jitoflow-backend
DOCKER_IMAGE=jitoflow-backend
DOCKER_TAG=latest
GO_VERSION=1.21

# Default target
.PHONY: help
help: ## Show this help message
	@echo "JitoFlow Backend - Available commands:"
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development
.PHONY: setup
setup: ## Set up development environment
	@echo "Setting up development environment..."
	go mod download
	go mod tidy
	cp .env.example .env
	@echo "✅ Setup complete! Please edit .env file with your configuration."

.PHONY: run
run: ## Run the application locally
	@echo "Running JitoFlow backend..."
	go run ./cmd/server

.PHONY: build
build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o $(BINARY_NAME) ./cmd/server
	@echo "✅ Binary built: $(BINARY_NAME)"

.PHONY: clean
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	go clean
	@echo "✅ Clean complete"

##@ Testing
.PHONY: test
test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

.PHONY: lint
lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run
	@echo "✅ Linting complete"

##@ Docker
.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "✅ Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

.PHONY: docker-run
docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run --rm -p 8080:8080 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-compose-up
docker-compose-up: ## Start services with docker-compose
	@echo "Starting services with docker-compose..."
	docker-compose up -d
	@echo "✅ Services started"

.PHONY: docker-compose-down
docker-compose-down: ## Stop services with docker-compose
	@echo "Stopping services with docker-compose..."
	docker-compose down
	@echo "✅ Services stopped"

.PHONY: docker-compose-logs
docker-compose-logs: ## View docker-compose logs
	docker-compose logs -f

##@ Deployment
.PHONY: deploy-build
deploy-build: ## Build for deployment
	@echo "Building for deployment..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s -X main.version=$(shell git describe --tags --always)" -o $(BINARY_NAME) ./cmd/server
	@echo "✅ Deployment binary built"

.PHONY: docker-push
docker-push: docker-build ## Push Docker image to registry
	@echo "Pushing Docker image to registry..."
	# Update this with your actual registry
	# docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) your-registry.com/$(DOCKER_IMAGE):$(DOCKER_TAG)
	# docker push your-registry.com/$(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "⚠️  Update the docker-push target with your registry details"

##@ Code Quality
.PHONY: fmt
fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	@echo "✅ Code formatted"

.PHONY: vet
vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...
	@echo "✅ Vet complete"

.PHONY: mod-tidy
mod-tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	go mod tidy
	@echo "✅ Modules tidied"

.PHONY: security
security: ## Run security scan
	@echo "Running security scan..."
	gosec ./...
	@echo "✅ Security scan complete"

##@ Utilities
.PHONY: deps
deps: ## Install development dependencies
	@echo "Installing development dependencies..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@echo "✅ Dependencies installed"

.PHONY: check
check: fmt vet lint test ## Run all checks (format, vet, lint, test)
	@echo "✅ All checks passed"

.PHONY: generate-keypair
generate-keypair: ## Generate a new Solana keypair for tip account
	@echo "Generating new Solana keypair..."
	@echo "You need to have Solana CLI installed for this to work"
	solana-keygen new --no-bip39-passphrase --outfile tip-account.json
	@echo "Keypair generated in tip-account.json"
	@echo "To get base64 encoded private key for JITO_TIP_ACCOUNT_KEY:"
	@echo "base64 < tip-account.json"

.PHONY: dev
dev: setup run ## Set up and run development environment

.PHONY: all
all: clean deps fmt vet lint test build ## Run complete build pipeline

##@ Full Stack Development
.PHONY: setup-all
setup-all: setup setup-frontend ## Set up both backend and frontend
	@echo "✅ Full stack setup complete!"

.PHONY: setup-frontend
setup-frontend: ## Set up frontend development environment
	@echo "Setting up frontend environment..."
	@if [ ! -d "jitoflow-frontend/node_modules" ]; then \
		cd jitoflow-frontend && npm install; \
	fi
	@if [ ! -f "jitoflow-frontend/.env.local" ]; then \
		cd jitoflow-frontend && cp env.example .env.local; \
	fi
	@echo "✅ Frontend setup complete!"

.PHONY: install-frontend
install-frontend: ## Install frontend dependencies
	@echo "Installing frontend dependencies..."
	cd jitoflow-frontend && npm install
	@echo "✅ Frontend dependencies installed"

.PHONY: run-frontend
run-frontend: ## Run frontend development server
	@echo "Starting frontend development server..."
	cd jitoflow-frontend && npm run dev

.PHONY: build-frontend
build-frontend: ## Build frontend for production
	@echo "Building frontend..."
	cd jitoflow-frontend && npm run build
	@echo "✅ Frontend built successfully"

.PHONY: run-fullstack
run-fullstack: ## Run both backend and frontend concurrently
	@./scripts/dev.sh

.PHONY: start
start: run-fullstack ## Alias for run-fullstack (short command)

.PHONY: dev-fullstack
dev-fullstack: setup-all run-fullstack ## Set up and run full stack development environment

.PHONY: stop-all
stop-all: ## Stop all running services
	@echo "Stopping all services..."
	@pkill -f "go run ./cmd/server" 2>/dev/null || true
	@pkill -f "next dev" 2>/dev/null || true
	@pkill -f "jitoflow-backend" 2>/dev/null || true
	@echo "✅ All services stopped"

.PHONY: clean-all
clean-all: clean ## Clean all build artifacts (backend and frontend)
	@echo "Cleaning frontend artifacts..."
	@if [ -d "jitoflow-frontend/.next" ]; then \
		cd jitoflow-frontend && rm -rf .next; \
	fi
	@if [ -d "jitoflow-frontend/out" ]; then \
		cd jitoflow-frontend && rm -rf out; \
	fi
	@echo "✅ All artifacts cleaned"

.PHONY: test-all
test-all: test ## Run tests for both backend and frontend
	@echo "Running frontend tests..."
	cd jitoflow-frontend && npm run type-check
	@echo "✅ All tests completed"

.PHONY: build-all
build-all: build build-frontend ## Build both backend and frontend
	@echo "✅ Full stack build complete!"

##@ Information
.PHONY: version
version: ## Show version information
	@echo "Go version: $(shell go version)"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"
	@echo "Built: $(shell date)"

.PHONY: status
status: ## Show project status
	@echo "Project: JitoFlow DEX Aggregator"
	@echo "Backend Binary: $(BINARY_NAME)"
	@echo "Docker Image: $(DOCKER_IMAGE):$(DOCKER_TAG)"
	@echo "Go Version: $(GO_VERSION)"
	@echo ""
	@echo "🚀 Full Stack Quick Start:"
	@echo "1. make setup-all           # Set up both backend and frontend"
	@echo "2. make start               # Run both services (alias for run-fullstack)"
	@echo "3. Open http://localhost:3000 in your browser"
	@echo ""
	@echo "📋 Full Stack Commands:"
	@echo "- make start                # Start both services (recommended)"
	@echo "- make run-fullstack        # Start both services (full name)"
	@echo "- make dev-fullstack        # Setup and start both services"
	@echo "- make stop-all             # Stop all services"
	@echo "- make setup-all            # Set up both environments"
	@echo "- make build-all            # Build both projects"
	@echo "- make clean-all            # Clean all artifacts"
	@echo ""
	@echo "📋 Individual Commands:"
	@echo "- make run                  # Backend only (port 8080)"
	@echo "- make run-frontend         # Frontend only (port 3000)"
