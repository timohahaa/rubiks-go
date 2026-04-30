.DEFAULT_GOAL := help

# =============================================================================
# Variables
# =============================================================================

PLATFORM := $(shell uname)

ifeq ($(PLATFORM), Darwin)
	BUILD_ENVPARMS := GOOS=darwin GOARCH=arm64 CGO_ENABLED=0
endif
ifeq ($(PLATFORM), Linux)
	BUILD_ENVPARMS := GOOS=linux GOARCH=amd64 CGO_ENABLED=0
endif

BINARY_NAME := rubiks
BUILD_DIR := .build
MAIN_PATH := cmd/rubiks/main.go
PROFILE_DIR := profiles

# =============================================================================
# Targets
# =============================================================================

.PHONY: help
help: ## Display available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the binary
	@mkdir -p $(BUILD_DIR)
	@$(BUILD_ENVPARMS) go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: clean
clean: ## Remove build artifacts and profiles
	@rm -rf $(BUILD_DIR) $(PROFILE_DIR) coverage.out coverage.html
	@echo "Clean"

.PHONY: test
test: ## Run tests with race detector and coverage
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

.PHONY: bench
bench: ## Run benchmarks
	@go test -bench=. -benchmem -run=^$$ ./...

.PHONY: bench-profile
bench-profile: ## Run benchmarks with CPU and memory profiling
	@mkdir -p $(PROFILE_DIR)
	@go test -bench=. -run=^$$ -cpuprofile=$(PROFILE_DIR)/cpu.prof -memprofile=$(PROFILE_DIR)/mem.prof ./pkg/twophase/
	@echo ""
	@echo "Profiles saved to $(PROFILE_DIR)/"
	@echo "  CPU: go tool pprof $(PROFILE_DIR)/cpu.prof"
	@echo "  Mem: go tool pprof $(PROFILE_DIR)/mem.prof"
