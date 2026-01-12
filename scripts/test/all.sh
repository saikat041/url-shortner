#!/bin/bash

# Test all applications
set -e

echo "🧪 Running All Application Tests"
echo "==============================="

# Test backend
echo "🔧 Testing backend..."
./scripts/test/backend.sh local

echo ""

# Test frontend
echo "🎨 Testing frontend..."
./scripts/test/frontend.sh local

echo ""
echo "✅ All tests completed successfully!"