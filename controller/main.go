package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	port := flag.Int("port", 9001, "Controller port")
	httpPort := flag.Int("http-port", 9002, "HTTP API port")
	flag.Parse()

	// Create authentication server first (without policy)
	authServer, err := NewAuthServer(*port, nil)
	if err != nil {
		log.Fatalf("Failed to create auth server: %v", err)
	}

	// Create policy engine with reference to auth server
	policy := NewPolicyEngine(authServer)
	policy.PrintPolicy()
	
	// Update auth server with policy reference
	authServer.policy = policy

	// Start HTTP API for policy management and system logs
	go startHTTPAPI(*httpPort, policy, authServer)

	// Start authentication server in a goroutine
	go func() {
		if err := authServer.Start(); err != nil {
			log.Fatalf("Auth server failed: %v", err)
		}
	}()

	// Wait a moment for server to start, then display information
	time.Sleep(500 * time.Millisecond)

	fmt.Printf("\n╔═════════════════════════════════════════════════╗\n")
	fmt.Printf("║        ZERO-TRUST VPN CONTROLLER (v1.0)         ║\n")
	fmt.Printf("╚═════════════════════════════════════════════════╝\n\n")

	fmt.Printf("📍 Controller listening on localhost:%d\n", *port)
	fmt.Printf("🔑 Controller Public Key: %x\n\n", authServer.publicKey[:16])
	fmt.Printf("🔐 Authentication Protocol:\n")
	fmt.Printf("   1. Node sends certificate request with public key\n")
	fmt.Printf("   2. Controller sends random challenge (nonce)\n")
	fmt.Printf("   3. Node signs challenge with private key\n")
	fmt.Printf("   4. Controller verifies signature and issues certificate\n")
	fmt.Printf("   5. Certificate valid for 2 minutes\n\n")

	// Start a monitoring goroutine
	go func() {
		for {
			time.Sleep(5 * time.Second)
			nodes := authServer.ListNodes()
			if len(nodes) > 0 {
				fmt.Printf("\n[%s] Active Nodes:\n", time.Now().Format("15:04:05"))
				for nodeID, cert := range nodes {
					expiresIn := time.Until(cert.ExpiresAt)
					status := "✓ valid"
					if expiresIn < 0 {
						status = "✗ expired"
					}
					fmt.Printf("  %s %s (%s) - expires in %v\n",
						nodeID[:8], cert.ServiceName, status, expiresIn.Round(time.Second))
				}
			}
		}
	}()

	// Keep the server running
	select {}
}

// startHTTPAPI starts an HTTP API for policy management
func startHTTPAPI(port int, policy *PolicyEngine, authServer *AuthServer) {
	http.HandleFunc("/api/system-logs", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == "OPTIONS" {
			return
		}
		
		if r.Method == "GET" {
			logs := authServer.GetSystemLogs()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{"logs": logs})
		}
	})

	http.HandleFunc("/api/policies", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == "OPTIONS" {
			return
		}
		
		if r.Method == "GET" {
			policies := policy.GetPolicies()
			// Convert to flat list for frontend
			type PolicyRule struct {
				From    string `json:"from"`
				To      string `json:"to"`
				Allowed bool   `json:"allowed"`
			}
			var rules []PolicyRule
			for from, destinations := range policies {
				for to, allowed := range destinations {
					rules = append(rules, PolicyRule{From: from, To: to, Allowed: allowed})
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{"policies": rules})
		}
	})

	http.HandleFunc("/api/policies/add", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == "OPTIONS" {
			return
		}
		
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			From    string `json:"from"`
			To      string `json:"to"`
			Allowed bool   `json:"allowed"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		policy.AddPolicy(req.From, req.To, req.Allowed)
		policy.PrintPolicy()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	})

	http.HandleFunc("/api/policies/remove", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == "OPTIONS" {
			return
		}
		
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			From string `json:"from"`
			To   string `json:"to"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		policy.RemovePolicy(req.From, req.To)
		policy.PrintPolicy()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	})

	log.Printf("[HTTP] Policy API listening on port %d", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatalf("HTTP API failed: %v", err)
	}
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
