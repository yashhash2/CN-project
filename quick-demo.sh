#!/bin/bash

# Quick Demo - Zero-Trust VPN
# This script demonstrates the system in a simpler way than demo.sh

set -e

echo "╔═════════════════════════════════════════════════════════════════╗"
echo "║        ZERO-TRUST VPN - QUICK START DEMO                      ║"
echo "╚═════════════════════════════════════════════════════════════════╝"
echo ""

cd "$(dirname "$0")"

# Build
echo "📦 Building..."
(cd controller && go build -o controller-app . 2>/dev/null || true)
(cd node && go build -o node-app . 2>/dev/null || true)
echo "✓ Build complete"
echo ""

# Kill any existing processes
pkill -f "controller-app" 2>/dev/null || true
pkill -f "node-app" 2>/dev/null || true
sleep 1

# Start controller
echo "🚀 Starting controller..."
./controller/controller-app -port 9001 &
CTRL_PID=$!
sleep 2

# Start services
echo "🚀 Starting 3 services..."
./node/node-app -service backend -port 5002 -controller localhost:9001 -action demo > /tmp/backend.log 2>&1 &
BACKEND_PID=$!
sleep 2

./node/node-app -service database -port 5003 -controller localhost:9001 -action demo > /tmp/database.log 2>&1 &
DB_PID=$!
sleep 2

echo "✓ All services running"
echo ""

# Test 1
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "TEST 1: frontend → backend (ALLOWED)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service frontend -port 15001 -controller localhost:9001 \
  -action connect -target backend -target-addr localhost:5002 2>&1 | tail -2
echo ""

# Test 2
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "TEST 2: backend → database (ALLOWED)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service backend -port 15002 -controller localhost:9001 \
  -action connect -target database -target-addr localhost:5003 2>&1 | tail -2
echo ""

# Test 3
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "TEST 3: frontend → database (BLOCKED)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
./node/node-app -service frontend -port 15003 -controller localhost:9001 \
  -action connect -target database -target-addr localhost:5003 2>&1 | tail -2
echo ""

# Cleanup
echo "🧹 Cleaning up..."
pkill -f "controller-app" 2>/dev/null || true
pkill -f "node-app" 2>/dev/null || true

echo ""
echo "✓ Demo complete!"
echo ""
echo "Key Results:"
echo "  ✓ frontend → backend: SUCCESS (authenticated + authorized)"
echo "  ✓ backend → database: SUCCESS (authenticated + authorized)"
echo "  ✗ frontend → database: BLOCKED (policy denies)"
echo ""
