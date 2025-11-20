.PHONY: help build run test clean fmt lint

help:
	@echo "Available commands:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make fmt         - Format code"
	@echo "  make lint        - Run linter"
	@echo "  make mod-tidy    - Tidy go.mod"

build:
	@echo "Building application..."
	@mkdir -p bin
	@go build -o bin/api ./cmd/api

run: build
	@echo "Running application..."
	@./bin/api

test:
	@echo "Running tests..."
	@go test -v ./...

clean:
	@echo "Cleaning up..."
	@rm -rf bin/
	@go clean

fmt:
	@echo "Formatting code..."
	@go fmt ./...

lint:
	@echo "Running linter..."
	@golangci-lint run ./...

mod-tidy:
	@echo "Tidying go.mod..."
	@go mod tidy
