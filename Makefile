.PHONY: help up down build run test test-unit test-integration migrate-up migrate-down migrate-create lint fmt swagger logs cover

ifneq (,$(wildcard ./.env))
    include .env
    export
endif

APP_NAME=imperial-fleet-api
MIGRATIONS_PATH=./migrations

DB_USER ?= fleet_user
DB_PASSWORD ?= fleet_pass
DB_NAME ?= imperial_fleet
DB_HOST ?= localhost
DB_PORT ?= 3306
DB_DSN=mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

# Auto-detection: docker compose (plugin) or docker-compose (legacy)
DOCKER_COMPOSE := $(shell docker compose version >/dev/null 2>&1 && echo "docker compose" || echo "docker-compose")

.DEFAULT_GOAL := help
help: ## Show this help
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-tools: ## Install required CLI tools (migrate, golangci-lint, swag, goimports)
	@echo "Installing development tools..."
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.1
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.59.1
	go install github.com/swaggo/swag/cmd/swag@v1.16.3
	go install golang.org/x/tools/cmd/goimports@latest
	@echo "Tools successfully installed to $(shell go env GOPATH)/bin"

up: ## Start all services (app + mysql) via docker compose
	$(DOCKER_COMPOSE) up -d --build

down: ## Stop all services
	$(DOCKER_COMPOSE) down

logs: ## Tail app logs
	$(DOCKER_COMPOSE) logs -f app

build: ## Build the Go binary locally
	go build -o bin/$(APP_NAME) ./cmd/api

run: ## Run the app locally (requires local DB)
	go run ./cmd/api

test: test-unit test-integration ## Run all tests

test-unit: ## Run unit tests only
	go test -v -race ./internal/...

test-integration: ## Run integration tests (requires running DB)
	go test -v -tags=integration ./tests/integration/...

migrate-up: ## Apply all migrations
	@which migrate > /dev/null || (echo "migrate CLI not found — see README for install instructions" && exit 1)
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_DSN)" up

migrate-down: ## Rollback last migration
	@which migrate > /dev/null || (echo "migrate CLI not found — see README for install instructions" && exit 1)
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_DSN)" down 1

migrate-create: ## Create a new migration: make migrate-create name=add_something
	@which migrate > /dev/null || (echo "migrate CLI not found — see README for install instructions" && exit 1)
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)

lint: ## Run golangci-lint
	@which golangci-lint > /dev/null || (echo "golangci-lint not found — see README for install instructions" && exit 1)
	golangci-lint run ./...

fmt: ## Format code
	gofmt -w .
	goimports -w .

swagger: ## Generate OpenApi docs
	@which swag > /dev/null || (echo "swag CLI not found — see README for install instructions" && exit 1)
	swag init -g cmd/api/main.go --parseInternal --parseDependency

cover: ## Run unit tests and open coverage report in browser
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out