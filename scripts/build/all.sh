#!/bin/bash

# Build all applications
set -e

echo "🏗️  Building All Applications"
echo "============================"

# Build backend
echo "🔧 Building backend..."
./scripts/build/backend.sh

echo ""

# Build frontend
echo "🎨 Building frontend..."
./scripts/build/frontend.sh

echo ""
echo "✅ All applications built successfully!"
echo "📁 Backend binaries: apps/backend/bin/"
echo "📁 Frontend build: apps/frontend/dist/"
echo "🚀 Ready for deployment"