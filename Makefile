# Binary name
BINARY_NAME=cda

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOINSTALL=$(GOCMD) install
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-s -w"
BUILD_FLAGS=-trimpath

.PHONY: all build install clean test tidy help

# Default target
all: build

# Build the binary
build:
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BINARY_NAME) .

# Install the binary to $GOPATH/bin or $GOBIN
install:
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(shell go env GOPATH)/bin/$(BINARY_NAME) .

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

# Run tests
test:
	$(GOTEST) -v ./...

# Tidy go.mod
tidy:
	$(GOMOD) tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  make build   - Build the binary (default)"
	@echo "  make install - Install the binary to \$$GOPATH/bin"
	@echo "  make clean   - Remove build artifacts"
	@echo "  make test    - Run tests"
	@echo "  make tidy    - Tidy go.mod dependencies"
	@echo "  make help    - Show this help message"