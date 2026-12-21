VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS := -s -w -X 'main.version=$(VERSION)' -X 'main.commit=$(COMMIT)'
BUILDFLAGS := -ldflags="$(LDFLAGS)" -trimpath

.DEFAULT_GOAL := all

.PHONY: all
all: build ## Run all checks and build

.PHONY: build
build: ## Build the application binary
	@go build $(BUILDFLAGS) -o bin/system ./cmd/system

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: clean
clean: ## Remove build artifacts
	@rm -rf bin/