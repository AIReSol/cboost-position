# Makefile for Job Application Management API

.PHONY: help build run test clean install-deps

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker"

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

# Development mode with hot reload (requires air)
dev: docs
	air

db-up:
	docker compose up position-db

db-down:
	docker compose down position-db
