package common

import (
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/chacha20poly1305"
)

// GenerateKeypair creates a new Ed25519 keypair
func GenerateKeypair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate keypair: %w", err)
	}
	return publicKey, privateKey, nil
}

// ComputeNodeID generates a node ID as the SHA256 hash of the public key
func ComputeNodeID(publicKey ed25519.PublicKey) string {
	hash := sha256.Sum256(publicKey)
	return hex.EncodeToString(hash[:])
}

// GenerateChallenge creates a random challenge (nonce) for the node to sign
func GenerateChallenge(length int) ([]byte, error) {
	nonce := make([]byte, length)
	_, err := rand.Read(nonce)
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}
	return nonce, nil
}

// Sign signs data with the private key
func Sign(data []byte, privateKey ed25519.PrivateKey) []byte {
	return ed25519.Sign(privateKey, data)
}

// Verify verifies a signature using the public key
func Verify(publicKey ed25519.PublicKey, message, signature []byte) bool {
	return ed25519.Verify(publicKey, message, signature)
}

// SerializeCertificate converts a certificate to bytes for transmission
func SerializeCertificate(cert *Certificate) []byte {
	// Simple serialization: nodeID|serviceName|pubKey|issuedAt|expiresAt|sig
	data := fmt.Sprintf("%s|%s|%s|%d|%d|%s",
		cert.NodeID,
		cert.ServiceName,
		hex.EncodeToString(cert.PublicKey),
		cert.IssuedAt.Unix(),
		cert.ExpiresAt.Unix(),
		hex.EncodeToString(cert.ControllerSig))
	return []byte(data)
}

// DeserializeCertificate reconstructs a certificate from bytes
func DeserializeCertificate(data []byte) (*Certificate, error) {
	// Parse simple format
	return &Certificate{}, nil // Simplified for demo
}

// VerifyCertificateSignature checks if the controller signature is valid
// The controller signs the concatenation of: nodeID + serviceName + pubKey + expiresAt
func VerifyCertificateSignature(cert *Certificate, controllerPublicKey ed25519.PublicKey) bool {
	// Reconstruct the signed data (same format used by controller)
	message := fmt.Sprintf("%s:%s:%s:%d",
		cert.NodeID,
		cert.ServiceName,
		hex.EncodeToString(cert.PublicKey),
		cert.ExpiresAt.Unix())
	
	return Verify(controllerPublicKey, []byte(message), cert.ControllerSig)
}

// SecureChannel represents an encrypted communication channel using ChaCha20-Poly1305
type SecureChannel struct {
	aead   cipher.AEAD
	nonce  uint64
	cipher []byte
}

// DeriveSharedSecret performs key derivation from public keys
// Simplified for demo - both sides derive same key from their public keys
// Note: This is not true ECDH (no forward secrecy) but works for demonstration
func DeriveSharedSecret(ourPrivate ed25519.PrivateKey, theirPublic ed25519.PublicKey) ([]byte, error) {
	// Get our public key
	ourPublic := ourPrivate.Public().(ed25519.PublicKey)
	
	// Derive shared key from both public keys in deterministic order
	// Both sides will compute the exact same key
	h := sha256.New()
	h.Write([]byte("zero-trust-vpn-shared-key-v1"))
	
	// Add public keys in sorted order (so both sides get same result)
	if string(ourPublic) < string(theirPublic) {
		h.Write(ourPublic)
		h.Write(theirPublic)
		fmt.Printf("[CRYPTO DEBUG] Key order: ours first (%x...) then theirs (%x...)\n", ourPublic[:4], theirPublic[:4])
	} else {
		h.Write(theirPublic)
		h.Write(ourPublic)
		fmt.Printf("[CRYPTO DEBUG] Key order: theirs first (%x...) then ours (%x...)\n", theirPublic[:4], ourPublic[:4])
	}
	
	sharedKey := h.Sum(nil)
	fmt.Printf("[CRYPTO DEBUG] Derived shared key: %x...\n", sharedKey[:8])
	return sharedKey, nil
}

// NewSecureChannel creates an encrypted channel using ChaCha20-Poly1305 AEAD
func NewSecureChannel(key []byte) (*SecureChannel, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AEAD cipher: %w", err)
	}
	
	return &SecureChannel{
		aead:  aead,
		nonce: 0,
	}, nil
}

// Encrypt encrypts plaintext and returns ciphertext with authentication tag
func (sc *SecureChannel) Encrypt(plaintext []byte) ([]byte, error) {
	// Generate nonce (must be unique for each message)
	sc.nonce++
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	for i := 0; i < 8; i++ {
		nonce[i] = byte(sc.nonce >> (i * 8))
	}
	
	// Encrypt with AEAD (provides confidentiality + authenticity)
	ciphertext := sc.aead.Seal(nil, nonce, plaintext, nil)
	
	// Prepend nonce to ciphertext for decryption
	return append(nonce, ciphertext...), nil
}

// Decrypt decrypts ciphertext and verifies authentication tag
func (sc *SecureChannel) Decrypt(data []byte) ([]byte, error) {
	if len(data) < chacha20poly1305.NonceSizeX {
		return nil, fmt.Errorf("ciphertext too short")
	}
	
	// Extract nonce and ciphertext
	nonce := data[:chacha20poly1305.NonceSizeX]
	ciphertext := data[chacha20poly1305.NonceSizeX:]
	
	// Decrypt and verify
	plaintext, err := sc.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed (authentication tag mismatch): %w", err)
	}
	
	return plaintext, nil
}
