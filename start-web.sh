#!/bin/bash

# Zero-Trust VPN Web Interface Launcher

set -e

echo "🚀 Starting Zero-Trust VPN with Web Interface..."
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js 18 or later."
    exit 1
fi

# Build the controller
echo "📦 Building controller..."
cd controller
go build -o ../bin/controller-app
cd ..

# Build the API server
echo "📦 Building API server..."
go get github.com/gorilla/websocket
cd api
go build -o ../bin/api-app
cd ..

# Build the node binary
echo "📦 Building node..."
cd node
go build -o ../bin/node-app
cd ..

# Install frontend dependencies if needed
if [ ! -d "frontend/node_modules" ]; then
    echo "📦 Installing frontend dependencies..."
    cd frontend
    npm install
    cd ..
fi

# Build frontend
echo "📦 Building frontend..."
cd frontend
npm run build
cd ..

echo ""
echo "✅ Build complete!"
echo ""

# Start controller in background
echo "🎮 Starting controller..."
./bin/controller-app > logs/controller.log 2>&1 &
CONTROLLER_PID=$!
echo "Controller PID: $CONTROLLER_PID"

# Wait for controller to start
sleep 2

# Start API server
echo "🌐 Starting API server with web interface..."
echo ""
echo "=========================================="
echo "  Web Interface: http://localhost:8080"
echo "=========================================="
echo ""
echo "Press Ctrl+C to stop all services"
echo ""

# Trap Ctrl+C to clean up
trap "echo ''; echo '🛑 Stopping services...'; kill $CONTROLLER_PID 2>/dev/null; exit 0" INT

# Create logs directory
mkdir -p logs

# Start API server (foreground)
./bin/api-app

# Cleanup on exit
kill $CONTROLLER_PID 2>/dev/null
