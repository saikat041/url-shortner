#!/bin/bash

# Build script for URL Shortener Backend
set -e

echo "🏗️  Building URL Shortener Backend..."

# Default values
BUILD_TYPE="local"
OUTPUT_DIR="apps/backend/bin"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -t|--type)
            BUILD_TYPE="$2"
            shift 2
            ;;
        -o|--output)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        -v|--version)
            VERSION="$2"
            shift 2
            ;;
        -h|--help)
            echo "Usage: $0 [options]"
            echo ""
            echo "Options:"
            echo "  -t, --type TYPE      Build type: local, docker, production (default: local)"
            echo "  -o, --output DIR     Output directory (default: apps/backend/bin)"
            echo "  -v, --version VER    Version string (default: git describe)"
            echo "  -h, --help           Show this help message"
            echo ""
            echo "Build Types:"
            echo "  local       - Build for local development"
            echo "  docker      - Build Docker images"
            echo "  production  - Build optimized production binaries"
            echo ""
            exit 0
            ;;
        *)
            echo "❌ Unknown option: $1"
            echo "Run '$0 --help' for usage information"
            exit 1
            ;;
    esac
done

# Build flags for Go
LDFLAGS="-X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildTime=${BUILD_TIME}"

# Function to build Go binaries
build_go_binaries() {
    local build_flags=$1
    
    echo "📦 Building Go binaries..."
    echo "   Version: $VERSION"
    echo "   Commit: $COMMIT"
    echo "   Build Time: $BUILD_TIME"
    echo "   Output: $OUTPUT_DIR"
    
    # Navigate to backend directory
    cd apps/backend
    
    # Create output directory
    mkdir -p "bin"
    
    # Build server
    echo "🖥️  Building server..."
    go build $build_flags -ldflags "$LDFLAGS" -o "bin/server" ./cmd/server
    
    # Build migrate
    echo "🗄️  Building migrate..."
    go build $build_flags -ldflags "$LDFLAGS" -o "bin/migrate" ./cmd/migrate
    
    # Return to root
    cd ../..
    
    echo "✅ Go binaries built successfully"
}

# Function to build Docker images
build_docker_images() {
    echo "🐳 Building Docker images..."
    
    # Build development image
    echo "🔧 Building development image..."
    docker build -f apps/backend/Dockerfile.dev --target development -t url-shortener-backend:dev apps/backend/
    
    # Build production image
    echo "🚀 Building production image..."
    docker build -f apps/backend/Dockerfile -t url-shortener-backend:latest apps/backend/
    docker tag url-shortener-backend:latest url-shortener-backend:$VERSION
    
    echo "✅ Docker images built successfully"
    echo "   Development: url-shortener-backend:dev"
    echo "   Production: url-shortener-backend:latest, url-shortener-backend:$VERSION"
}

# Execute build based on type
case $BUILD_TYPE in
    "local")
        echo "🏠 Building for local development..."
        build_go_binaries ""
        ;;
    "production")
        echo "🚀 Building for production..."
        build_go_binaries "-a -installsuffix cgo"
        ;;
    "docker")
        build_docker_images
        ;;
    *)
        echo "❌ Unknown build type: $BUILD_TYPE"
        echo "Available types: local, docker, production"
        exit 1
        ;;
esac

# Show build results
if [[ $BUILD_TYPE != "docker" ]]; then
    echo ""
    echo "📋 Build Results:"
    ls -la "$OUTPUT_DIR/"
    
    # Show binary info
    if command -v file &> /dev/null; then
        echo ""
        echo "🔍 Binary Information:"
        file "$OUTPUT_DIR"/*
    fi
fi

echo ""
echo "🎉 Backend build completed successfully!"