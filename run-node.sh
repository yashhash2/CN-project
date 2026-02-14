#!/bin/bash

# Run a single VPN node with visible logs
# Usage: ./run-node.sh <service-name> <port>

if [ "$#" -ne 2 ]; then
    echo "Usage: ./run-node.sh <service-name> <port>"
    echo "Example: ./run-node.sh alice 7001"
    exit 1
fi

SERVICE_NAME=$1
PORT=$2
CONTROLLER="localhost:9001"

echo "╔════════════════════════════════════════════════════════════╗"
echo "║          Starting VPN Node: $SERVICE_NAME (Port: $PORT)"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""
echo "Controller: $CONTROLLER"
echo "Service:    $SERVICE_NAME"
echo "Port:       $PORT"
echo ""
echo "Press Ctrl+C to stop"
echo "════════════════════════════════════════════════════════════"
echo ""

# Create a simple Go program to run a node
cat > /tmp/node_${SERVICE_NAME}.go << 'EOF'
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"zero-trust-vpn/pkg/node"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Usage: node-runner <service-name> <controller-addr> <port>")
		os.Exit(1)
	}

	serviceName := os.Args[1]
	controllerAddr := os.Args[2]
	port := os.Args[3]

	portInt := 0
	fmt.Sscanf(port, "%d", &portInt)

	// Create node
	n, err := node.NewNode(serviceName, controllerAddr, portInt)
	if err != nil {
		log.Fatalf("Failed to create node: %v", err)
	}

	// Start listener
	if err := n.Start(); err != nil {
		log.Fatalf("Failed to start node: %v", err)
	}

	// Authenticate
	fmt.Printf("\n🔐 Authenticating with controller...\n")
	if err := n.Authenticate(); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	cert := n.GetCertificate()
	fmt.Printf("\n✅ Authenticated! Certificate expires: %s\n", cert.ExpiresAt.Format("15:04:05"))
	fmt.Printf("📍 Node ID: %s\n", n.NodeID[:16])
	fmt.Printf("🎧 Listening on port: %d\n\n", portInt)

	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║  Commands:                                                 ║")
	fmt.Println("║    send <service> <message>  - Send encrypted message      ║")
	fmt.Println("║    status                    - Show node status            ║")
	fmt.Println("║    quit                      - Exit                        ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println("")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("[%s]> ", serviceName)
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.SplitN(input, " ", 3)
		cmd := parts[0]

		switch cmd {
		case "send":
			if len(parts) < 3 {
				fmt.Println("Usage: send <service> <message>")
				continue
			}
			toService := parts[1]
			message := parts[2]

			// Determine target port (simple mapping)
			targetPorts := map[string]int{
				"alice": 7001,
				"bob":   7002,
				"charlie": 7003,
				"dave":  7004,
			}

			targetPort, ok := targetPorts[toService]
			if !ok {
				fmt.Printf("Unknown service: %s\n", toService)
				continue
			}

			targetAddr := fmt.Sprintf("localhost:%d", targetPort)
			
			fmt.Printf("\n→ Connecting to %s at %s...\n", toService, targetAddr)
			conn, err := n.ConnectToPeer(toService, targetAddr)
			if err != nil {
				fmt.Printf("✗ Connection failed: %v\n\n", err)
				continue
			}

			// Get secure channel
			peerConn := n.Peers[toService]
			if peerConn == nil || peerConn.SecureChannel == nil {
				fmt.Printf("✗ No secure channel\n\n")
				conn.Close()
				continue
			}

			// Encrypt and send
			encrypted, err := peerConn.SecureChannel.Encrypt([]byte(message))
			if err != nil {
				fmt.Printf("✗ Encryption failed: %v\n\n", err)
				conn.Close()
				continue
			}

			fmt.Printf("🔒 Encrypted: %d bytes → %d bytes ciphertext\n", len(message), len(encrypted))
			
			if _, err := conn.Write(encrypted); err != nil {
				fmt.Printf("✗ Send failed: %v\n\n", err)
				conn.Close()
				continue
			}

			fmt.Printf("✅ Message sent to %s (encrypted)\n\n", toService)
			conn.Close()

		case "status":
			cert := n.GetCertificate()
			if cert != nil {
				fmt.Printf("\n📋 Status:\n")
				fmt.Printf("   Service: %s\n", serviceName)
				fmt.Printf("   Node ID: %s\n", n.NodeID[:16])
				fmt.Printf("   Port: %d\n", portInt)
				fmt.Printf("   Cert Expires: %s\n", cert.ExpiresAt.Format("15:04:05"))
				fmt.Printf("   Active Peers: %d\n\n", len(n.Peers))
			}

		case "quit", "exit":
			fmt.Println("\nShutting down...")
			return

		default:
			fmt.Printf("Unknown command: %s\n", cmd)
		}
	}
}
EOF

# Build and run
cd /Users/yashkumarsingh/projects/zero-trust-vpn
go run /tmp/node_${SERVICE_NAME}.go "$SERVICE_NAME" "$CONTROLLER" "$PORT"
