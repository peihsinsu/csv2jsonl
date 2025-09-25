# csv2jsonl Makefile

# Variables
APP_NAME := csv2jsonl
VERSION := 0.1.0
BUILD_DIR := build
BINARY_NAME := $(APP_NAME)

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt

# Build flags
LDFLAGS := -ldflags "-X main.VERSION=$(VERSION) -s -w"
BUILD_FLAGS := $(LDFLAGS)

# Platform specific variables
PLATFORMS := windows/amd64 windows/386 linux/amd64 linux/386 linux/arm64 darwin/amd64 darwin/arm64
PLATFORM_BINARIES := $(foreach platform,$(PLATFORMS),$(BUILD_DIR)/$(APP_NAME)-$(subst /,-,$(platform))$(if $(findstring windows,$(platform)),.exe))

.PHONY: all build clean test coverage run help install deps fmt lint vet build-all

# Default target
all: clean deps test build

# Help target
help:
	@echo "Available targets:"
	@echo "  all        - Clean, install deps, test, and build"
	@echo "  build      - Build for current platform"
	@echo "  build-all  - Build for all platforms"
	@echo "  clean      - Clean build artifacts"
	@echo "  test       - Run tests"
	@echo "  coverage   - Run tests with coverage report"
	@echo "  run        - Run the application"
	@echo "  install    - Install the application"
	@echo "  deps       - Download and tidy dependencies"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run golint"
	@echo "  vet        - Run go vet"
	@echo "  help       - Show this help"

# Build for current platform
build: deps fmt vet
	@echo "Building $(APP_NAME) for current platform..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "Build completed: $(BUILD_DIR)/$(BINARY_NAME)"

# Build for all platforms
build-all: deps fmt vet
	@echo "Building $(APP_NAME) for all platforms..."
	@mkdir -p $(BUILD_DIR)
	@$(foreach platform,$(PLATFORMS), \
		echo "Building for $(platform)..."; \
		GOOS=$(word 1,$(subst /, ,$(platform))) GOARCH=$(word 2,$(subst /, ,$(platform))) \
		$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(APP_NAME)-$(subst /,-,$(platform))$(if $(findstring windows,$(platform)),.exe) . ; \
	)
	@echo "All builds completed in $(BUILD_DIR)/"
	@ls -la $(BUILD_DIR)/

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	@echo "Clean completed"

# Run tests
test: deps
	@echo "Running tests..."
	$(GOTEST) -v ./...
	@echo "Tests completed"

# Run tests with coverage
coverage: deps
	@echo "Running tests with coverage..."
	@mkdir -p $(BUILD_DIR)
	$(GOTEST) -v -coverprofile=$(BUILD_DIR)/coverage.out ./...
	$(GOCMD) tool cover -html=$(BUILD_DIR)/coverage.out -o $(BUILD_DIR)/coverage.html
	@echo "Coverage report generated: $(BUILD_DIR)/coverage.html"

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME) --help

# Install the application to GOPATH/bin
install: deps fmt vet test
	@echo "Installing $(APP_NAME)..."
	$(GOCMD) install $(BUILD_FLAGS) .
	@echo "Installation completed"

# Download and tidy dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOGET) ./...
	$(GOMOD) tidy
	$(GOMOD) verify
	@echo "Dependencies updated"

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Code formatted"

# Run golint (requires golint to be installed)
lint:
	@echo "Running golint..."
	@if command -v golint >/dev/null 2>&1; then \
		golint ./...; \
	else \
		echo "golint not found. Install with: go install golang.org/x/lint/golint@latest"; \
	fi

# Run go vet
vet:
	@echo "Running go vet..."
	$(GOCMD) vet ./...
	@echo "Vet completed"

# Test with sample files
test-samples: build
	@echo "Testing with sample files..."
	@echo "Testing basic CSV conversion..."
	./$(BUILD_DIR)/$(BINARY_NAME) samples/simple.csv
	@echo ""
	@echo "Testing semicolon delimiter..."
	./$(BUILD_DIR)/$(BINARY_NAME) -d ';' samples/semicolon.csv
	@echo ""
	@echo "Testing pipe input..."
	cat samples/simple.csv | ./$(BUILD_DIR)/$(BINARY_NAME)
	@echo ""
	@echo "Testing no header..."
	./$(BUILD_DIR)/$(BINARY_NAME) --no-header --header "name,age,city" samples/no_header.csv
	@echo "Sample tests completed"

# Check prerequisites
check-prereq:
	@echo "Checking prerequisites..."
	@command -v go >/dev/null 2>&1 || { echo "Go is not installed. Please install Go first."; exit 1; }
	@echo "Go version: $$(go version)"
	@echo "Prerequisites check passed"

# Development setup
dev-setup: check-prereq
	@echo "Setting up development environment..."
	@if ! command -v golint >/dev/null 2>&1; then \
		echo "Installing golint..."; \
		go install golang.org/x/lint/golint@latest; \
	fi
	@echo "Development environment setup completed"

# Release build (optimized)
release: clean deps test
	@echo "Building release version..."
	@mkdir -p $(BUILD_DIR)/release
	@$(foreach platform,$(PLATFORMS), \
		echo "Building release for $(platform)..."; \
		GOOS=$(word 1,$(subst /, ,$(platform))) GOARCH=$(word 2,$(subst /, ,$(platform))) \
		CGO_ENABLED=0 $(GOBUILD) -a -installsuffix cgo $(BUILD_FLAGS) \
		-o $(BUILD_DIR)/release/$(APP_NAME)-$(VERSION)-$(subst /,-,$(platform))$(if $(findstring windows,$(platform)),.exe) . ; \
	)
	@echo "Release builds completed in $(BUILD_DIR)/release/"
	@ls -la $(BUILD_DIR)/release/

# Create distribution packages
dist: release
	@echo "Creating distribution packages..."
	@mkdir -p $(BUILD_DIR)/dist
	@cd $(BUILD_DIR)/release && for binary in *; do \
		platform=$${binary#$(APP_NAME)-$(VERSION)-}; \
		platform=$${platform%.*}; \
		echo "Creating package for $$platform..."; \
		if [[ "$$binary" == *".exe" ]]; then \
			zip -q ../dist/$(APP_NAME)-$(VERSION)-$$platform.zip $$binary; \
		else \
			tar -czf ../dist/$(APP_NAME)-$(VERSION)-$$platform.tar.gz $$binary; \
		fi; \
	done
	@echo "Distribution packages created in $(BUILD_DIR)/dist/"
	@ls -la $(BUILD_DIR)/dist/

# Show build information
info:
	@echo "Build Information:"
	@echo "  App Name: $(APP_NAME)"
	@echo "  Version: $(VERSION)"
	@echo "  Build Directory: $(BUILD_DIR)"
	@echo "  Platforms: $(PLATFORMS)"
	@echo "  Go Version: $$(go version)"
	@echo "  Build Flags: $(BUILD_FLAGS)"