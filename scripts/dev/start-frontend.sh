#!/bin/bash

# Start frontend development environment only
set -e

echo "🎨 Starting URL Shortener Frontend Development Environment"
echo "========================================================="

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
echo "🔍 Checking prerequisites..."

if ! command_exists node; then
    echo "❌ Node.js is not installed. Please install Node.js 18 or higher."
    exit 1
fi

if ! command_exists npm; then
    echo "❌ npm is not installed. Please install npm."
    exit 1
fi

# Check Node.js version
NODE_VERSION=$(node --version | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_VERSION" -lt 18 ]; then
    echo "❌ Node.js version 18 or higher is required. Current version: $(node --version)"
    exit 1
fi

echo "✅ All prerequisites met"

# Check if backend is running
echo "🔍 Checking if backend is running..."
if curl -s http://localhost:8080/health >/dev/null 2>&1; then
    echo "✅ Backend is running at http://localhost:8080"
else
    echo "⚠️  Backend is not running. Please start the backend first:"
    echo "   ./scripts/dev/start-backend.sh"
    echo ""
    echo "Or start the full stack:"
    echo "   ./scripts/dev/start-fullstack.sh"
    exit 1
fi

# Install frontend dependencies if needed
if [ ! -d "apps/frontend/node_modules" ]; then
    echo "📦 Installing frontend dependencies..."
    cd apps/frontend
    npm install
    cd ../..
    echo "✅ Frontend dependencies installed"
else
    echo "✅ Frontend dependencies already installed"
fi

# Start frontend development server
echo "🎨 Starting frontend development server..."
cd apps/frontend
npm run dev