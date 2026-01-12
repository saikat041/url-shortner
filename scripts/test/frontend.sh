#!/bin/bash

# Test script for URL Shortener Frontend
set -e

echo "🧪 Running URL Shortener Frontend tests..."

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
if ! command_exists node; then
    echo "❌ Node.js is not installed. Please install Node.js 18 or higher."
    exit 1
fi

if ! command_exists npm; then
    echo "❌ npm is not installed. Please install npm."
    exit 1
fi

# Navigate to frontend directory
cd apps/frontend

# Install dependencies if needed
if [ ! -d "node_modules" ]; then
    echo "📦 Installing dependencies..."
    npm install
fi

# Function to run tests in different environments
run_tests() {
    local environment=$1
    echo "🔍 Running tests in $environment environment..."
    
    case $environment in
        "local")
            echo "📦 Running tests locally..."
            npm run type-check
            npm run lint
            echo "✅ Local tests completed"
            ;;
        "ci")
            echo "🤖 Running tests for CI..."
            npm run type-check
            npm run lint
            echo "✅ CI tests completed"
            ;;
        *)
            echo "❌ Unknown environment: $environment"
            echo "Available environments: local, ci"
            exit 1
            ;;
    esac
}

# Function to run specific test types
run_specific_tests() {
    local test_type=$1
    echo "🎯 Running $test_type tests..."
    
    case $test_type in
        "type-check")
            npm run type-check
            ;;
        "lint")
            npm run lint
            ;;
        "build")
            npm run build
            ;;
        *)
            echo "❌ Unknown test type: $test_type"
            echo "Available types: type-check, lint, build"
            exit 1
            ;;
    esac
}

# Parse command line arguments
case ${1:-"local"} in
    "local"|"ci")
        run_tests $1
        ;;
    "type-check"|"lint"|"build")
        run_specific_tests $1
        ;;
    "help"|"-h"|"--help")
        echo "Usage: $0 [environment|test_type]"
        echo ""
        echo "Environments:"
        echo "  local     - Run tests locally (default)"
        echo "  ci        - Run tests for CI"
        echo ""
        echo "Test Types:"
        echo "  type-check   - Run TypeScript type checking"
        echo "  lint         - Run ESLint"
        echo "  build        - Test build process"
        echo ""
        echo "Examples:"
        echo "  $0 local      # Run all tests locally"
        echo "  $0 ci         # Run all tests for CI"
        echo "  $0 type-check # Run only type checking"
        echo "  $0 lint       # Run only linting"
        ;;
    *)
        echo "❌ Unknown option: $1"
        echo "Run '$0 help' for usage information"
        exit 1
        ;;
esac

# Return to root directory
cd ../..