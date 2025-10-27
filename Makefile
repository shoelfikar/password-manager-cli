# Makefile for Password Manager

BINARY_NAME=passmanager
MAIN_PATH=cmd/passmanager/main.go
BUILD_DIR=build

.PHONY: all build run clean install test help

all: build

## build: Build the application
build:
	@echo "Building..."
	@go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_NAME)"

## run: Run the application
run:
	@go run $(MAIN_PATH)

## clean: Clean build files
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -rf $(BUILD_DIR)
	@echo "Clean complete"

## install: Install the application globally
install:
	@echo "Installing..."
	@go install $(MAIN_PATH)
	@echo "Install complete"

## test: Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded"

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
