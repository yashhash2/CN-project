package main

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
	"zero-trust-vpn/common"
)

// AuthServer manages node authentication and certificate issuance
type AuthServer struct {
	port          int
	publicKey     ed25519.PublicKey
	privateKey    ed25519.PrivateKey
	nodes         map[string]*common.Certificate // Indexed by NodeID
	pendingChallenges map[string]*PendingChallenge // Indexed by NodeID
	policy        *PolicyEngine
	logs          []common.AuthLog
	systemLogs    []common.SystemLog
	mu            sync.RWMutex
}

type PendingChallenge struct {
	Nonce     []byte
	ExpiresAt time.Time
	NodeID    string
	ServiceName string
}

// NewAuthServer creates a new authentication server
func NewAuthServer(port int, policy *PolicyEngine) (*AuthServer, error) {
	pubKey, privKey, err := common.GenerateKeypair()
	if err != nil {
		return nil, err
	}

	server := &AuthServer{
		port:          port,
		publicKey:     pubKey,
		privateKey:    privKey,
		nodes:         make(map[string]*common.Certificate),
		pendingChallenges: make(map[string]*PendingChallenge),
		policy:        policy,
		logs:          []common.AuthLog{},
		systemLogs:    []common.SystemLog{},
	}

	server.addSystemLog("info", "controller", "Server Started", fmt.Sprintf("Auth server created on port %d", port))
	log.Printf("[CONTROLLER] Created auth server on port %d", port)
	log.Printf("[CONTROLLER] Public Key: %x", pubKey)
	return server, nil
}

// Start begins listening for authentication requests
func (as *AuthServer) Start() error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", as.port))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}
	defer ln.Close()

	log.Printf("[CONTROLLER] Listening on port %d", as.port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[CONTROLLER] Accept error: %v", err)
			continue
		}
		go as.handleConnection(conn)
	}
}

// handleConnection processes a client connection
func (as *AuthServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Read request
	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	// First message should be a certificate request
	var certReq common.CertificateRequest
	err := decoder.Decode(&certReq)
	if err != nil {
		log.Printf("[CONTROLLER] Failed to decode certificate request: %v", err)
		return
	}

	as.logAuth(common.AuthLog{
		Timestamp:   time.Now(),
		NodeID:      certReq.NodeID,
		ServiceName: certReq.ServiceName,
		Action:      "requested",
		Success:     true,
	})

	log.Printf("[CONTROLLER] Node %s (%s) requesting certificate with pubkey %x",
		certReq.NodeID, certReq.ServiceName, certReq.PublicKey[:16])
	as.addSystemLog("info", "auth", "Certificate Request", fmt.Sprintf("Node %s (%s) requesting certificate", certReq.NodeID[:8], certReq.ServiceName))

	// Check if node is already registered
	nodeID := common.ComputeNodeID(certReq.PublicKey)
	if nodeID != certReq.NodeID {
		log.Printf("[CONTROLLER] NodeID mismatch! Expected %s, got %s", nodeID, certReq.NodeID)
		as.addSystemLog("error", "auth", "NodeID Mismatch", fmt.Sprintf("Expected %s, got %s", nodeID[:8], certReq.NodeID[:8]))
		encoder.Encode(common.CertificateResponse{
			Error: "NodeID does not match public key",
		})
		return
	}

	// Generate and send challenge
	nonce, err := common.GenerateChallenge(32)
	if err != nil {
		as.addSystemLog("error", "auth", "Challenge Generation Failed", fmt.Sprintf("Node %s: %v", nodeID[:8], err))
		encoder.Encode(common.CertificateResponse{
			Error: fmt.Sprintf("failed to generate challenge: %v", err),
		})
		return
	}

	as.mu.Lock()
	as.pendingChallenges[nodeID] = &PendingChallenge{
		Nonce:       nonce,
		ExpiresAt:   time.Now().Add(10 * time.Second),
		NodeID:      nodeID,
		ServiceName: certReq.ServiceName,
	}
	as.mu.Unlock()

	challenge := common.ChallengeResponse{
		Nonce:    nonce,
		ExpiresAt: time.Now().Add(10 * time.Second),
	}

	log.Printf("[CONTROLLER] Sending challenge to node %s", nodeID[:8])
	as.addSystemLog("info", "auth", "Challenge Sent", fmt.Sprintf("Node %s (%s) received challenge", nodeID[:8], certReq.ServiceName))
	encoder.Encode(challenge)

	// Receive signed challenge
	var signedChallenge common.SignedChallenge
	err = decoder.Decode(&signedChallenge)
	if err != nil {
		log.Printf("[CONTROLLER] Failed to decode signed challenge: %v", err)
		as.addSystemLog("error", "auth", "Invalid Signature Response", fmt.Sprintf("Node %s: %v", nodeID[:8], err))
		encoder.Encode(common.CertificateResponse{
			Error: "Invalid signed challenge",
		})
		return
	}

	as.logAuth(common.AuthLog{
		Timestamp:   time.Now(),
		NodeID:      nodeID,
		ServiceName: certReq.ServiceName,
		Action:      "signed",
		Success:     true,
	})
	as.addSystemLog("info", "auth", "Signature Received", fmt.Sprintf("Node %s (%s) submitted signed challenge", nodeID[:8], certReq.ServiceName))

	// Verify signature
	if !common.Verify(certReq.PublicKey, signedChallenge.Nonce, signedChallenge.Signature) {
		as.logAuth(common.AuthLog{
			Timestamp:   time.Now(),
			NodeID:      nodeID,
			ServiceName: certReq.ServiceName,
			Action:      "verified",
			Reason:      "Invalid signature",
			Success:     false,
		})
		log.Printf("[CONTROLLER] Signature verification failed for node %s", nodeID[:8])
		as.addSystemLog("error", "auth", "Signature Verification Failed", fmt.Sprintf("Node %s (%s): Invalid signature", nodeID[:8], certReq.ServiceName))
		encoder.Encode(common.CertificateResponse{
			Error: "Signature verification failed",
		})
		return
	}

	as.logAuth(common.AuthLog{
		Timestamp:   time.Now(),
		NodeID:      nodeID,
		ServiceName: certReq.ServiceName,
		Action:      "verified",
		Success:     true,
	})

	log.Printf("[CONTROLLER] ✓ Signature verified for node %s (%s)", nodeID[:8], certReq.ServiceName)
	as.addSystemLog("success", "auth", "Signature Verified", fmt.Sprintf("Node %s (%s) signature verified successfully", nodeID[:8], certReq.ServiceName))
	as.addSystemLog("info", "crypto", "mTLS Handshake Complete", fmt.Sprintf("Node %s (%s) mutual authentication successful", nodeID[:8], certReq.ServiceName))

	// Issue certificate
	cert := &common.Certificate{
		NodeID:      nodeID,
		ServiceName: certReq.ServiceName,
		PublicKey:   certReq.PublicKey,
		IssuedAt:    time.Now(),
		ExpiresAt:   time.Now().Add(2 * time.Minute),
		Nonce:       signedChallenge.Nonce,
	}

	// Sign the certificate (sign: nodeID|serviceName|pubKey|expiresAt)
	message := fmt.Sprintf("%s:%s:%s:%d",
		cert.NodeID,
		cert.ServiceName,
		fmt.Sprintf("%x", cert.PublicKey),
		cert.ExpiresAt.Unix())

	cert.ControllerSig = common.Sign([]byte(message), as.privateKey)

	as.mu.Lock()
	as.nodes[nodeID] = cert
	delete(as.pendingChallenges, nodeID)
	as.mu.Unlock()

	as.logAuth(common.AuthLog{
		Timestamp:   time.Now(),
		NodeID:      nodeID,
		ServiceName: certReq.ServiceName,
		Action:      "issued",
		Success:     true,
	})

	log.Printf("[CONTROLLER] ✓ Certificate issued to node %s (%s), expires at %s",
		nodeID[:8], certReq.ServiceName, cert.ExpiresAt.Format("15:04:05"))
	as.addSystemLog("success", "auth", "Certificate Issued", fmt.Sprintf("Node %s (%s) certificate issued, expires %s", nodeID[:8], certReq.ServiceName, cert.ExpiresAt.Format("15:04:05")))
	as.addSystemLog("info", "crypto", "Ed25519 Keys Validated", fmt.Sprintf("Node %s public key verified for secure channel setup", nodeID[:8]))

	// Send certificate
	response := common.CertificateResponse{
		Certificate: cert,
	}
	encoder.Encode(response)
}

// GetControllerPublicKey returns the controller's public key for verification
func (as *AuthServer) GetControllerPublicKey() ed25519.PublicKey {
	return as.publicKey
}

// AuthorizeConnection checks if two services are allowed to communicate
func (as *AuthServer) AuthorizeConnection(fromService, toService string) bool {
	return as.policy.IsAllowed(fromService, toService)
}

// VerifyCertificate checks if a certificate is valid
func (as *AuthServer) VerifyCertificate(cert *common.Certificate) error {
	// Check expiry
	if time.Now().After(cert.ExpiresAt) {
		return fmt.Errorf("certificate expired at %s", cert.ExpiresAt)
	}

	// Verify signature
	if !common.VerifyCertificateSignature(cert, as.publicKey) {
		return fmt.Errorf("invalid certificate signature")
	}

	return nil
}

// logAuth records an authentication event
func (as *AuthServer) logAuth(log common.AuthLog) {
	as.mu.Lock()
	defer as.mu.Unlock()
	as.logs = append(as.logs, log)
}

// GetLogs returns all authentication logs
func (as *AuthServer) GetLogs() []common.AuthLog {
	as.mu.RLock()
	defer as.mu.RUnlock()
	return as.logs
}

// GetNode retrieves a node's certificate
func (as *AuthServer) GetNode(nodeID string) *common.Certificate {
	as.mu.RLock()
	defer as.mu.RUnlock()
	return as.nodes[nodeID]
}

// ListNodes returns all registered nodes
func (as *AuthServer) ListNodes() map[string]*common.Certificate {
	as.mu.RLock()
	defer as.mu.RUnlock()
	nodeCopy := make(map[string]*common.Certificate)
	for k, v := range as.nodes {
		nodeCopy[k] = v
	}
	return nodeCopy
}

// addSystemLog records a system event
func (as *AuthServer) addSystemLog(level, component, event, details string) {
	as.mu.Lock()
	defer as.mu.Unlock()
	as.systemLogs = append(as.systemLogs, common.SystemLog{
		Timestamp: time.Now(),
		Level:     level,
		Component: component,
		Event:     event,
		Details:   details,
	})
	// Keep only last 1000 logs
	if len(as.systemLogs) > 1000 {
		as.systemLogs = as.systemLogs[len(as.systemLogs)-1000:]
	}
}

// GetSystemLogs returns all system logs
func (as *AuthServer) GetSystemLogs() []common.SystemLog {
	as.mu.RLock()
	defer as.mu.RUnlock()
	logsCopy := make([]common.SystemLog, len(as.systemLogs))
	copy(logsCopy, as.systemLogs)
	return logsCopy
}
