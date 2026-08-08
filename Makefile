ifneq (,$(wildcard .env))
	include .env
	export
endif

.PHONY: run build dev deps env swagger tests

# Run the application
run:
	go run ./app

# Build the application
build:
	go build -o ./tmp/main ./app

# Run with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	air

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run all tests
tests:
	go test ./...

fmt:
	go fmt ./...
	
# Generate Swagger docs
swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g app/main.go -o docs

# Copy example.env. to .env if .env doesn't exist
env:
	@if [ ! -f .env ]; then cp example.env .env; echo ".env created from example.env"; else echo ".env already exists"; fi

# Docker
up: deps env build
	docker-compose -f docker-compose.yml up -d

down:
	docker-compose -f docker-compose.yml down

buildup: deps env build
	docker-compose -f docker-compose.yml up --build -d

migrate-up:
	docker exec -it $(shell docker-compose -f docker-compose.yml ps -q app) goose up

migrate-down:
	docker exec -it $(shell docker-compose -f docker-compose.yml ps -q app) goose down

# Optional seed data (3 example subscriptions), not applied by migrate-up
seed:
	docker exec -it $(shell docker-compose -f docker-compose.yml ps -q app) goose -dir ./internal/storage/seeds -no-versioning up

seed-down:
	docker exec -it $(shell docker-compose -f docker-compose.yml ps -q app) goose -dir ./internal/storage/seeds -no-versioning down