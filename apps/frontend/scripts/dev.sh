#!/bin/bash

# Development script for URL Shortener Frontend
set -e

echo "🚀 Starting URL Shortener Frontend development..."

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check if Node.js is installed
if ! command_exists node; then
    echo "❌ Node.js is not installed. Please install Node.js 18 or higher."
    exit 1
fi

# Check Node.js version
NODE_VERSION=$(node --version | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_VERSION" -lt 18 ]; then
    echo "❌ Node.js version 18 or higher is required. Current version: $(node --version)"
    exit 1
fi

# Check if npm is installed
if ! command_exists npm; then
    echo "❌ npm is not installed. Please install npm."
    exit 1
fi

# Install dependencies if node_modules doesn't exist
if [ ! -d "node_modules" ]; then
    echo "📦 Installing dependencies..."
    npm install
fi

# Check if backend is running
echo "🔍 Checking if backend is running..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Backend is running at http://localhost:8080"
else
    echo "⚠️  Backend is not running. Please start the backend first:"
    echo "   cd .. && docker-compose up -d"
fi

# Start development server
echo "🎯 Starting development server..."
npm run dev