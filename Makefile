# Define the Go executable.
# Keep this configurable so the executable can be changed if necessary.
GO := go

# Define the directory and output binary for the primary application.
MAIN_DIR := modules/module_3/main
BIN_PATH := $(MAIN_DIR)/main

# Locate every go.mod file in the repository, excluding .git.
# Each directory represents an independent Go module.
GO_MODULES := $(shell find . -type f -name go.mod -not -path './.git/*' -exec dirname {} \; | sort)

.PHONY: all build run fmt vet test clean

# Default target: format, vet, test, and build all modules.
all: fmt vet test build

# Build every Go module and produce the primary application binary.
build:
	@set -e; \
	for dir in $(GO_MODULES); do \
		echo "Building: $$dir"; \
		(cd "$$dir" && $(GO) build ./...); \
	done
	@echo "Building binary: $(BIN_PATH)"
	@(cd "$(MAIN_DIR)" && $(GO) build -o main .)

# Run the primary application.
run:
	@(cd "$(MAIN_DIR)" && $(GO) run .)

# Format all Go files in every module.
fmt:
	@set -e; \
	for dir in $(GO_MODULES); do \
		echo "Formatting: $$dir"; \
		(cd "$$dir" && $(GO) fmt ./...); \
	done

# Run static analysis (go vet) on every module.
vet:
	@set -e; \
	for dir in $(GO_MODULES); do \
		echo "Vetting: $$dir"; \
		(cd "$$dir" && $(GO) vet ./...); \
	done

# Run tests across every module.
test:
	@set -e; \
	for dir in $(GO_MODULES); do \
		echo "Testing: $$dir"; \
		(cd "$$dir" && $(GO) test ./...); \
	done

# Remove the compiled application binary and clean module build artifacts.
clean:
	@echo "Cleaning build artifacts..."
	@rm -f "$(BIN_PATH)"
	@set -e; \
	for dir in $(GO_MODULES); do \
		echo "Cleaning: $$dir"; \
		(cd "$$dir" && $(GO) clean ./...); \
	done
