package common

import (
	"crypto/ed25519"
	"time"
)

// Certificate represents a short-lived, signed node certificate
type Certificate struct {
	NodeID        string        // Hash of node's public key (node identity)
	ServiceName   string        // e.g., "frontend", "backend", "database"
	PublicKey     ed25519.PublicKey // Node's public key
	IssuedAt      time.Time     // When the cert was issued
	ExpiresAt     time.Time     // When the cert expires
	ControllerSig []byte        // Controller's signature over the cert (for authenticity)
	Nonce         []byte        // Original challenge nonce that was signed
}

// CertificateRequest is sent by a node to the controller
type CertificateRequest struct {
	NodeID      string            // Unique node identifier
	ServiceName string            // Service this node represents
	PublicKey   ed25519.PublicKey // Node's public key for authentication
}

// ChallengeResponse contains a random challenge for the node to sign
type ChallengeResponse struct {
	Nonce    []byte // Random challenge
	ExpiresAt time.Time // Nonce expiry (typically 10 seconds)
}

// SignedChallenge is the node's response to the challenge
type SignedChallenge struct {
	Nonce     []byte // Original nonce
	Signature []byte // Node's signature of the nonce
}

// SystemLog represents any system event (auth, policy, cert, etc.)
type SystemLog struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"` // "info", "success", "error", "warning"
	Component string    `json:"component"` // "controller", "auth", "policy", "service"
	Event     string    `json:"event"`
	Details   string    `json:"details"`
	NodeID    string    `json:"nodeId,omitempty"`
	Service   string    `json:"service,omitempty"`
}

// CertificateResponse contains the issued certificate
type CertificateResponse struct {
	Certificate *Certificate
	Error       string // If non-empty, certificate issuance failed
}

// PeerInfo contains information about another node in the network
type PeerInfo struct {
	NodeID      string
	ServiceName string
	Address     string // IP:port for direct connection
	Certificate *Certificate
}

// TunnelRequest is sent when one node wants to establish a tunnel to another
type TunnelRequest struct {
	FromNodeID  string
	FromService string
	ToNodeID    string
	ToService   string
	Certificate *Certificate // The requesting node's current certificate
}

// TunnelResponse indicates acceptance or rejection of a tunnel
type TunnelResponse struct {
	Accepted    bool
	Reason      string
	Certificate *Certificate // The accepting node's certificate
}

// Message is the basic protocol message between nodes
type Message struct {
	Type    string      // "tunnel_request", "tunnel_response", "data", etc.
	Payload []byte      // Serialized message data
	Sender  string      // NodeID of sender
	Receiver string      // NodeID of receiver
}

// AuthLog records authentication events
type AuthLog struct {
	Timestamp   time.Time
	NodeID      string
	ServiceName string
	Action      string // "requested", "challenged", "signed", "verified", "issued", "denied"
	Reason      string
	Success     bool
}

// PolicyLog records authorization decisions
type PolicyLog struct {
	Timestamp   time.Time
	FromService string
	ToService   string
	Allowed     bool
	Reason      string
}

// ConnectionLog records peer connections
type ConnectionLog struct {
	Timestamp       time.Time
	FromService     string
	ToService       string
	Established     bool
	Reason          string
	CertificateExpiresAt time.Time
}
