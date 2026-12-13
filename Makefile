# clean-mails – common tasks. Run `make help` for the list.

GO_TOOL  := go tool -modfile=tools/go.mod
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
COMPOSE  ?= docker compose

# Load .env for local (non-Docker) runs.
-include .env
export

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: env
env: ## Create .env from .env.example with a fresh encryption key
	@if [ -f .env ]; then echo ".env already exists, not touching it"; exit 0; fi; \
	  key=$$(openssl rand -base64 32); \
	  sed "s|^TOKEN_ENCRYPTION_KEY=.*|TOKEN_ENCRYPTION_KEY=$$key|" .env.example > .env; \
	  chmod 600 .env; \
	  echo ".env created: now fill GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET (docs/setup-google.md)"

.PHONY: deps
deps: ## Install front dependencies
	cd web && pnpm install

.PHONY: dev
dev: ## Run the Go server (hot reload, :3000) and Vite (:5173) together
	@$(MAKE) -j2 --no-print-directory dev-api dev-web

.PHONY: dev-api
dev-api:
	$(GO_TOOL) air

.PHONY: dev-web
dev-web:
	cd web && pnpm dev

.PHONY: gen
gen: ## Regenerate sqlc queries and TypeScript API types
	CGO_ENABLED=0 $(GO_TOOL) sqlc generate
	$(GO_TOOL) tygo generate

.PHONY: web
web: ## Build the front into web/dist
	cd web && pnpm build

.PHONY: build
build: web ## Build the single binary (front embedded) into bin/
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/clean-mails ./cmd/clean-mails

.PHONY: run
run: build ## Build and run the binary locally
	./bin/clean-mails

.PHONY: test
test: ## Run Go and front tests
	go test ./...
	cd web && pnpm test

.PHONY: lint
lint: ## Run golangci-lint and ESLint
	golangci-lint run
	cd web && pnpm lint && pnpm typecheck

.PHONY: docker-build
docker-build: ## Build the Docker image
	$(COMPOSE) build --build-arg VERSION=$(VERSION)

.PHONY: up
up: ## Start the app with Docker on http://localhost:3000
	$(COMPOSE) up -d --build
	@echo "→ http://localhost:3000"

.PHONY: down
down: ## Stop the Docker app (data is kept in the volume)
	$(COMPOSE) down

.PHONY: logs
logs: ## Follow the Docker app logs
	$(COMPOSE) logs -f

.PHONY: clean
clean: ## Remove build outputs
	rm -rf bin tmp
	find web/dist -mindepth 1 ! -name .gitkeep -delete
