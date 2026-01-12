#!/bin/bash

# Build frontend for production
set -e

echo "🏗️  Building URL Shortener Frontend"
echo "=================================="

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

# Type check
echo "🔍 Running type check..."
npm run type-check

# Lint code
echo "🧹 Linting code..."
npm run lint

# Build for production
echo "🏗️  Building for production..."
npm run build

echo ""
echo "✅ Frontend build completed successfully!"
echo "📁 Build output: apps/frontend/dist/"
echo "🚀 Ready for deployment"