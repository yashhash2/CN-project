#!/bin/bash

# Zero-Trust VPN Web Interface Launcher (No React Build Required)

set -e

echo "🚀 Starting Zero-Trust VPN with Web Interface..."
echo ""
echo "⚠️  Note: This requires Node.js and npm to be installed."
echo "   If you don't have Node.js, install it from: https://nodejs.org/"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Build the controller
echo "📦 Building controller..."
cd controller
go build -o ../bin/controller-app
cd ..

# Build the API server (modified to serve directly)
echo "📦 Building API server..."
cd api
go build -o ../bin/api-app
cd ..

echo ""
echo "✅ Build complete!"
echo ""

# Create logs directory
mkdir -p logs

# Start controller in background
echo "🎮 Starting controller..."
./bin/controller-app > logs/controller.log 2>&1 &
CONTROLLER_PID=$!
echo "Controller PID: $CONTROLLER_PID"

# Wait for controller to start
sleep 2

# Check if Node.js is available for React dev server
if command -v npm &> /dev/null; then
    echo "🌐 Starting React development server..."
    echo ""
    
    # Install dependencies if needed
    if [ ! -d "frontend/node_modules" ]; then
        echo "📦 Installing frontend dependencies (this may take a minute)..."
        cd frontend
        npm install
        cd ..
    fi
    
    # Start React dev server in background
    cd frontend
    npm start > ../logs/frontend.log 2>&1 &
    FRONTEND_PID=$!
    cd ..
    
    echo ""
    echo "=========================================="
    echo "  React Dev Server: http://localhost:3000"
    echo "  API Server: http://localhost:8080"
    echo "=========================================="
    echo ""
    echo "⏳ Waiting for React dev server to start..."
    sleep 5
    
    # Start API server in background  
    ./bin/api-app > logs/api.log 2>&1 &
    API_PID=$!
    
    echo ""
    echo "✅ All services started!"
    echo ""
    echo "📝 Open http://localhost:3000 in your browser"
    echo ""
    echo "Press Ctrl+C to stop all services"
    echo ""
    
    # Trap Ctrl+C to clean up
    trap "echo ''; echo '🛑 Stopping services...'; kill $CONTROLLER_PID $API_PID $FRONTEND_PID 2>/dev/null; exit 0" INT
    
    # Wait
    wait
else
    echo ""
    echo "⚠️  Node.js not found!"
    echo ""
    echo "To use the web interface, please install Node.js from:"
    echo "  https://nodejs.org/"
    echo ""
    echo "Alternatively, you can:"
    echo "  1. Use the command-line demos (./demo.sh or ./quick-demo.sh)"
    echo "  2. Use the API directly at http://localhost:8080/api/*"
    echo ""
    
    # Start API server in foreground
    echo "🌐 Starting API server only..."
    ./bin/api-app
fi

# Cleanup on exit
kill $CONTROLLER_PID 2>/dev/null
