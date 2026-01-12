#!/bin/bash

# Full-stack development startup script
set -e

echo "🚀 Starting URL Shortener Full-Stack Development Environment"
echo "============================================================"

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to check if port is in use
port_in_use() {
    lsof -i :$1 >/dev/null 2>&1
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

# Check if ports are available
echo "🔍 Checking port availability..."

if port_in_use 8080; then
    echo "⚠️  Port 8080 is already in use. Please stop the service using this port."
    echo "   You can find what's using it with: lsof -i :8080"
    exit 1
fi

if port_in_use 3000; then
    echo "⚠️  Port 3000 is already in use. Please stop the service using this port."
    echo "   You can find what's using it with: lsof -i :3000"
    exit 1
fi

echo "✅ Ports 3000 and 8080 are available"

# Create .env file if it doesn't exist
if [ ! -f ".env" ]; then
    echo "📝 Creating .env file from template..."
    cp .env.example .env
    echo "✅ Created .env file"
else
    echo "✅ .env file already exists"
fi

# Start backend services
echo "🐳 Starting backend services (PostgreSQL, Redis, API)..."
docker-compose up -d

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

# Install frontend dependencies if needed
if [ ! -d "frontend/node_modules" ]; then
    echo "📦 Installing frontend dependencies..."
    cd frontend
    npm install
    cd ..
    echo "✅ Frontend dependencies installed"
else
    echo "✅ Frontend dependencies already installed"
fi

# Start frontend in background
echo "🎨 Starting frontend development server..."
cd frontend
npm run dev &
FRONTEND_PID=$!
cd ..

# Wait for frontend to start
echo "⏳ Waiting for frontend to start..."
sleep 5

max_attempts=15
attempt=1
while [ $attempt -le $max_attempts ]; do
    if curl -s http://localhost:3000 >/dev/null 2>&1; then
        echo "✅ Frontend is running"
        break
    fi
    
    if [ $attempt -eq $max_attempts ]; then
        echo "❌ Frontend failed to start after $max_attempts attempts"
        kill $FRONTEND_PID 2>/dev/null || true
        exit 1
    fi
    
    echo "   Attempt $attempt/$max_attempts - waiting for frontend..."
    sleep 2
    attempt=$((attempt + 1))
done

echo ""
echo "🎉 Full-stack development environment is ready!"
echo "=============================================="
echo ""
echo "📱 Frontend (Web App):  http://localhost:3000"
echo "🔧 Backend API:         http://localhost:8080"
echo "🗄️  PostgreSQL:         localhost:5432"
echo "🔴 Redis:               localhost:6379"
echo ""
echo "📊 Health Check:        http://localhost:8080/health"
echo "📈 API Documentation:   http://localhost:8080/api/..."
echo ""
echo "🛑 To stop all services:"
echo "   - Press Ctrl+C to stop frontend"
echo "   - Run: docker-compose down"
echo ""
echo "📝 Logs:"
echo "   - Backend: docker-compose logs -f app"
echo "   - Frontend: Check the terminal where this script is running"
echo ""

# Keep script running and show frontend logs
echo "📋 Frontend development server output:"
echo "======================================"
wait $FRONTEND_PID