.PHONY: help build run dev clean test lint format deps air-install

# Variables
APP_NAME=file-upload
BUILD_DIR=bin
MAIN_PATH=main.go
PORT=8080
UPLOAD_DIR=./uploads

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Show this help message
	@echo "$(GREEN)File Upload Service - Make Commands$(NC)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make $(YELLOW)<target>$(NC)\n\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(YELLOW)%-15s$(NC) %s\n", $1, $2 }' $(MAKEFILE_LIST)

deps: ## Install dependencies
	@echo "$(GREEN)Installing dependencies...$(NC)"
	go mod tidy
	go mod download

air-install: ## Install air for live reloading
	@echo "$(GREEN)Installing air...$(NC)"
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	@echo "$(GREEN)Air installed successfully$(NC)"

dev: air-install ## Start development server with hot reload using air
	@echo "$(GREEN)Starting development server with air...$(NC)"
	@mkdir -p $(UPLOAD_DIR)
	air

build: deps ## Build the application
	@echo "$(GREEN)Building $(APP_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(GREEN)Build completed: $(BUILD_DIR)/$(APP_NAME)$(NC)"

run: build ## Build and run the application
	@echo "$(GREEN)Starting $(APP_NAME)...$(NC)"
	@mkdir -p $(UPLOAD_DIR)
	./$(BUILD_DIR)/$(APP_NAME) --port $(PORT) --upload-dir $(UPLOAD_DIR)

test: ## Run tests
	@echo "$(GREEN)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	@echo "$(GREEN)Tests completed$(NC)"

test-coverage: test ## Run tests with coverage report
	@echo "$(GREEN)Generating coverage report...$(NC)"
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

lint: ## Run linter
	@echo "$(GREEN)Running linter...$(NC)"
	@which golangci-lint > /dev/null || (echo "$(RED)golangci-lint not installed. Installing...$(NC)" && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

format: ## Format code
	@echo "$(GREEN)Formatting code...$(NC)"
	go fmt ./...
	goimports -w .

clean: ## Clean build artifacts
	@echo "$(GREEN)Cleaning...$(NC)"
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean -cache
	@echo "$(GREEN)Cleanup completed$(NC)"

docker-build: ## Build Docker image
	@echo "$(GREEN)Building Docker image...$(NC)"
	docker build -t $(APP_NAME):latest .

docker-run: docker-build ## Build and run Docker container
	@echo "$(GREEN)Running Docker container...$(NC)"
	docker run -p $(PORT):$(PORT) -v $(PWD)/uploads:/app/uploads $(APP_NAME):latest

mod-update: ## Update dependencies to latest versions
	@echo "$(GREEN)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy

security-check: ## Run security check
	@echo "$(GREEN)Running security check...$(NC)"
	@which gosec > /dev/null || go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	gosec ./...

benchmark: ## Run benchmarks
	@echo "$(GREEN)Running benchmarks...$(NC)"
	go test -bench=. -benchmem ./...

install: build ## Install the binary to system
	@echo "$(GREEN)Installing $(APP_NAME) to system...$(NC)"
	sudo cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/
	@echo "$(GREEN)Installation completed$(NC)"

# Development shortcuts
start: dev ## Alias for dev
server: dev ## Alias for dev
watch: dev ## Alias for dev

# Quick test commands
quick-test: ## Run tests without race detector (faster)
	@echo "$(GREEN)Running quick tests...$(NC)"
	go test ./...

integration-test: ## Run integration tests (if any)
	@echo "$(GREEN)Running integration tests...$(NC)"
	go test -tags=integration ./...
