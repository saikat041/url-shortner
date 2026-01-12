#!/bin/bash

# Development setup script for URL Shortener
set -e

echo "🚀 Setting up URL Shortener development environment..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from .env.example..."
    cp .env.example .env
    echo "✅ .env file created. You can modify it as needed."
else
    echo "✅ .env file already exists."
fi

# Build and start services
echo "🏗️  Building and starting services..."
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up --build -d

# Wait for services to be healthy
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check service health
echo "🔍 Checking service health..."

# Check PostgreSQL
if docker-compose exec postgres pg_isready -U postgres -d url_shortener > /dev/null 2>&1; then
    echo "✅ PostgreSQL is ready"
else
    echo "❌ PostgreSQL is not ready"
fi

# Check Redis
if docker-compose exec redis redis-cli ping > /dev/null 2>&1; then
    echo "✅ Redis is ready"
else
    echo "❌ Redis is not ready"
fi

# Run migrations
echo "🗄️  Running database migrations..."
docker-compose run --rm migrate

# Check if application is responding
echo "🌐 Checking application health..."
sleep 5
if curl -f http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ Application is ready"
else
    echo "⚠️  Application might still be starting up. Check logs with: docker-compose logs app"
fi

echo ""
echo "🎉 Development environment setup complete!"
echo ""
echo "📋 Available services:"
echo "   • Application: http://localhost:8080"
echo "   • PostgreSQL: localhost:5432 (user: postgres, password: postgres, db: url_shortener)"
echo "   • Redis: localhost:6379"
echo ""
echo "🛠️  Useful commands:"
echo "   • View logs: docker-compose logs -f app"
echo "   • Stop services: docker-compose down"
echo "   • Restart app: docker-compose restart app"
echo "   • Run tests: docker-compose exec app go test ./..."
echo "   • Access database: docker-compose exec postgres psql -U postgres -d url_shortener"
echo "   • Access Redis: docker-compose exec redis redis-cli"
echo ""