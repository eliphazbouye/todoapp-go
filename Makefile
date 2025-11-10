# Build variables
BINARY_NAME=todo
BUILD_DIR=bin
CMD_DIR=cmd/todo
VERSION=$(shell git describe --tags --always --dirty)
COMMIT=$(shell git rev-parse --short HEAD)
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%SZ)

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

.PHONY: all build clean test lint install help

# Default target
all: clean lint test build

## build: Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -ldflags="-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME)" -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Built $(BINARY_NAME) in $(BUILD_DIR)/"

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## lint: Run linters
lint:
	@echo "Running linters..."
	$(GOLINT) run ./...

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)

## install: Install dependencies
install:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

## run: Run the application directly
run:
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run ./$(CMD_DIR)

## dev: Run with hot reload (if you have air or similar)
dev:
	@echo "Starting development mode..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "Install air for hot reload: go install github.com/cosmtrek/air@latest"; \
		$(GOCMD) run ./$(CMD_DIR); \
	fi

## format: Format code
format:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

## help: Show this help message
help:
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'