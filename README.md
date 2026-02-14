# Zero-Trust Overlay VPN

A **zero-trust, identity-based overlay VPN** for secure service-to-service communication in distributed systems. This is **NOT a consumer VPN** – it's an **internal networking system** built on cryptographic identity and explicit authorization.

## 🎯 Overview

This project demonstrates how to build a **zero-trust network** where:
- Each service has a unique cryptographic identity (Ed25519 keypair)
- Authentication is based on asymmetric crypto, not passwords
- Every service must be explicitly authorized to communicate with others
- Certificates are short-lived and require continuous renewal
- No central controller is in the data path

## 🏗 Architecture

### Three Main Components

```
┌─────────────────────────────────────────────────────────────┐
│ CONTROLLER (Auth + Policy Server)                           │
│  • Authenticates nodes via challenge-response               │
│  • Issues short-lived certificates                          │
│  • Manages authorization policies                           │
│  • Verifies all certificates                                │
└─────────────────────────────────────────────────────────────┘
         ▲                              ▲
         │ Auth                         │ Auth
         │ (Challenge-Response)         │ (Challenge-Response)
         │                              │
    ┌────┴──────┐                  ┌────┴──────┐
    │   NODE A   │                 │   NODE B   │
    │(frontend)  │                 │(backend)   │
    │            │◄───────────────►│            │
    │ Port 5001  │   Encrypted     │ Port 5002  │
    │            │   Tunnel        │            │
    └────────────┘  (mTLS-like)    └────────────┘
```

### Project Structure

```
zero-trust-vpn/
├── common/
│   ├── types.go        # Shared data structures
│   └── crypto.go       # Ed25519 utilities
├── controller/
│   ├── main.go         # Controller server
│   ├── auth.go         # Authentication logic
│   └── policy.go       # Authorization policy engine
├── node/
│   ├── main.go         # Node agent entry point
│   └── tunnel.go       # Peer-to-peer tunneling
├── demo.sh             # Runnable demo script
├── go.mod              # Go module
└── README.md           # This file
```

## 🔐 Security Model

### Identity: No Passwords, Only Asymmetric Keys

Each node has:
- **Public Key**: Ed25519, shared with controller (not secret)
- **Private Key**: Ed25519, stored locally (never shared)
- **Node ID**: SHA256 hash of public key = unique identity

**Key principle**: Node identity is cryptographically derived from its public key. No centralized user database or passwords needed.

```
┌──────────────────────────────────────┐
│ Node Generates Keypair               │
│  private_key ────┐                   │
│  public_key      │                   │
│                  ├─► NodeID = SHA256(public_key)
│  (never shared)  │                   │
│                  │                   │
│  (shared with    │                   │
│   controller)    │                   │
└──────────────────────────────────────┘
```

## 🔑 Authentication Flow (Challenge-Response)

### Why Challenge-Response?

Instead of passwords, we use asymmetric crypto to prove the node has the private key:

```
1. Node connects to Controller
   Node: "I'm node X, here's my public key"
   
2. Controller responds with random challenge
   Controller: "Sign this random nonce with your private key"
   Challenge: 0x5a3f2d8b1e4c7f9a...
   
3. Node signs the challenge
   Node: "Here's the nonce signed with my private key"
   Signature: 0x2f8c5a1d...
   
4. Controller verifies signature
   Controller: Verify(publicKey, nonce, signature) ✓
   If valid: "Here's your short-lived certificate"
   
5. Node receives Certificate
   Certificate {
     NodeID: "abc123...",
     ServiceName: "backend",
     ExpiresAt: "2024-01-29T15:32:00Z",
     ControllerSig: "..." // Signed by controller
   }
```

**Why this is secure:**
- Only the node with the private key can sign the nonce
- No password transmitted
- Replay attacks prevented (nonce is random + time-limited)
- Asymmetric crypto proves possession of private key

## 📜 Authorization (Zero-Trust Policy)

Even authenticated nodes must pass authorization checks:

```
┌─────────────────────────────────────┐
│ Authorization Policy (Whitelist)     │
├─────────────────────────────────────┤
│ frontend → backend      ✓ ALLOWED    │
│ backend → database      ✓ ALLOWED    │
│ frontend → database     ✗ BLOCKED    │
└─────────────────────────────────────┘
```

**Zero-trust principle**: Default deny, explicit allow.

- Each service-to-service communication requires explicit policy rule
- Even authenticated services are subject to policy
- Policies can be updated by controller administrator

## 🔁 Mutual Authentication (mTLS-like)

When Node A connects to Node B:

```
Node A connects to Node B
    ├─ Node A sends its certificate
    ├─ Node B receives and verifies:
    │   ├─ Certificate not expired
    │   ├─ Controller signature is valid
    │   ├─ Check authorization policy: Is A allowed to reach B?
    │   └─ If all checks pass: accept connection
    └─ Node B sends its certificate back
       └─ Node A verifies (same checks)
          └─ If valid: tunnel is established
```

**Certificate Verification Checklist:**
1. ✓ Certificate not expired
2. ✓ Controller's signature is valid
3. ✓ Service-to-service policy allows communication
4. ✓ Both directions verified (mutual auth)

## ⏱ Certificate Expiry & Re-Authentication

Certificates are short-lived (2 minutes in this demo):

```
Timeline:
─────────────────────────────────────────────────
0:00  Certificate issued, valid until 2:00
1:30  Node monitors expiry, logs warning
2:00  ⚠️  Certificate EXPIRED
2:01  Node automatically re-authenticates
2:05  New certificate issued, valid until 4:05
```

**Benefits:**
- Reduces impact of compromised keys
- Limits validity window of stolen credentials
- Forces continuous trust verification
- Enables dynamic policy changes

## 🔐 Data Plane (Encrypted Tunnels)

Once authentication and authorization succeed:

1. **Tunnel Established**: Peer-to-peer connection between nodes
2. **Encryption**: In this demo, TCP + plaintext (demo), but use TLS/Noise in production
3. **No Controller Relay**: Controller not in data path
   - Controller only handles auth
   - Data flows directly between peers
   - Scalable architecture (controller not bottleneck)

## 📊 How This Differs from WireGuard

| Aspect | WireGuard | Zero-Trust VPN |
|--------|-----------|--------------|
| **Purpose** | Consumer VPN (internet privacy) | Internal service mesh |
| **Trust Model** | All peers trusted | Zero-trust (verify each connection) |
| **Identity** | IP address + key file | Cryptographic identity + short-lived certs |
| **Certificate Renewal** | Manual key rotation | Automatic, short-lived (2 min) |
| **Authorization** | Implicit (all peers can talk) | Explicit per-service policies |
| **Controller** | Peer-to-peer (no controller) | Central controller for auth/policy |
| **Use Case** | VPN tunneling | Service-to-service communication |

**Analogy:**
- **WireGuard**: "Let me securely connect to remote networks"
- **Zero-Trust VPN**: "Services must prove identity and have explicit permission to talk"

## 🧪 Demo: 3 Services

Run the complete demo:

```bash
# Make demo script executable
chmod +x demo.sh

# Run demo (starts controller + 3 services)
./demo.sh
```

### What the Demo Shows

The demo has three services:
- **frontend** (port 5001)
- **backend** (port 5002)
- **database** (port 5003)

With policies:
- ✅ frontend → backend (allowed)
- ✅ backend → database (allowed)
- ❌ frontend → database (blocked)

### Expected Output

```
✓ SUCCESS: frontend can reach backend
  (Both authenticated, policy allows)

✓ SUCCESS: backend can reach database
  (Both authenticated, policy allows)

✓ SUCCESS: frontend was correctly BLOCKED from reaching database
  (Both authenticated, but policy denies)
```

### Manual Testing

Start controller:
```bash
cd controller && go run main.go auth.go policy.go -port 9001
```

In terminal 2 (backend service):
```bash
cd node && go run main.go tunnel.go -service backend -port 5002 -action demo
```

In terminal 3 (frontend service):
```bash
cd node && go run main.go tunnel.go -service frontend -port 5001 \
  -action connect -target backend -target-addr localhost:5002
```

Expected log:
```
[frontend] Connecting to backend at localhost:5002...
[frontend] ✓✓ Connection established with backend
```

## 🛠 Implementation Details

### Key Components

**common/crypto.go:**
- `GenerateKeypair()`: Create Ed25519 keypair
- `ComputeNodeID()`: Generate node ID (SHA256 hash of public key)
- `GenerateChallenge()`: Create random nonce
- `Sign()`: Sign data with private key
- `Verify()`: Verify signature with public key
- `VerifyCertificateSignature()`: Verify controller's signature on certificate

**controller/auth.go:**
- `AuthServer`: Main authentication server
- Challenge-response implementation
- Certificate issuance with controller signature
- Node registration tracking

**controller/policy.go:**
- `PolicyEngine`: Authorization policy management
- Default policy rules (frontend→backend, backend→database)
- Policy verification for connections

**node/tunnel.go:**
- `Node`: Service agent
- Authentication with controller
- Peer-to-peer tunnel establishment
- Mutual certificate verification
- Connection authorization check
- Certificate expiry monitoring

## 🚀 Building & Running

### Prerequisites
- Go 1.21 or later
- macOS, Linux, or Windows with bash

### Build
```bash
cd controller && go build -o controller-app .
cd ../node && go build -o node-app .
```

### Run Controller
```bash
./controller/controller-app -port 9001
```

### Run Service
```bash
./node/node-app \
  -service backend \
  -port 5002 \
  -controller localhost:9001 \
  -action demo
```

### Run Full Demo
```bash
bash demo.sh
```

## 📝 Code Comments

All code is heavily commented explaining:
- Authentication flow
- Certificate structures
- Policy logic
- Tunnel establishment
- Error handling

## 🎓 Key Learnings

This implementation teaches:

1. **Asymmetric Cryptography**: Ed25519 for authentication
2. **Challenge-Response**: Proof of private key possession
3. **Zero-Trust Architecture**: Default deny, explicit authorize
4. **Certificate Management**: Short-lived certs, automatic renewal
5. **Service Mesh**: Per-service identity and policy
6. **Mutual TLS Concepts**: Certificate exchange and verification
7. **Access Control**: Authorization layers beyond authentication

## ⚠️ Academic Demo Constraints

This is an educational implementation, not production-grade:

- **No encryption in data plane** (demo uses plaintext TCP; use TLS/Noise in production)
- **No persistence** (certs stored in memory; use database in production)
- **Simplified serialization** (real implementation would use protobuf/gRPC)
- **No distributed controller** (single point of failure in demo)
- **Certificate lifetime hardcoded** (2 minutes; make configurable in production)
- **Basic policy engine** (hardcoded rules; use database in production)

## 🔮 Production Enhancements

To make this production-ready:

1. **Encrypt data path**: TLS 1.3 or Noise protocol
2. **Persistent storage**: PostgreSQL for certs and policies
3. **High availability**: Multiple controller instances with consensus
4. **gRPC**: Replace JSON encoding with Protocol Buffers
5. **Distributed tracing**: OpenTelemetry integration
6. **Audit logging**: Tamper-proof audit trail
7. **Key rotation**: Automated key management (HashiCorp Vault)
8. **Performance**: Connection pooling, certificate caching
9. **Observability**: Prometheus metrics, structured logging
10. **Policy language**: Rego or Cedars for expressive policies

## 📚 Further Reading

- [mTLS Explained](https://www.cloudflare.com/learning/access-management/what-is-mutual-tls-mtls/)
- [Ed25519 Cryptography](https://ed25519.cr.yp.to/)
- [Zero Trust Security Model](https://www.nist.gov/publications/zero-trust-architecture)
- [Service Mesh Patterns](https://www.nginx.com/blog/what-is-a-service-mesh/)
- [Go Cryptography](https://golang.org/pkg/crypto/)

## 📄 License

This is an educational implementation. Feel free to use it for learning purposes.

---

**Built with Go | Zero-Trust Networking | Identity-Based Access Control**
