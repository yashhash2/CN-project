package main

import (
	"fmt"
	"log"
	"sync"
	"time"
	"zero-trust-vpn/common"
)

// PolicyEngine manages zero-trust authorization policies
type PolicyEngine struct {
	policies map[string]map[string]bool // policies[fromService][toService] = allowed
	logs     []common.PolicyLog
	mu       sync.RWMutex
	authServer *AuthServer // reference to auth server for system logging
}

// NewPolicyEngine creates a new policy engine with default policies
func NewPolicyEngine(authServer *AuthServer) *PolicyEngine {
	pe := &PolicyEngine{
		policies: make(map[string]map[string]bool),
		logs:     []common.PolicyLog{},
		authServer: authServer,
	}

	// Initialize default policies
	pe.AddPolicy("bob", "alice", false)
	pe.AddPolicy("backend", "database", true)
	pe.AddPolicy("frontend", "database", false) // Blocked! frontend cannot reach database directly

	log.Printf("[POLICY] Initialized authorization policies")
	log.Printf("[POLICY]   ✓ frontend → backend")
	log.Printf("[POLICY]   ✓ backend → database")
	log.Printf("[POLICY]   ✗ frontend → database (blocked)")
	
	if authServer != nil {
		authServer.addSystemLog("info", "policy", "Policy Engine Initialized", "Default policies loaded")
	}

	return pe
}

// AddPolicy sets a policy rule
func (pe *PolicyEngine) AddPolicy(from, to string, allowed bool) {
	pe.mu.Lock()
	defer pe.mu.Unlock()

	if pe.policies[from] == nil {
		pe.policies[from] = make(map[string]bool)
	}

	pe.policies[from][to] = allowed
	
	symbol := "✓"
	action := "allowed"
	if !allowed {
		symbol = "✗"
		action = "denied"
	}
	log.Printf("[POLICY] Added policy: [%s] %s → %s", symbol, from, to)
	
	if pe.authServer != nil {
		pe.authServer.addSystemLog("info", "policy", "Policy Added", fmt.Sprintf("%s → %s: %s", from, to, action))
	}
}

// IsAllowed checks if communication is allowed between two services
func (pe *PolicyEngine) IsAllowed(fromService, toService string) bool {
	pe.mu.RLock()
	defer pe.mu.RUnlock()

	allowed, exists := pe.policies[fromService][toService]
	if !exists {
		// Default deny: if no explicit policy, deny
		return false
	}

	reason := "allowed"
	if !allowed {
		reason = "policy denies"
	}

	pe.logs = append(pe.logs, common.PolicyLog{
		Timestamp:   time.Now(),
		FromService: fromService,
		ToService:   toService,
		Allowed:     allowed,
		Reason:      reason,
	})

	return allowed
}

// GetPolicies returns all policies
func (pe *PolicyEngine) GetPolicies() map[string]map[string]bool {
	pe.mu.RLock()
	defer pe.mu.RUnlock()
	// Create a copy to avoid race conditions
	copy := make(map[string]map[string]bool)
	for from, destinations := range pe.policies {
		copy[from] = make(map[string]bool)
		for to, allowed := range destinations {
			copy[from][to] = allowed
		}
	}
	return copy
}

// RemovePolicy removes a policy rule
func (pe *PolicyEngine) RemovePolicy(from, to string) {
	pe.mu.Lock()
	defer pe.mu.Unlock()

	if pe.policies[from] != nil {
		delete(pe.policies[from], to)
		if len(pe.policies[from]) == 0 {
			delete(pe.policies, from)
		}
	}
	log.Printf("[POLICY] Removed policy: %s → %s", from, to)
	
	if pe.authServer != nil {
		pe.authServer.addSystemLog("warning", "policy", "Policy Removed", fmt.Sprintf("%s → %s removed", from, to))
	}
}

// GetLogs returns all policy logs
func (pe *PolicyEngine) GetLogs() []common.PolicyLog {
	pe.mu.RLock()
	defer pe.mu.RUnlock()
	return pe.logs
}

// PrintPolicy prints the current policy
func (pe *PolicyEngine) PrintPolicy() {
	pe.mu.RLock()
	defer pe.mu.RUnlock()

	fmt.Println("\n=== Authorization Policy ===")
	for from, destinations := range pe.policies {
		for to, allowed := range destinations {
			symbol := "✓"
			if !allowed {
				symbol = "✗"
			}
			fmt.Printf("  [%s] %s → %s\n", symbol, from, to)
		}
	}
	fmt.Println()
}
