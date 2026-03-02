.PHONY: help build run test clean fmt vet lint tidy

# Default target
help:
	@echo "VM Node Agent - Available Make Commands:"
	@echo "  make build      - Build the application binary"
	@echo "  make run        - Run the application"
	@echo "  make test       - Run tests"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make fmt        - Format code"
	@echo "  make vet        - Run go vet"
	@echo "  make lint       - Run golangci-lint (requires installation)"
	@echo "  make tidy       - Tidy and verify dependencies"

# Build the application
build:
	@echo "Building vm-node-agent..."
	go build -o bin/vm-node-agent ./cmd/api

# Run the application
run:
	@echo "Running vm-node-agent..."
	go run ./cmd/api/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running golangci-lint..."
	golangci-lint run

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	go mod verify
