.PHONY: all build test lint clean install help

BINARY_NAME=kubectl-oidc-login
SETUP_BINARY=setup-keycloak
VERSION?=0.1-alpha0
BUILD_DIR=bin
GO=go
GOFLAGS=-v

# Build information
BUILD_DATE=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# For development builds, use date+commit; for releases use VERSION
ifeq ($(VERSION),dev)
	LDFLAGS=-ldflags "-X main.Version=dev -X main.BuildDate=$(BUILD_DATE) -X main.GitCommit=$(GIT_COMMIT)"
else
	LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildDate=$(BUILD_DATE) -X main.GitCommit=$(GIT_COMMIT)"
endif

all: lint test build

help:
	@echo "Available targets:"
	@echo "  build       - Build binaries"
	@echo "  test        - Run tests"
	@echo "  lint        - Run linters"
	@echo "  clean       - Remove build artifacts"
	@echo "  install     - Install binaries to /usr/local/bin"
	@echo "  help        - Show this help"

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/kubectl-oidc-login
	@echo "Building $(SETUP_BINARY)..."
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(SETUP_BINARY) ./cmd/setup-keycloak
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME), $(BUILD_DIR)/$(SETUP_BINARY)"

test:
	@echo "Running tests..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	@echo "Tests complete"

lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found. Install: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...
	@echo "Lint complete"

clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out
	$(GO) clean
	@echo "Clean complete"

install: build
	@echo "Installing to /usr/local/bin..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	sudo cp $(BUILD_DIR)/$(SETUP_BINARY) /usr/local/bin/
	@echo "Install complete"

.DEFAULT_GOAL := help
