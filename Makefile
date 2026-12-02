# CloudFS development tasks. Run `make help` for the list.

# Version stamped into both binaries: the nearest git tag, or the commit hash
# when there are no tags yet. "-dirty" means uncommitted changes.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/bennettkevin/cloudfs/internal/version.Version=$(VERSION)

COMPOSE := docker compose -f deploy/compose/compose.yaml

.PHONY: help build test test-integration lint up down clean

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

build: ## Build both binaries into bin/
	go build -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

test: ## Run unit tests
	go test ./...

test-integration: ## Run integration tests (needs Docker)
	go test -tags integration ./...

lint: ## Run golangci-lint (install: https://golangci-lint.run)
	golangci-lint run

up: ## Start the local Compose stack (#32)
	$(COMPOSE) up -d

down: ## Stop the local Compose stack (data volumes are kept)
	$(COMPOSE) down

clean: ## Remove build output
	rm -rf bin/
