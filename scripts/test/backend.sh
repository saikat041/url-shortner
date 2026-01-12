#!/bin/bash

# Test script for URL Shortener Backend
set -e

echo "🧪 Running URL Shortener Backend tests..."

# Function to run tests in different environments
run_tests() {
    local environment=$1
    echo "🔍 Running tests in $environment environment..."
    
    # Navigate to backend directory
    cd apps/backend
    
    case $environment in
        "local")
            echo "📦 Running tests locally..."
            go test ./... -v -race -coverprofile=coverage.out
            go tool cover -html=coverage.out -o coverage.html
            echo "✅ Local tests completed. Coverage report: coverage.html"
            ;;
        "docker")
            echo "🐳 Running tests in Docker..."
            cd ../..
            docker-compose exec app go test ./... -v -race
            echo "✅ Docker tests completed"
            ;;
        "ci")
            echo "🤖 Running tests for CI..."
            go test ./... -v -race -coverprofile=coverage.out -covermode=atomic
            echo "✅ CI tests completed"
            ;;
        *)
            echo "❌ Unknown environment: $environment"
            echo "Available environments: local, docker, ci"
            exit 1
            ;;
    esac
    
    # Return to root if we're in backend directory
    if [[ $(pwd) == */apps/backend ]]; then
        cd ../..
    fi
}

# Function to run specific test types
run_specific_tests() {
    local test_type=$1
    echo "🎯 Running $test_type tests..."
    
    # Navigate to backend directory
    cd apps/backend
    
    case $test_type in
        "unit")
            go test ./internal/... ./pkg/... -v -short
            ;;
        "integration")
            go test ./... -v -run Integration
            ;;
        "config")
            go test ./internal/config -v
            ;;
        "repository")
            go test ./internal/repository -v
            ;;
        "service")
            go test ./internal/service -v
            ;;
        "handler")
            go test ./internal/handler -v
            ;;
        *)
            echo "❌ Unknown test type: $test_type"
            echo "Available types: unit, integration, config, repository, service, handler"
            exit 1
            ;;
    esac
    
    # Return to root
    cd ../..
}

# Parse command line arguments
case ${1:-"local"} in
    "local"|"docker"|"ci")
        run_tests $1
        ;;
    "unit"|"integration"|"config"|"repository"|"service"|"handler")
        run_specific_tests $1
        ;;
    "help"|"-h"|"--help")
        echo "Usage: $0 [environment|test_type]"
        echo ""
        echo "Environments:"
        echo "  local     - Run tests locally (default)"
        echo "  docker    - Run tests in Docker container"
        echo "  ci        - Run tests for CI with coverage"
        echo ""
        echo "Test Types:"
        echo "  unit         - Run unit tests only"
        echo "  integration  - Run integration tests only"
        echo "  config       - Run config package tests"
        echo "  repository   - Run repository package tests"
        echo "  service      - Run service package tests"
        echo "  handler      - Run handler package tests"
        echo ""
        echo "Examples:"
        echo "  $0 local      # Run all tests locally"
        echo "  $0 docker     # Run all tests in Docker"
        echo "  $0 unit       # Run only unit tests"
        echo "  $0 config     # Run only config tests"
        ;;
    *)
        echo "❌ Unknown option: $1"
        echo "Run '$0 help' for usage information"
        exit 1
        ;;
esac