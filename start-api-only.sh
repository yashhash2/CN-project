#!/bin/bash

# Simple launcher without Node.js requirement
# Uses a basic HTTP server to demonstrate API

set -e

echo "🚀 Starting Zero-Trust VPN (API Only Mode)..."
echo ""

# Build everything
echo "📦 Building binaries..."
cd controller && go build -o ../bin/controller-app && cd ..
cd api && go build -o ../bin/api-app && cd ..

echo "✅ Build complete!"
echo ""

# Create logs directory
mkdir -p logs

# Start controller
echo "🎮 Starting controller on port 9001..."
./bin/controller-app > logs/controller.log 2>&1 &
CONTROLLER_PID=$!

sleep 2

# Start API server
echo "🌐 Starting API server on port 8080..."
echo ""
echo "=========================================="
echo "  API Server: http://localhost:8080"
echo "=========================================="
echo ""
echo "📡 Available API Endpoints:"
echo "  GET  /api/services        - List all services"
echo "  POST /api/services/create - Create new service"
echo "  POST /api/services/delete - Delete service"
echo "  POST /api/messages/send   - Send message"
echo "  GET  /api/messages        - Get message history"
echo "  GET  /api/logs            - Get system logs"
echo "  WS   /api/ws              - WebSocket for live logs"
echo ""
echo "💡 To use the web UI, install Node.js and run: ./start-web-dev.sh"
echo "💡 Or use the command-line: ./demo.sh or ./quick-demo.sh"
echo ""
echo "Press Ctrl+C to stop all services"
echo ""

# Trap Ctrl+C
trap "echo ''; echo '🛑 Stopping services...'; kill $CONTROLLER_PID 2>/dev/null; exit 0" INT

# Run API server in foreground
./bin/api-app

# Cleanup
kill $CONTROLLER_PID 2>/dev/null
