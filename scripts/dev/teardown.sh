#!/bin/bash

# Development teardown script for URL Shortener
set -e

echo "🧹 Tearing down URL Shortener development environment..."

# Stop and remove containers
echo "🛑 Stopping and removing containers..."
docker-compose -f docker-compose.yml -f docker-compose.dev.yml down

# Ask if user wants to remove volumes (data)
read -p "🗑️  Do you want to remove all data (volumes)? This will delete the database and Redis data. (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🗄️  Removing volumes..."
    docker-compose -f docker-compose.yml -f docker-compose.dev.yml down -v
    echo "✅ Volumes removed"
else
    echo "✅ Volumes preserved"
fi

# Ask if user wants to remove images
read -p "🖼️  Do you want to remove built images? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🖼️  Removing images..."
    docker-compose -f docker-compose.yml -f docker-compose.dev.yml down --rmi all
    echo "✅ Images removed"
else
    echo "✅ Images preserved"
fi

# Clean up any dangling images and containers
echo "🧽 Cleaning up dangling resources..."
docker system prune -f

echo ""
echo "✅ Development environment teardown complete!"
echo ""