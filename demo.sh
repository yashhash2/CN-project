#!/bin/bash

# Zero-Trust VPN Demo Script
# This script demonstrates the zero-trust overlay VPN with 3 services

set -e

echo "╔═════════════════════════════════════════════════════════════════╗"
echo "║        ZERO-TRUST OVERLAY VPN - DEMO (3 Services)              ║"
echo "║                                                                 ║"
echo "║  This demo shows:                                               ║"
echo "║  ✓ frontend → backend (allowed)                                ║"
echo "║  ✓ backend → database (allowed)                                ║"
echo "║  ✗ frontend → database (BLOCKED by policy)                     ║"
echo "╚═════════════════════════════════════════════════════════════════╝"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Build the project
echo "📦 Building controller..."
cd controller
go build -o controller-app . 2>/dev/null || {
    echo "❌ Failed to build controller"
    exit 1
}
cd ..

echo "📦 Building node agent..."
cd node
go build -o node-app . 2>/dev/null || {
    echo "❌ Failed to build node agent"
    exit 1
}
cd ..

echo "✓ Build successful"
echo ""

# Clean up any previous runs
pkill -f "controller-app" 2>/dev/null || true
pkill -f "node-app" 2>/dev/null || true
sleep 1

echo "🚀 Starting controller (port 9001)..."
./controller/controller-app -port 9001 > /tmp/controller.log 2>&1 &
CONTROLLER_PID=$!
sleep 2

echo "🚀 Starting frontend service (port 5001)..."
./node/node-app -service frontend -port 5001 -controller localhost:9001 -action demo > /tmp/frontend.log 2>&1 &
FRONTEND_PID=$!
sleep 2

echo "🚀 Starting backend service (port 5002)..."
./node/node-app -service backend -port 5002 -controller localhost:9001 -action demo > /tmp/backend.log 2>&1 &
BACKEND_PID=$!
sleep 2

echo "🚀 Starting database service (port 5003)..."
./node/node-app -service database -port 5003 -controller localhost:9001 -action demo > /tmp/database.log 2>&1 &
DATABASE_PID=$!
sleep 2

echo "✓ All services started"
echo ""

# Give everything time to authenticate
sleep 3

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 DEMO: Service-to-Service Communication Tests"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

echo "TEST 1: frontend → backend (should SUCCEED)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service frontend -port 15001 -controller localhost:9001 \
    -action connect -target backend -target-addr localhost:5002 > /tmp/test1.log 2>&1 || true
sleep 1
if grep -q "Connection established with backend" /tmp/test1.log 2>/dev/null; then
    echo "✓ SUCCESS: frontend can reach backend"
else
    echo "⚠ Check logs: /tmp/test1.log"
fi
echo ""

echo "TEST 2: backend → database (should SUCCEED)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service backend -port 15002 -controller localhost:9001 \
    -action connect -target database -target-addr localhost:5003 > /tmp/test2.log 2>&1 || true
sleep 1
if grep -q "Connection established with database" /tmp/test2.log 2>/dev/null; then
    echo "✓ SUCCESS: backend can reach database"
else
    echo "⚠ Check logs: /tmp/test2.log"
fi
echo ""

echo "TEST 3: frontend → database (should FAIL - POLICY BLOCKS)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service frontend -port 15003 -controller localhost:9001 \
    -action connect -target database -target-addr localhost:5003 > /tmp/test3.log 2>&1 || true
sleep 1
if grep -q "Connection rejected" /tmp/test3.log 2>/dev/null || \
   grep -q "policy blocks" /tmp/test3.log 2>/dev/null; then
    echo "✓ SUCCESS: frontend was correctly BLOCKED from reaching database"
    grep "rejected\|blocks" /tmp/test3.log | head -1 || true
else
    echo "⚠ Check logs: /tmp/test3.log"
fi
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📋 Log Files"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Controller:  tail -f /tmp/controller.log"
echo "Frontend:    tail -f /tmp/frontend.log"
echo "Backend:     tail -f /tmp/backend.log"
echo "Database:    tail -f /tmp/database.log"
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🔑 Key Points Demonstrated"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "1️⃣  AUTHENTICATION (Challenge-Response)"
echo "   - Each node generates Ed25519 keypair (asymmetric)"
echo "   - Node ID = SHA256(public_key)"
echo "   - Controller sends random nonce challenge"
echo "   - Node signs nonce with private key"
echo "   - Controller verifies signature = authentication"
echo ""
echo "2️⃣  SHORT-LIVED CERTIFICATES"
echo "   - Certificate valid for 2 minutes"
echo "   - Includes: node ID, service name, controller signature"
echo "   - Must be re-authenticated before expiry"
echo "   - Automatic re-auth when expired"
echo ""
echo "3️⃣  ZERO-TRUST AUTHORIZATION"
echo "   - Even authenticated nodes must pass authorization check"
echo "   - Policy is explicit whitelist:"
echo "     ✓ frontend → backend"
echo "     ✓ backend → database"
echo "     ✗ frontend → database (DENIED)"
echo "   - Each connection is mutually authenticated"
echo ""
echo "4️⃣  NO CONTROLLER IN DATA PATH"
echo "   - Authentication happens at setup"
echo "   - Data flows peer-to-peer (TCP in this demo)"
echo "   - Controller not involved in data transfer"
echo ""

echo "To stop the demo, press Ctrl+C or run:"
echo "  pkill -f 'controller-app|node-app'"
echo ""

# Keep running until interrupted
wait
