package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
	"zero-trust-vpn/common"
	"zero-trust-vpn/pkg/node"

	"github.com/gorilla/websocket"
)

// Service represents a running VPN service
type Service struct {
	Name         string    `json:"name"`
	Port         int       `json:"port"`
	NodeID       string    `json:"nodeId"`
	Status       string    `json:"status"`
	CertExpiry   time.Time `json:"certExpiry,omitempty"`
	Node         *node.Node `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Message represents a message sent between services
type Message struct {
	ID          string    `json:"id"`
	From        string    `json:"from"`
	To          string    `json:"to"`
	Content     string    `json:"content"`
	SentAt      time.Time `json:"sentAt"`
	Status      string    `json:"status"` // "sent", "delivered", "failed"
	Error       string    `json:"error,omitempty"`
}

// LogEntry represents a system log
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"` // "info", "success", "error", "warning"
	Service   string    `json:"service"`
	Event     string    `json:"event"`
	Details   string    `json:"details"`
}

// APIServer manages the web interface for the VPN system
type APIServer struct {
	port               int
	controllerAddr     string
	controllerHTTPAddr string
	services           map[string]*Service
	messages           []Message
	logs               []LogEntry
	mu                 sync.RWMutex
	nextPort           int
	wsClients          map[*websocket.Conn]bool
	wsClientsmu        sync.RWMutex
	upgrader           websocket.Upgrader
}

// NewAPIServer creates a new API server
func NewAPIServer(port int, controllerAddr, controllerHTTPAddr string) *APIServer {
	return &APIServer{
		port:               port,
		controllerAddr:     controllerAddr,
		controllerHTTPAddr: controllerHTTPAddr,
		services:           make(map[string]*Service),
		messages:           []Message{},
		logs:               []LogEntry{},
		nextPort:           6000,
		wsClients:          make(map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for demo
			},
		},
	}
}

// Start begins the API server
func (api *APIServer) Start() error {
	// Setup routes
	http.HandleFunc("/api/services", api.handleServices)
	http.HandleFunc("/api/services/create", api.handleCreateService)
	http.HandleFunc("/api/services/delete", api.handleDeleteService)
	http.HandleFunc("/api/messages/send", api.handleSendMessage)
	http.HandleFunc("/api/messages", api.handleGetMessages)
	http.HandleFunc("/api/logs", api.handleGetLogs)
	http.HandleFunc("/api/ws", api.handleWebSocket)
	http.HandleFunc("/api/policies", api.handleGetPolicies)
	http.HandleFunc("/api/policies/add", api.handleAddPolicy)
	http.HandleFunc("/api/policies/remove", api.handleRemovePolicy)
	
	// Serve static files (React build)
	http.Handle("/", http.FileServer(http.Dir("./frontend/build")))

	api.addLog("info", "system", "API Server Started", fmt.Sprintf("Listening on port %d", api.port))
	
	log.Printf("[API] Server started on port %d", api.port)
	return http.ListenAndServe(fmt.Sprintf(":%d", api.port), nil)
}

// handleServices returns all services
func (api *APIServer) handleServices(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	api.mu.RLock()
	servicesList := make([]*Service, 0, len(api.services))
	for _, svc := range api.services {
		servicesList = append(servicesList, svc)
	}
	api.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"services": servicesList,
	})
}

// handleCreateService creates a new service
func (api *APIServer) handleCreateService(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Check if service already exists
	api.mu.RLock()
	if _, exists := api.services[req.Name]; exists {
		api.mu.RUnlock()
		http.Error(w, "Service already exists", http.StatusConflict)
		return
	}
	api.mu.RUnlock()

	// Create node
	port := api.nextPort
	api.nextPort++

	n, err := node.NewNode(req.Name, api.controllerAddr, port)
	if err != nil {
		api.addLog("error", req.Name, "Service Creation Failed", err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Start node
	if err := n.Start(); err != nil {
		api.addLog("error", req.Name, "Service Start Failed", err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Authenticate with controller
	if err := n.Authenticate(); err != nil {
		api.addLog("error", req.Name, "Authentication Failed", err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	cert := n.GetCertificate()
	service := &Service{
		Name:       req.Name,
		Port:       port,
		NodeID:     n.NodeID,
		Status:     "running",
		CertExpiry: cert.ExpiresAt,
		Node:       n,
		CreatedAt:  time.Now(),
	}

	api.mu.Lock()
	api.services[req.Name] = service
	api.mu.Unlock()

	api.addLog("success", req.Name, "Service Created", fmt.Sprintf("Port: %d, NodeID: %s", port, n.NodeID[:8]))
	api.addLog("info", req.Name, "Crypto Ready", "Ed25519 keys + ChaCha20-Poly1305 AEAD encryption enabled")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(service)
}

// handleDeleteService deletes a service
func (api *APIServer) handleDeleteService(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	api.mu.Lock()
	delete(api.services, req.Name)
	api.mu.Unlock()

	api.addLog("info", req.Name, "Service Deleted", "Service removed from system")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleSendMessage sends a message from one service to another
func (api *APIServer) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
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
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	api.mu.RLock()
	fromService, fromExists := api.services[req.From]
	toService, toExists := api.services[req.To]
	api.mu.RUnlock()

	if !fromExists {
		http.Error(w, "Source service not found", http.StatusNotFound)
		return
	}

	if !toExists {
		http.Error(w, "Destination service not found", http.StatusNotFound)
		return
	}

	msgID := fmt.Sprintf("%d", time.Now().UnixNano())
	message := Message{
		ID:      msgID,
		From:    req.From,
		To:      req.To,
		Content: req.Content,
		SentAt:  time.Now(),
		Status:  "sending",
	}

	// Try to connect and send message
	targetAddr := fmt.Sprintf("localhost:%d", toService.Port)
	
	api.addLog("info", req.From, "Sending Message", fmt.Sprintf("To: %s, Content: %s", req.To, req.Content))

	go func() {
		conn, err := fromService.Node.ConnectToPeer(req.To, targetAddr)
		if err != nil {
			message.Status = "failed"
			message.Error = err.Error()
			api.mu.Lock()
			api.messages = append(api.messages, message)
			api.mu.Unlock()
			api.addLog("error", req.From, "Message Failed", fmt.Sprintf("To %s: %s", req.To, err.Error()))
			return
		}
		defer conn.Close()

		// Get the secure channel from peer connection
		api.mu.RLock()
		peerConn := fromService.Node.Peers[req.To]
		api.mu.RUnlock()
		
		if peerConn == nil || peerConn.SecureChannel == nil {
			message.Status = "failed"
			message.Error = "No secure channel established"
			api.mu.Lock()
			api.messages = append(api.messages, message)
			api.mu.Unlock()
			api.addLog("error", req.From, "Message Failed", "No secure channel")
			return
		}
		
		// Encrypt message
		api.addLog("info", req.From, "Encrypting", fmt.Sprintf("Using ChaCha20-Poly1305 AEAD for message to %s", req.To))
		encrypted, err := peerConn.SecureChannel.Encrypt([]byte(req.Content))
		if err != nil {
			message.Status = "failed"
			message.Error = err.Error()
			api.mu.Lock()
			api.messages = append(api.messages, message)
			api.mu.Unlock()
			api.addLog("error", req.From, "Encryption Failed", err.Error())
			return
		}
		
		api.addLog("success", req.From, "Message Encrypted", fmt.Sprintf("%d bytes ciphertext", len(encrypted)))
		
		// Send encrypted message
		if _, err := conn.Write(encrypted); err != nil {
			message.Status = "failed"
			message.Error = err.Error()
			api.mu.Lock()
			api.messages = append(api.messages, message)
			api.mu.Unlock()
			api.addLog("error", req.From, "Message Failed", fmt.Sprintf("To %s: %s", req.To, err.Error()))
			return
		}

		message.Status = "delivered"
		api.mu.Lock()
		api.messages = append(api.messages, message)
		api.mu.Unlock()
		api.addLog("success", req.From, "Message Delivered", fmt.Sprintf("To: %s (encrypted)", req.To))
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}

// handleGetMessages returns all messages
func (api *APIServer) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	api.mu.RLock()
	msgs := make([]Message, len(api.messages))
	copy(msgs, api.messages)
	api.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"messages": msgs,
	})
}

// handleGetLogs returns all logs (API logs + controller system logs)
func (api *APIServer) handleGetLogs(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	api.mu.RLock()
	logsCopy := make([]LogEntry, len(api.logs))
	copy(logsCopy, api.logs)
	api.mu.RUnlock()

	// Fetch system logs from controller
	systemLogs := api.fetchSystemLogs()
	
	// Convert system logs to LogEntry format and merge
	allLogs := append(logsCopy, systemLogs...)
	
	// Sort logs by timestamp (newest first)
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i].Timestamp.After(allLogs[j].Timestamp)
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"logs": allLogs,
	})
}

// fetchSystemLogs fetches logs from the controller
func (api *APIServer) fetchSystemLogs() []LogEntry {
	resp, err := http.Get("http://" + api.controllerHTTPAddr + "/api/system-logs")
	if err != nil {
		log.Printf("[API] Failed to fetch system logs: %v", err)
		return []LogEntry{}
	}
	defer resp.Body.Close()

	var result struct {
		Logs []common.SystemLog `json:"logs"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[API] Failed to decode system logs: %v", err)
		return []LogEntry{}
	}

	// Convert SystemLog to LogEntry
	var entries []LogEntry
	for _, slog := range result.Logs {
		entries = append(entries, LogEntry{
			Timestamp: slog.Timestamp,
			Level:     slog.Level,
			Service:   slog.Component,
			Event:     slog.Event,
			Details:   slog.Details,
		})
	}
	
	return entries
}

// handleWebSocket handles WebSocket connections for live logs
func (api *APIServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := api.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[API] WebSocket upgrade failed: %v", err)
		return
	}

	api.wsClientsmu.Lock()
	api.wsClients[conn] = true
	api.wsClientsmu.Unlock()

	log.Printf("[API] WebSocket client connected")

	// Keep connection alive
	go func() {
		defer func() {
			api.wsClientsmu.Lock()
			delete(api.wsClients, conn)
			api.wsClientsmu.Unlock()
			conn.Close()
		}()

		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

// handleGetPolicies proxies policy requests to the controller
func (api *APIServer) handleGetPolicies(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	resp, err := http.Get(fmt.Sprintf("http://%s/api/policies", api.controllerHTTPAddr))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	
	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(data)
}

// handleAddPolicy proxies add policy request to the controller
func (api *APIServer) handleAddPolicy(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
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

	body, _ := json.Marshal(req)
	resp, err := http.Post(
		fmt.Sprintf("http://%s/api/policies/add", api.controllerHTTPAddr),
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	symbol := "✓"
	if !req.Allowed {
		symbol = "✗"
	}
	api.addLog("info", "system", "Policy Added", fmt.Sprintf("[%s] %s → %s", symbol, req.From, req.To))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleRemovePolicy proxies remove policy request to the controller
func (api *APIServer) handleRemovePolicy(w http.ResponseWriter, r *http.Request) {
	api.enableCORS(w)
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

	body, _ := json.Marshal(req)
	resp, err := http.Post(
		fmt.Sprintf("http://%s/api/policies/remove", api.controllerHTTPAddr),
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	api.addLog("info", "system", "Policy Removed", fmt.Sprintf("%s → %s", req.From, req.To))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// addLog adds a log entry and broadcasts to WebSocket clients
func (api *APIServer) addLog(level, service, event, details string) {
	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Service:   service,
		Event:     event,
		Details:   details,
	}

	api.mu.Lock()
	api.logs = append(api.logs, entry)
	// Keep only last 500 logs
	if len(api.logs) > 500 {
		api.logs = api.logs[len(api.logs)-500:]
	}
	api.mu.Unlock()

	// Broadcast to WebSocket clients
	api.wsClientsmu.RLock()
	defer api.wsClientsmu.RUnlock()

	for client := range api.wsClients {
		err := client.WriteJSON(entry)
		if err != nil {
			client.Close()
			delete(api.wsClients, client)
		}
	}

	log.Printf("[%s] [%s] %s: %s", level, service, event, details)
}

// enableCORS enables CORS for the API
func (api *APIServer) enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func main() {
	controllerAddr := "localhost:9001"
	controllerHTTPAddr := "localhost:9002"
	apiPort := 8080

	log.Printf("Starting Zero-Trust VPN Web Interface...")
	log.Printf("Make sure the controller is running on %s", controllerAddr)
	
	api := NewAPIServer(apiPort, controllerAddr, controllerHTTPAddr)
	
	log.Printf("Web interface will be available at http://localhost:%d", apiPort)
	
	if err := api.Start(); err != nil {
		log.Fatalf("API server failed: %v", err)
	}
}
