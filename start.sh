#!/bin/bash

# Zero-Trust VPN Web Interface - Complete Launcher
# This script starts everything with policy management support

set -e

echo "╔════════════════════════════════════════════════════════════════╗"
echo "║   🔒 ZERO-TRUST VPN - WEB INTERFACE WITH POLICY MANAGEMENT   ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""

# Create necessary directories
mkdir -p bin logs

# Build binaries
echo "📦 Building binaries..."
cd controller && go build -o ../bin/controller-app && cd ..
cd api && go build -o ../bin/api-app && cd ..
echo "✅ Binaries ready"
echo ""

# Start services
echo "🚀 Starting services..."
echo ""

# Start controller on port 9001
echo "  • Controller (port 9001, HTTP API on 9002)..."
./bin/controller-app > logs/controller.log 2>&1 &
CONTROLLER_PID=$!

# Wait for controller
sleep 2

# Start API server on port 8080
echo "  • API Server (port 8080)..."
./bin/api-app > logs/api.log 2>&1 &
API_PID=$!

echo ""
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║                    ✅ ALL SERVICES RUNNING                     ║"
echo "╠════════════════════════════════════════════════════════════════╣"
echo "║  🌐 Web Interface:  http://localhost:8080                      ║"
echo "║  🔧 Controller:     localhost:9001                             ║"
echo "║  📡 API HTTP:       localhost:9002                             ║"
echo "║  💬 WebSocket:      ws://localhost:8080/api/ws                ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""
echo "📝 Logs:"
echo "  • Controller: logs/controller.log"
echo "  • API:        logs/api.log"
echo ""
echo "🎯 Quick Start:"
echo "  1. Open http://localhost:8080 in your browser"
echo "  2. Create services (Services tab)"
echo "  3. Manage policies (Policies tab)"
echo "  4. Send messages (Messages tab)"
echo "  5. Watch logs (Logs tab)"
echo ""
echo "Press Ctrl+C to stop all services"
echo ""

# Handle Ctrl+C
trap "echo ''; echo '🛑 Shutting down...'; kill $CONTROLLER_PID $API_PID 2>/dev/null; echo 'Done!'; exit 0" INT

# Wait for processes
wait
