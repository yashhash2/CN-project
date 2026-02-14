#!/bin/bash

# Quick start script - opens multiple terminals automatically (macOS)

echo "🚀 Starting Zero-Trust VPN Multi-Terminal Demo..."
echo ""

# Start controller in new terminal
osascript -e 'tell application "Terminal"
    do script "cd /Users/yashkumarsingh/projects/zero-trust-vpn && echo \"📡 CONTROLLER\" && ./controller-app -port 9001 -http-port 9002"
end tell'

sleep 2

# Start alice in new terminal
osascript -e 'tell application "Terminal"
    do script "cd /Users/yashkumarsingh/projects/zero-trust-vpn && chmod +x run-node.sh && echo \"👤 NODE: ALICE\" && ./run-node.sh alice 7001"
end tell'

sleep 1

# Start bob in new terminal
osascript -e 'tell application "Terminal"
    do script "cd /Users/yashkumarsingh/projects/zero-trust-vpn && echo \"👤 NODE: BOB\" && ./run-node.sh bob 7002"
end tell'

sleep 1

# Start charlie in new terminal
osascript -e 'tell application "Terminal"
    do script "cd /Users/yashkumarsingh/projects/zero-trust-vpn && echo \"👤 NODE: CHARLIE\" && ./run-node.sh charlie 7003"
end tell'

echo "✅ All terminals opened!"
echo ""
echo "📖 Instructions:"
echo "   1. Wait for all nodes to authenticate (look for ✅ in each terminal)"
echo "   2. In alice's terminal, type: send bob Hello from Alice!"
echo "   3. Watch bob's terminal for decryption logs"
echo "   4. In bob's terminal, type: send alice Hi Alice!"
echo ""
echo "Type 'status' in any node terminal to see connection info"
echo "Type 'quit' to exit a node"
