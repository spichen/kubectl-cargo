# Makefile for kubectl-cargo

VERSION ?= 1.0.0
BINARY_NAME = kubectl-cargo
GO = go
GOFLAGS = -v
LDFLAGS = -ldflags "-X main.version=$(VERSION)"

# Build variables
BUILD_DIR = build
DIST_DIR = dist

# Platform targets
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: all build install clean test lint deps help

all: build

## build: Build the binary for current platform
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/kubectl-cargo

## install: Install the binary to /usr/local/bin
install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "Installation complete. Try: kubectl cargo version"

## build-all: Build for all platforms
build-all: clean
	@echo "Building for all platforms..."
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} $(GO) build $(LDFLAGS) \
			-o $(DIST_DIR)/$(BINARY_NAME)-$${platform%/*}-$${platform#*/} ./cmd/kubectl-cargo; \
		echo "Built $(DIST_DIR)/$(BINARY_NAME)-$${platform%/*}-$${platform#*/}"; \
	done
	@echo "All builds complete!"

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR) $(DIST_DIR)
	@echo "Clean complete!"

## test: Run tests
test:
	@echo "Running tests..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	@echo "Tests complete!"

## test-coverage: Run tests with coverage report
test-coverage: test
	@echo "Generating coverage report..."
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## lint: Run linters
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2" && exit 1)
	golangci-lint run ./...
	@echo "Linting complete!"

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies downloaded!"

## run-pack: Run pack command (example)
run-pack:
	$(GO) run ./cmd/kubectl-cargo pack ./examples/sample-chart -o sample-cargo.tar.gz

## run-deploy: Run deploy command (example)
run-deploy:
	$(GO) run ./cmd/kubectl-cargo deploy sample-cargo.tar.gz \
		--registry localhost:5000 \
		--release-name sample \
		--namespace default

## docker-build: Build Docker image for testing
docker-build:
	docker build -t kubectl-cargo:$(VERSION) .

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

.DEFAULT_GOAL := help
