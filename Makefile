# Aletheia Makefile
# Orchestration for Rust, Go, and Node.js components

.PHONY: all build dev test clean help
.PHONY: sentinel core oracle
.PHONY: infra-up infra-down infra-logs
.PHONY: docker-build docker-up docker-down

# Colors for output
CYAN := \033[36m
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
RESET := \033[0m

# Directories
ROOT_DIR := $(shell pwd)
SENTINEL_DIR := $(ROOT_DIR)/apps/sentinel
CORE_DIR := $(ROOT_DIR)/apps/core
ORACLE_DIR := $(ROOT_DIR)/apps/oracle
INFRA_DIR := $(ROOT_DIR)/infra

# Default target
all: help

#===============================================================================
# DEVELOPMENT
#===============================================================================

## dev: Start all services in development mode
dev: infra-up
	@echo "$(CYAN)Starting all services in development mode...$(RESET)"
	@$(MAKE) -j3 sentinel-dev core-dev oracle-dev

## dev-sentinel: Start Sentinel (Rust) in development mode
sentinel-dev:
	@echo "$(CYAN)Starting Sentinel (Rust)...$(RESET)"
	cd $(SENTINEL_DIR) && cargo watch -x run

## dev-core: Start Core (Go) in development mode
core-dev:
	@echo "$(CYAN)Starting Core (Go)...$(RESET)"
	cd $(CORE_DIR) && air

## dev-oracle: Start Oracle (Next.js) in development mode
oracle-dev:
	@echo "$(CYAN)Starting Oracle (Next.js)...$(RESET)"
	cd $(ORACLE_DIR) && pnpm dev

#===============================================================================
# BUILD
#===============================================================================

## build: Build all components
build: sentinel-build core-build oracle-build
	@echo "$(GREEN)All components built successfully!$(RESET)"

## build-sentinel: Build Sentinel (Rust) for release
sentinel-build:
	@echo "$(CYAN)Building Sentinel (Rust)...$(RESET)"
	cd $(SENTINEL_DIR) && cargo build --release

## build-core: Build Core (Go) for release
core-build:
	@echo "$(CYAN)Building Core (Go)...$(RESET)"
	cd $(CORE_DIR) && go build -o bin/core ./cmd/server

## build-oracle: Build Oracle (Next.js) for production
oracle-build:
	@echo "$(CYAN)Building Oracle (Next.js)...$(RESET)"
	cd $(ORACLE_DIR) && pnpm build

#===============================================================================
# TEST
#===============================================================================

## test: Run all tests
test: sentinel-test core-test oracle-test
	@echo "$(GREEN)All tests passed!$(RESET)"

## test-sentinel: Run Sentinel tests
sentinel-test:
	@echo "$(CYAN)Testing Sentinel (Rust)...$(RESET)"
	cd $(SENTINEL_DIR) && cargo test

## test-core: Run Core tests
core-test:
	@echo "$(CYAN)Testing Core (Go)...$(RESET)"
	cd $(CORE_DIR) && go test ./...

## test-oracle: Run Oracle tests
oracle-test:
	@echo "$(CYAN)Testing Oracle (Next.js)...$(RESET)"
	cd $(ORACLE_DIR) && pnpm test

#===============================================================================
# LINT & FORMAT
#===============================================================================

## lint: Lint all components
lint: sentinel-lint core-lint oracle-lint
	@echo "$(GREEN)All linting passed!$(RESET)"

## lint-sentinel: Lint Sentinel
sentinel-lint:
	@echo "$(CYAN)Linting Sentinel (Rust)...$(RESET)"
	cd $(SENTINEL_DIR) && cargo clippy -- -D warnings

## lint-core: Lint Core
core-lint:
	@echo "$(CYAN)Linting Core (Go)...$(RESET)"
	cd $(CORE_DIR) && golangci-lint run

## lint-oracle: Lint Oracle
oracle-lint:
	@echo "$(CYAN)Linting Oracle (Next.js)...$(RESET)"
	cd $(ORACLE_DIR) && pnpm lint

## fmt: Format all code
fmt: sentinel-fmt core-fmt
	@echo "$(CYAN)Formatting Node.js code...$(RESET)"
	pnpm format
	@echo "$(GREEN)All code formatted!$(RESET)"

## fmt-sentinel: Format Sentinel
sentinel-fmt:
	@echo "$(CYAN)Formatting Sentinel (Rust)...$(RESET)"
	cd $(SENTINEL_DIR) && cargo fmt

## fmt-core: Format Core
core-fmt:
	@echo "$(CYAN)Formatting Core (Go)...$(RESET)"
	cd $(CORE_DIR) && gofmt -w .

#===============================================================================
# INFRASTRUCTURE
#===============================================================================

## infra-up: Start infrastructure services (Redpanda, ClickHouse)
infra-up:
	@echo "$(CYAN)Starting infrastructure services...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml up -d redpanda clickhouse
	@echo "$(GREEN)Infrastructure services started!$(RESET)"
	@echo "  - Redpanda: localhost:9092"
	@echo "  - Redpanda Console: localhost:8080"
	@echo "  - ClickHouse: localhost:8123 (HTTP), localhost:9000 (Native)"

## infra-down: Stop infrastructure services
infra-down:
	@echo "$(YELLOW)Stopping infrastructure services...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml down

## infra-logs: View infrastructure logs
infra-logs:
	docker compose -f $(INFRA_DIR)/docker-compose.yml logs -f

## infra-reset: Reset infrastructure (removes volumes)
infra-reset:
	@echo "$(RED)Resetting infrastructure (this will delete all data)...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml down -v
	@echo "$(GREEN)Infrastructure reset complete!$(RESET)"

#===============================================================================
# DOCKER
#===============================================================================

## docker-build: Build all Docker images
docker-build:
	@echo "$(CYAN)Building all Docker images...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml build

## docker-up: Start all services with Docker Compose
docker-up:
	@echo "$(CYAN)Starting all services...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml up -d
	@echo "$(GREEN)All services started!$(RESET)"
	@echo "  - Sentinel: localhost:3000"
	@echo "  - Core API: localhost:8080"
	@echo "  - Oracle Dashboard: localhost:3001"

## docker-down: Stop all Docker services
docker-down:
	@echo "$(YELLOW)Stopping all services...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml down

## docker-logs: View all service logs
docker-logs:
	docker compose -f $(INFRA_DIR)/docker-compose.yml logs -f

#===============================================================================
# SETUP
#===============================================================================

## setup: Initial project setup
setup: setup-deps setup-infra
	@echo "$(GREEN)Project setup complete!$(RESET)"

## setup-deps: Install all dependencies
setup-deps:
	@echo "$(CYAN)Installing Node.js dependencies...$(RESET)"
	pnpm install
	@echo "$(CYAN)Installing Rust dependencies...$(RESET)"
	cd $(SENTINEL_DIR) && cargo fetch
	@echo "$(CYAN)Installing Go dependencies...$(RESET)"
	cd $(CORE_DIR) && go mod download

## setup-infra: Setup infrastructure
setup-infra:
	@echo "$(CYAN)Pulling Docker images...$(RESET)"
	docker compose -f $(INFRA_DIR)/docker-compose.yml pull

## setup-tools: Install development tools
setup-tools:
	@echo "$(CYAN)Installing development tools...$(RESET)"
	# Rust tools
	cargo install cargo-watch
	# Go tools
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)Development tools installed!$(RESET)"

#===============================================================================
# CLEAN
#===============================================================================

## clean: Clean all build artifacts
clean: sentinel-clean core-clean oracle-clean
	@echo "$(CYAN)Cleaning root node_modules...$(RESET)"
	rm -rf node_modules
	@echo "$(GREEN)All build artifacts cleaned!$(RESET)"

## clean-sentinel: Clean Sentinel build artifacts
sentinel-clean:
	@echo "$(CYAN)Cleaning Sentinel...$(RESET)"
	cd $(SENTINEL_DIR) && cargo clean

## clean-core: Clean Core build artifacts
core-clean:
	@echo "$(CYAN)Cleaning Core...$(RESET)"
	cd $(CORE_DIR) && rm -rf bin/

## clean-oracle: Clean Oracle build artifacts
oracle-clean:
	@echo "$(CYAN)Cleaning Oracle...$(RESET)"
	cd $(ORACLE_DIR) && rm -rf .next/ out/

#===============================================================================
# UTILITIES
#===============================================================================

## logs-send: Send test log to Sentinel
logs-send:
	@echo "$(CYAN)Sending test log to Sentinel...$(RESET)"
	curl -X POST http://localhost:3000/ingest \
		-H "Content-Type: application/json" \
		-H "X-API-Key: ak_test_key" \
		-d '{"level":"INFO","body":"Test log from Makefile","service_name":"test-service"}'

## db-shell: Open ClickHouse shell
db-shell:
	docker exec -it aletheia-clickhouse clickhouse-client

## kafka-topics: List Kafka topics
kafka-topics:
	docker exec -it aletheia-redpanda rpk topic list

#===============================================================================
# HELP
#===============================================================================

## help: Show this help message
help:
	@echo ""
	@echo "$(CYAN)Aletheia - AIOps & Observability Platform$(RESET)"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "$(GREEN)Development:$(RESET)"
	@grep -E '^## dev' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Build:$(RESET)"
	@grep -E '^## build|^## \w+-build' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Test:$(RESET)"
	@grep -E '^## test' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Infrastructure:$(RESET)"
	@grep -E '^## infra|^## docker' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Setup:$(RESET)"
	@grep -E '^## setup' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Utilities:$(RESET)"
	@grep -E '^## (logs-send|db-shell|kafka-topics|clean|lint|fmt)' $(MAKEFILE_LIST) | sed -e 's/^## /  /' | awk -F': ' '{printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2}'
	@echo ""
