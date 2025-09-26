# Makefile for Job Application Management API

.PHONY: help build run test clean install-deps migrate-up migrate-down migrate-create docs

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker"
	@echo "  migrate-up   - Run database migrations up"
	@echo "  migrate-down - Run database migrations down"
	@echo "  migrate-create - Create new migration file"

rebuild:
	docker build --no-cache -t position-api .

build:
	docker build -t position-api .

sh:
	docker run -it positions-api /bin/sh 

run:
	docker run -p 8080:8080 position-api

# Generate Swagger documentation
docs:
	swag init -g cmd/server/main.go -o ./docs

# database
db-up:
	docker compose up position-db -d

db-down:
	docker compose down position-db

db-shell:
	docker compose exec position-db psql -U cboost -d position_db

db-seed:
	go run cmd/seeddb/main.go

# Development mode with hot reload (requires air)
up: db-up docs
	air

down:
	docker compose down position-db

# Database migration commands
migrate-up:
	go run cmd/migrate/main.go -direction=up

migrate-down:
	go run cmd/migrate/main.go -direction=down

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name
