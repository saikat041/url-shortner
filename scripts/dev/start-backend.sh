#!/bin/bash

# Start backend development environment only
set -e

echo "🚀 Starting URL Shortener Backend Development Environment"
echo "========================================================"

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
echo "🔍 Checking prerequisites..."

if ! command_exists docker; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

if ! command_exists docker-compose; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

echo "✅ All prerequisites met"

# Create .env file if it doesn't exist
if [ ! -f ".env" ]; then
    echo "📝 Creating .env file from template..."
    cp .env.example .env
    echo "✅ Created .env file"
else
    echo "✅ .env file already exists"
fi

# Start backend services (PostgreSQL, Redis, API)
echo "🐳 Starting backend services..."
docker-compose up -d postgres redis app

# Wait for services to be healthy
echo "⏳ Waiting for services to be healthy..."
sleep 10

# Check backend health
max_attempts=30
attempt=1
while [ $attempt -le $max_attempts ]; do
    if curl -s http://localhost:8080/health >/dev/null 2>&1; then
        echo "✅ Backend is healthy"
        break
    fi
    
    if [ $attempt -eq $max_attempts ]; then
        echo "❌ Backend failed to start after $max_attempts attempts"
        echo "   Check logs with: docker-compose logs app"
        exit 1
    fi
    
    echo "   Attempt $attempt/$max_attempts - waiting for backend..."
    sleep 2
    attempt=$((attempt + 1))
done

echo ""
echo "🎉 Backend development environment is ready!"
echo "==========================================="
echo ""
echo "🔧 Backend API:         http://localhost:8080"
echo "🗄️  PostgreSQL:         localhost:5432"
echo "🔴 Redis:               localhost:6379"
echo ""
echo "📊 Health Check:        http://localhost:8080/health"
echo "📈 API Documentation:   http://localhost:8080/api/..."
echo ""
echo "🛑 To stop services: docker-compose down"
echo "📝 View logs: docker-compose logs -f app"