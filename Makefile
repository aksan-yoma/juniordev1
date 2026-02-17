# Makefile for Junior Dev Challenge

.PHONY: help install run build test docker-up docker-down clean

# Variables
BINARY_NAME=juniordev
DOCKER_COMPOSE=docker-compose

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	go mod download
	go mod tidy

run: ## Run the application
	go run main.go serve

build: ## Build the application
	go build -o $(BINARY_NAME) main.go

test: ## Run tests (placeholder)
	go test ./... -v

docker-up: ## Start PostgreSQL with Docker Compose
	$(DOCKER_COMPOSE) up -d
	@echo "PostgreSQL started on port 5432"
	@echo "pgAdmin available at http://localhost:5050"

docker-down: ## Stop Docker containers
	$(DOCKER_COMPOSE) down

docker-logs: ## View Docker logs
	$(DOCKER_COMPOSE) logs -f

setup: docker-up ## Complete setup: start DB and copy env file
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo ".env file created from .env.example"; \
	else \
		echo ".env file already exists"; \
	fi
	@echo "Setup complete! Run 'make run' to start the server"

clean: ## Clean build artifacts and database
	rm -f $(BINARY_NAME)
	rm -f products.db
	go clean

lint: ## Run linter (requires golangci-lint)
	golangci-lint run

format: ## Format code
	go fmt ./...

serve: ## Alias for run
	make run

serve-port: ## Run on custom port (usage: make serve-port PORT=9090)
	go run main.go serve --port $(PORT)

db-create: ## Create database (requires local PostgreSQL)
	createdb juniordev

db-drop: ## Drop database (requires local PostgreSQL)
	dropdb juniordev

db-reset: db-drop db-create ## Reset database

version: ## Show version
	go run main.go version

all: install build ## Install deps and build
