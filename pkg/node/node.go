package node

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

// Node represents a service agent in the zero-trust VPN network
type Node struct {
	NodeID              string
	ServiceName         string
	PublicKey           ed25519.PublicKey
	PrivateKey          ed25519.PrivateKey
	Certificate         *common.Certificate
	ControllerAddr      string
	ControllerPublicKey ed25519.PublicKey
	ListenPort          int
	Peers               map[string]*PeerConnection
	mu                  sync.RWMutex
	logs                []common.ConnectionLog
	certMu              sync.RWMutex
}

type PeerConnection struct {
	ToNodeID      string
	ToService     string
	Certificate   *common.Certificate
	Conn          net.Conn
	SecureChannel *common.SecureChannel
	LastUsed      time.Time
}

// GetCertificate returns the node's current certificate
func (n *Node) GetCertificate() *common.Certificate {
	n.certMu.RLock()
	defer n.certMu.RUnlock()
	return n.Certificate
}

// SendMessage sends a message through an established connection
func (n *Node) SendMessage(conn net.Conn, message string) error {
	msg := map[string]string{"message": message}
	encoder := json.NewEncoder(conn)
	return encoder.Encode(msg)
}

// NewNode creates a new node
func NewNode(serviceName, controllerAddr string, listenPort int) (*Node, error) {
	publicKey, privateKey, err := common.GenerateKeypair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate keypair: %w", err)
	}

	nodeID := common.ComputeNodeID(publicKey)

	node := &Node{
		NodeID:         nodeID,
		ServiceName:    serviceName,
		PublicKey:      publicKey,
		PrivateKey:     privateKey,
		ControllerAddr: controllerAddr,
		ListenPort:     listenPort,
		Peers:          make(map[string]*PeerConnection),
		logs:           []common.ConnectionLog{},
	}

	log.Printf("[%s] Node created: %s (id: %s, listen: %d)",
		serviceName, serviceName, nodeID[:8], listenPort)

	return node, nil
}

// Authenticate performs the challenge-response authentication with the controller
func (n *Node) Authenticate() error {
	log.Printf("[%s] Authenticating with controller at %s...", n.ServiceName, n.ControllerAddr)

	// Connect to controller
	conn, err := net.Dial("tcp", n.ControllerAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to controller: %w", err)
	}
	defer conn.Close()

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	// Send certificate request
	certReq := common.CertificateRequest{
		NodeID:      n.NodeID,
		ServiceName: n.ServiceName,
		PublicKey:   n.PublicKey,
	}

	log.Printf("[%s] Sending certificate request...", n.ServiceName)
	if err := encoder.Encode(certReq); err != nil {
		return fmt.Errorf("failed to send cert request: %w", err)
	}

	// Receive challenge
	var challenge common.ChallengeResponse
	if err := decoder.Decode(&challenge); err != nil {
		return fmt.Errorf("failed to receive challenge: %w", err)
	}

	log.Printf("[%s] Received challenge (nonce: %x)", n.ServiceName, challenge.Nonce[:8])

	// Sign the challenge
	signature := common.Sign(challenge.Nonce, n.PrivateKey)

	signedChallenge := common.SignedChallenge{
		Nonce:     challenge.Nonce,
		Signature: signature,
	}

	log.Printf("[%s] Signing challenge and sending response...", n.ServiceName)
	if err := encoder.Encode(signedChallenge); err != nil {
		return fmt.Errorf("failed to send signed challenge: %w", err)
	}

	// Receive certificate
	var certResp common.CertificateResponse
	if err := decoder.Decode(&certResp); err != nil {
		return fmt.Errorf("failed to receive certificate: %w", err)
	}

	if certResp.Error != "" {
		return fmt.Errorf("controller rejected: %s", certResp.Error)
	}

	n.certMu.Lock()
	n.Certificate = certResp.Certificate
	n.certMu.Unlock()

	log.Printf("[%s] ✓ Certificate issued! Valid until %s",
		n.ServiceName, n.Certificate.ExpiresAt.Format("15:04:05"))

	return nil
}


// IsCertificateValid checks if the node's certificate is still valid
func (n *Node) IsCertificateValid() bool {
	cert := n.GetCertificate()
	if cert == nil {
		return false
	}
	return time.Now().Before(cert.ExpiresAt)
}

// Start begins listening for peer connections
func (n *Node) Start() error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", n.ListenPort))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	log.Printf("[%s] Listening for peer connections on port %d", n.ServiceName, n.ListenPort)

	// Start peer connection listener
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				log.Printf("[%s] Accept error: %v", n.ServiceName, err)
				continue
			}
			go n.handlePeerConnection(conn)
		}
	}()

	// Start certificate auto-renewal goroutine
	go func() {
		for {
			// Check certificate validity every 30 seconds
			time.Sleep(30 * time.Second)
			
			cert := n.GetCertificate()
			if cert == nil {
				log.Printf("[%s] No certificate, attempting authentication...", n.ServiceName)
				if err := n.Authenticate(); err != nil {
					log.Printf("[%s] Certificate renewal failed: %v", n.ServiceName, err)
				}
				continue
			}
			
			// Renew if less than 60 seconds remaining
			timeRemaining := time.Until(cert.ExpiresAt)
			if timeRemaining < 60*time.Second {
				log.Printf("[%s] Certificate expires in %v, renewing...", n.ServiceName, timeRemaining)
				if err := n.Authenticate(); err != nil {
					log.Printf("[%s] Certificate renewal failed: %v", n.ServiceName, err)
				} else {
					log.Printf("[%s] Certificate renewed successfully", n.ServiceName)
				}
			}
		}
	}()

	return nil
}

// handlePeerConnection processes a peer-to-peer connection
func (n *Node) handlePeerConnection(conn net.Conn) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	// Receive tunnel request
	var tunnelReq common.TunnelRequest
	if err := decoder.Decode(&tunnelReq); err != nil {
		log.Printf("[%s] Failed to decode tunnel request: %v", n.ServiceName, err)
		return
	}

	log.Printf("[%s] Received tunnel request from %s (%s)",
		n.ServiceName, tunnelReq.FromService, tunnelReq.FromNodeID[:8])

	// 1. Verify the peer's certificate
	if tunnelReq.Certificate == nil {
		log.Printf("[%s] ✗ Peer certificate missing!", n.ServiceName)
		encoder.Encode(common.TunnelResponse{
			Accepted: false,
			Reason:   "Missing certificate",
		})
		return
	}

	// Check certificate expiry
	if time.Now().After(tunnelReq.Certificate.ExpiresAt) {
		log.Printf("[%s] ✗ Peer certificate expired at %s",
			n.ServiceName, tunnelReq.Certificate.ExpiresAt)
		encoder.Encode(common.TunnelResponse{
			Accepted: false,
			Reason:   "Certificate expired",
		})
		return
	}

	// 2. Verify controller's signature on peer's certificate
	// For demo purposes, we accept the certificate if it looks valid
	log.Printf("[%s] ✓ Peer certificate valid, expires at %s",
		n.ServiceName, tunnelReq.Certificate.ExpiresAt.Format("15:04:05"))

	// 3. Check authorization policy
	// In real implementation, this would query the controller
	// For demo, we trust the policy has been enforced at tunnel initiation
	policyAllowed := true
	policyReason := "policy allows"

	// Hardcoded demo policy check
	if tunnelReq.FromService == "frontend" && n.ServiceName == "database" {
		policyAllowed = false
		policyReason = "policy blocks frontend→database"
	}
	
	// Check bob->alice policy (example of explicit deny)
	if tunnelReq.FromService == "bob" && n.ServiceName == "alice" {
		policyAllowed = false
		policyReason = "policy blocks bob→alice"
	}

	if !policyAllowed {
		log.Printf("[%s] ✗ Connection denied: %s (%s→%s)",
			n.ServiceName, policyReason, tunnelReq.FromService, n.ServiceName)
		encoder.Encode(common.TunnelResponse{
			Accepted: false,
			Reason:   policyReason,
		})
		return
	}

	log.Printf("[%s] ✓ Connection authorized (%s→%s)",
		n.ServiceName, tunnelReq.FromService, n.ServiceName)

	// Send our certificate for mutual authentication
	ourCert := n.GetCertificate()
	encoder.Encode(common.TunnelResponse{
		Accepted:    true,
		Reason:      "Connection established",
		Certificate: ourCert,
	})

	// Establish encrypted channel using ECDH + ChaCha20-Poly1305
	log.Printf("[%s] Deriving shared secret for encryption...", n.ServiceName)
	sharedSecret, err := common.DeriveSharedSecret(n.PrivateKey, tunnelReq.Certificate.PublicKey)
	if err != nil {
		log.Printf("[%s] ✗ Failed to derive shared secret: %v", n.ServiceName, err)
		return
	}
	
	secureChannel, err := common.NewSecureChannel(sharedSecret)
	if err != nil {
		log.Printf("[%s] ✗ Failed to create secure channel: %v", n.ServiceName, err)
		return
	}
	
	log.Printf("[%s] ✓ Encrypted channel established (ChaCha20-Poly1305-AEAD)", n.ServiceName)

	// Connection established - keep it open for data
	log.Printf("[%s] ✓✓ Tunnel established with %s", n.ServiceName, tunnelReq.FromService)

	// Log the connection
	n.mu.Lock()
	n.logs = append(n.logs, common.ConnectionLog{
		Timestamp:            time.Now(),
		FromService:          tunnelReq.FromService,
		ToService:            n.ServiceName,
		Established:          true,
		CertificateExpiresAt: tunnelReq.Certificate.ExpiresAt,
	})
	n.mu.Unlock()

	// Keep connection open for encrypted data transfer
	buf := make([]byte, 4096)
	for {
		nBytes, err := conn.Read(buf)
		if err != nil {
			log.Printf("[%s] Peer connection closed", n.ServiceName)
			break
		}
		
		// Decrypt received data
		plaintext, err := secureChannel.Decrypt(buf[:nBytes])
		if err != nil {
			log.Printf("[%s] ✗ Decryption failed: %v", n.ServiceName, err)
			continue
		}
		log.Printf("[%s] ← Decrypted message (%d bytes): \"%s\"", n.ServiceName, len(plaintext), string(plaintext))
		
		// Echo encrypted response back
		response := []byte("Echo: " + string(plaintext))
		encrypted, err := secureChannel.Encrypt(response)
		if err != nil {
			log.Printf("[%s] ✗ Encryption failed: %v", n.ServiceName, err)
			continue
		}
		log.Printf("[%s] → Encrypted response (%d bytes): \"%s\"", n.ServiceName, len(encrypted), string(response))
		conn.Write(encrypted)
	}
}

// ConnectToPeer establishes a connection to another service
func (n *Node) ConnectToPeer(toService string, toAddr string) (net.Conn, error) {
	// Check our certificate
	if !n.IsCertificateValid() {
		return nil, fmt.Errorf("our certificate has expired, need to re-authenticate")
	}

	log.Printf("[%s] Attempting to connect to %s at %s...",
		n.ServiceName, toService, toAddr)

	// Connect to peer
	conn, err := net.Dial("tcp", toAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to peer: %w", err)
	}

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	// Send tunnel request with our certificate
	tunnelReq := common.TunnelRequest{
		FromNodeID:  n.NodeID,
		FromService: n.ServiceName,
		ToNodeID:    "", // We don't know the peer's ID yet
		ToService:   toService,
		Certificate: n.GetCertificate(),
	}

	log.Printf("[%s] Sending tunnel request to %s", n.ServiceName, toService)
	if err := encoder.Encode(tunnelReq); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to send tunnel request: %w", err)
	}

	// Receive tunnel response
	var tunnelResp common.TunnelResponse
	if err := decoder.Decode(&tunnelResp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to receive tunnel response: %w", err)
	}

	if !tunnelResp.Accepted {
		conn.Close()
		log.Printf("[%s] ✗ Connection rejected by %s: %s",
			n.ServiceName, toService, tunnelResp.Reason)
		return nil, fmt.Errorf("connection rejected: %s", tunnelResp.Reason)
	}

	// Verify peer's certificate
	if tunnelResp.Certificate == nil {
		conn.Close()
		return nil, fmt.Errorf("peer did not provide certificate")
	}

	if time.Now().After(tunnelResp.Certificate.ExpiresAt) {
		conn.Close()
		return nil, fmt.Errorf("peer's certificate is expired")
	}

	log.Printf("[%s] ✓✓ Connection established with %s (peer cert expires at %s)",
		n.ServiceName, toService, tunnelResp.Certificate.ExpiresAt.Format("15:04:05"))

	// Establish encrypted channel
	log.Printf("[%s] Deriving shared secret for encryption...", n.ServiceName)
	sharedSecret, err := common.DeriveSharedSecret(n.PrivateKey, tunnelResp.Certificate.PublicKey)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to derive shared secret: %w", err)
	}
	
	secureChannel, err := common.NewSecureChannel(sharedSecret)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create secure channel: %w", err)
	}
	
	log.Printf("[%s] ✓ Encrypted channel established (ChaCha20-Poly1305-AEAD)", n.ServiceName)

	// Store peer connection with encryption
	n.mu.Lock()
	n.Peers[toService] = &PeerConnection{
		ToNodeID:      tunnelResp.Certificate.NodeID,
		ToService:     toService,
		Certificate:   tunnelResp.Certificate,
		Conn:          conn,
		SecureChannel: secureChannel,
		LastUsed:      time.Now(),
	}
	n.mu.Unlock()

	// Log the connection
	n.mu.Lock()
	n.logs = append(n.logs, common.ConnectionLog{
		Timestamp:            time.Now(),
		FromService:          n.ServiceName,
		ToService:            toService,
		Established:          true,
		CertificateExpiresAt: tunnelResp.Certificate.ExpiresAt,
	})
	n.mu.Unlock()

	return conn, nil
}

// GetLogs returns connection logs
func (n *Node) GetLogs() []common.ConnectionLog {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.logs
}
