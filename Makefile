MODULES := common

.PHONY: help fmt vet test build check install
install:
	@echo "Installing dependencies for all modules"
	@for module in $(MODULES); do \
		echo "Installing dependencies for $$module"; \
		cd $$module && go mod tidy && cd .. || exit 1; \
	done
help:
	@echo "Available targets:"
	@echo "  make fmt    - Format Go source files"
	@echo "  make vet    - Run go vet on all modules"
	@echo "  make test   - Run tests in all modules"
	@echo "  make build  - Build all modules"
	@echo "  make check  - Run formatting, vetting, tests, and builds"

fmt:
	@for module in $(MODULES); do \
		echo "Formatting $$module"; \
		cd $$module && go fmt ./... && cd .. || exit 1; \
	done

vet:
	@for module in $(MODULES); do \
		echo "Vetting $$module"; \
		cd $$module && go vet ./... && cd .. || exit 1; \
	done

test:
	@for module in $(MODULES); do \
		echo "Testing $$module"; \
		cd $$module && go test ./... && cd .. || exit 1; \
	done

build:
	@for module in $(MODULES); do \
		echo "Building $$module"; \
		cd $$module && go build ./... && cd .. || exit 1; \
	done

check: fmt vet test build