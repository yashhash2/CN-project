package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Service represents the running configuration of a node
type Service struct {
	Name           string
	Node           *Node
	ListenPort     int
	ControllerAddr string
}

func main() {
	serviceName := flag.String("service", "frontend", "Service name (frontend, backend, database)")
	port := flag.Int("port", 0, "Listen port")
	policyAPI := flag.String("policy-api", "http://localhost:9002", "Policy API address")
	controller := flag.String("controller", "localhost:9001", "Controller address")
	action := flag.String("action", "interactive", "Action: interactive, listen, connect, or demo")
	target := flag.String("target", "", "Target service name (for connect action)")
	targetAddr := flag.String("target-addr", "", "Target service address (for connect action)")

	flag.Parse()

	// Validate service name
	portMap := map[string]int{
		"frontend": 5001,
		"backend":  5002,
		"database": 5003,
	}

	validServices := map[string]bool{
		"frontend": true,
		"backend":  true,
		"database": true,
	}
	if !validServices[*serviceName] {
		log.Fatalf("Invalid service name: %s", *serviceName)
	}

	if *port == 0 {
		// Default ports
		portMap := map[string]int{
			"frontend": 5001,
			"backend":  5002,
			"database": 5003,
		}
		*port = portMap[*serviceName]
	}

	// Create node
	node, err := NewNode(*serviceName, *controller, *policyAPI, *port)
	if err != nil {
		log.Fatalf("Failed to create node: %v", err)
	}

	// Start listening
	if err := node.Start(); err != nil {
		log.Fatalf("Failed to start node: %v", err)
	}

	fmt.Printf("\n╔═════════════════════════════════════════════════╗\n")
	fmt.Printf("║      ZERO-TRUST VPN NODE AGENT (v1.0)          ║\n")
	fmt.Printf("╚═════════════════════════════════════════════════╝\n\n")

	fmt.Printf("🔧 Service:       %s\n", *serviceName)
	fmt.Printf("📍 Listen Port:   %d\n", *port)
	fmt.Printf("🎯 Controller:    %s\n", *controller)
	fmt.Printf("🔑 Node ID:       %s...\n\n", node.NodeID[:8])

	// Authenticate with controller
	fmt.Printf("🔐 Authenticating with controller...\n")
	if err := node.Authenticate(); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	fmt.Printf("✓ Node authenticated successfully!\n")
	fmt.Printf("  Certificate expires: %s\n\n", node.GetCertificate().ExpiresAt.Format("15:04:05"))

	// Start re-authentication monitor
	go monitorCertificateExpiry(node)

	// Handle actions
	switch *action {
	case "interactive":
		fmt.Printf("👂 Node listening for connections...\n")
		fmt.Printf("💬 Interactive mode ready.\n")
		fmt.Printf("   Type: connect <service> [message]\n")
		fmt.Printf("   (example: connect database Hello DB!)\n")
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Printf("\n[%s] > ", *serviceName)
			if !scanner.Scan() {
				break
			}
			text := strings.TrimSpace(scanner.Text())
			if text == "" {
				continue
			}
			parts := strings.SplitN(text, " ", 3)
			if parts[0] == "connect" && len(parts) >= 2 {
				targetSvc := parts[1]
				targetPort, ok := portMap[targetSvc]
				if !ok {
					fmt.Printf("Unknown service: %s. Available: frontend, backend, database\n", targetSvc)
					continue
				}
				msg := "Hello from " + *serviceName
				if len(parts) >= 3 {
					msg = parts[2]
				}
				targetAddress := fmt.Sprintf("localhost:%d", targetPort)
				fmt.Printf("🔗 Connecting to %s at %s...\n", targetSvc, targetAddress)
				conn, err := node.ConnectToPeer(targetSvc, targetAddress)
				if err != nil {
					fmt.Printf("✗ Connection failed: %v\n", err)
					continue
				}
				fmt.Printf("✓ Connected! Sending message: '%s'\n", msg)
				err = node.SendMessage(conn, msg)
				if err != nil {
					fmt.Printf("✗ Failed to send message: %v\n", err)
				} else {
					fmt.Printf("✓ Message sent successfully\n")
				}
				conn.Close()
			} else {
				fmt.Printf("Unknown command. Use: connect <service> [message]\n")
			}
		}

	case "listen":
		fmt.Printf("👂 Node listening for connections...\n")
		select {}

	case "connect":
		if *target == "" || *targetAddr == "" {
			log.Fatalf("connect action requires -target and -target-addr")
		}
		time.Sleep(1 * time.Second)
		fmt.Printf("🔗 Connecting to %s at %s...\n", *target, *targetAddr)
		conn, err := node.ConnectToPeer(*target, *targetAddr)
		if err != nil {
			log.Fatalf("Connection failed: %v", err)
		}
		defer conn.Close()

		fmt.Printf("✓ Connected! Sending test message...\n")
		node.SendMessage(conn, "Hello from "+*serviceName)
		time.Sleep(1 * time.Second)
		fmt.Printf("✓ Demo complete.\n")

	case "demo":
		fmt.Printf("🎬 Running in demo mode\n")
		select {}

	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}

// monitorCertificateExpiry checks the certificate and warns when it's about to expire
func monitorCertificateExpiry(node *Node) {
	for {
		time.Sleep(10 * time.Second)
		cert := node.GetCertificate()
		if cert == nil {
			continue
		}

		expiresIn := time.Until(cert.ExpiresAt)
		if expiresIn <= 0 {
			log.Printf("[%s] ⚠️  Certificate EXPIRED! Re-authenticating...", node.ServiceName)
			if err := node.Authenticate(); err != nil {
				log.Printf("[%s] Re-authentication failed: %v", node.ServiceName, err)
			} else {
				log.Printf("[%s] ✓ Re-authenticated successfully", node.ServiceName)
			}
		} else if expiresIn < 30*time.Second {
			log.Printf("[%s] ⚠️  Certificate expires in %v", node.ServiceName, expiresIn.Round(time.Second))
		}
	}
}
