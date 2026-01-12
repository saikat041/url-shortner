# URL Shortener Makefile
.PHONY: help dev-setup dev-teardown build test clean docker-up docker-down

# Default target
help:
	@echo "URL Shortener - Available Commands"
	@echo "================================="
	@echo ""
	@echo "Development:"
	@echo "  dev-setup          Setup complete development environment"
	@echo "  dev-backend        Start backend development environment"
	@echo "  dev-frontend       Start frontend development environment"
	@echo "  dev-fullstack      Start complete full-stack environment"
	@echo "  dev-teardown       Tear down development environment"
	@echo ""
	@echo "Building:"
	@echo "  build-backend      Build backend application"
	@echo "  build-frontend     Build frontend application"
	@echo "  build-all          Build all applications"
	@echo ""
	@echo "Testing:"
	@echo "  test-backend       Run backend tests"
	@echo "  test-frontend      Run frontend tests"
	@echo "  test-all           Run all tests"
	@echo ""
	@echo "Docker:"
	@echo "  docker-up          Start Docker services"
	@echo "  docker-down        Stop Docker services"
	@echo "  docker-logs        View Docker logs"
	@echo ""
	@echo "Utilities:"
	@echo "  clean              Clean build artifacts"
	@echo "  fmt                Format code"

# Development
dev-setup:
	@./scripts/dev/setup.sh

dev-backend:
	@./scripts/dev/start-backend.sh

dev-frontend:
	@./scripts/dev/start-frontend.sh

dev-fullstack:
	@./scripts/dev/start-fullstack.sh

dev-teardown:
	@./scripts/dev/teardown.sh

# Building
build-backend:
	@./scripts/build/backend.sh

build-frontend:
	@./scripts/build/frontend.sh

build-all:
	@./scripts/build/all.sh

# Testing
test-backend:
	@./scripts/test/backend.sh

test-frontend:
	@./scripts/test/frontend.sh

test-all:
	@./scripts/test/all.sh

# Docker
docker-up:
	@docker-compose up -d

docker-down:
	@docker-compose down

docker-logs:
	@docker-compose logs -f

# Utilities
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf apps/backend/bin/
	@rm -rf apps/frontend/dist/
	@rm -rf apps/frontend/node_modules/.cache/
	@rm -f apps/backend/coverage.out apps/backend/coverage.html
	@echo "✅ Clean completed"

fmt:
	@echo "🎨 Formatting code..."
	@cd apps/backend && go fmt ./...
	@cd apps/frontend && npm run lint --fix 2>/dev/null || true
	@echo "✅ Formatting completed"