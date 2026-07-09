package servers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/example/nw-mapper/internal/models"
	"github.com/example/nw-mapper/internal/orchestration"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// HTTPServer handles HTTP and WebSocket connections
type HTTPServer struct {
	*http.Server
	router        *mux.Router
	upgrader      websocket.Upgrader
	analyzer      *orchestration.NetworkAnalyzer
	cache         map[string]*models.AnalysisResult
	cacheMu       sync.RWMutex
	wsConnections map[string]*websocket.Conn
	wsMu          sync.RWMutex
}

// AnalysisRequest represents the input for an analysis request
type AnalysisRequest struct {
	URL string `json:"url"`
}

// NewHTTPServer creates and configures a new HTTP server
func NewHTTPServer(addr string) *HTTPServer {
	hs := &HTTPServer{
		router:        mux.NewRouter(),
		upgrader:      websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		analyzer:      orchestration.NewNetworkAnalyzer(),
		cache:         make(map[string]*models.AnalysisResult),
		wsConnections: make(map[string]*websocket.Conn),
	}

	// Register routes and middleware
	hs.setupRoutes()

	// Create HTTP server
	hs.Server = &http.Server{
		Addr:         addr,
		Handler:      corsMiddleware(hs.router),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return hs
}

// setupRoutes configures all API routes
func (hs *HTTPServer) setupRoutes() {
	// Preflight requests
	hs.router.PathPrefix("/").Methods(http.MethodOptions).HandlerFunc(hs.handleOptions)

	// Health check
	hs.router.HandleFunc("/health", hs.handleHealth).Methods(http.MethodGet)

	// Analysis endpoints
	hs.router.HandleFunc("/api/analyze", hs.handleAnalyze).Methods(http.MethodPost)
	hs.router.HandleFunc("/ws/progress/{analysisID}", hs.handleWebSocket)

	// Results retrieval
	hs.router.HandleFunc("/api/results/{analysisID}", hs.handleGetResults).Methods(http.MethodGet)

	log.Println("Routes configured successfully")
}

// handleOptions returns a successful response for CORS preflight requests.
func (hs *HTTPServer) handleOptions(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// handleHealth returns a health check response
func (hs *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// handleAnalyze initiates a network analysis
func (hs *HTTPServer) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var req AnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// Generate analysis ID
	analysisID := fmt.Sprintf("analysis_%d", time.Now().UnixNano())

	// Send response with analysis ID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"analysis_id":  analysisID,
		"status":       "started",
		"progress_url": fmt.Sprintf("/ws/progress/%s", analysisID),
		"results_url":  fmt.Sprintf("/api/results/%s", analysisID),
	})

	// Start analysis in background
	go hs.performAnalysis(analysisID, req.URL)
}

// performAnalysis orchestrates the full analysis workflow
func (hs *HTTPServer) performAnalysis(analysisID, targetURL string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	log.Printf("Starting analysis %s for URL: %s", analysisID, targetURL)

	// Perform analysis
	result, err := hs.analyzer.AnalyzeURL(ctx, targetURL)
	if err != nil {
		log.Printf("Analysis %s failed: %v", analysisID, err)
		// Store error result
		result = &models.AnalysisResult{
			Nodes:     []*models.NetworkNode{},
			Edges:     []*models.NetworkEdge{},
			Table:     []*models.TableRow{},
			StartTime: time.Now(),
			EndTime:   time.Now(),
			Duration:  0,
			Metadata: map[string]interface{}{
				"error": err.Error(),
			},
		}
	}

	// Cache result
	hs.cacheMu.Lock()
	hs.cache[analysisID] = result
	hs.cacheMu.Unlock()

	// Notify connected WebSocket clients
	hs.broadcastCompletion(analysisID, result)

	log.Printf("Analysis %s completed with %d nodes", analysisID, len(result.Nodes))
}

// handleGetResults retrieves analysis results
func (hs *HTTPServer) handleGetResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	analysisID := vars["analysisID"]

	hs.cacheMu.RLock()
	result, ok := hs.cache[analysisID]
	hs.cacheMu.RUnlock()

	if !ok {
		http.Error(w, "Analysis not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleWebSocket handles WebSocket connections for real-time progress updates
func (hs *HTTPServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	analysisID := vars["analysisID"]

	conn, err := hs.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// Register connection
	hs.wsMu.Lock()
	hs.wsConnections[analysisID] = conn
	hs.wsMu.Unlock()

	// Listen to progress channel in goroutine
	go hs.listenToProgress(analysisID, conn)

	// Keep connection alive and wait for messages
	for {
		var msg interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("WebSocket read error for %s: %v", analysisID, err)
			break
		}
	}

	// Clean up
	hs.wsMu.Lock()
	delete(hs.wsConnections, analysisID)
	hs.wsMu.Unlock()
}

// listenToProgress reads from analyzer progress channel and sends to WebSocket
func (hs *HTTPServer) listenToProgress(analysisID string, conn *websocket.Conn) {
	progressChan := hs.analyzer.GetProgressChannel()

	for {
		select {
		case progress := <-progressChan:
			msg := map[string]interface{}{
				"analysis_id": analysisID,
				"stage":       progress,
				"timestamp":   time.Now().Unix(),
			}
			if err := hs.writeWebSocketJSON(conn, msg); err != nil {
				log.Printf("Failed to send progress: %v", err)
				return
			}
		case <-time.After(30 * time.Second):
			// Send keepalive
			if err := hs.writeWebSocketMessage(conn, websocket.PingMessage, []byte{}); err != nil {
				log.Printf("WebSocket keepalive failed for %s: %v", analysisID, err)
				return
			}
		}
	}
}

func (hs *HTTPServer) writeWebSocketJSON(conn *websocket.Conn, msg interface{}) error {
	hs.wsMu.Lock()
	defer hs.wsMu.Unlock()
	return conn.WriteJSON(msg)
}

func (hs *HTTPServer) writeWebSocketMessage(conn *websocket.Conn, messageType int, data []byte) error {
	hs.wsMu.Lock()
	defer hs.wsMu.Unlock()
	return conn.WriteMessage(messageType, data)
}

// broadcastCompletion sends completion message to WebSocket client
func (hs *HTTPServer) broadcastCompletion(analysisID string, result *models.AnalysisResult) {
	hs.wsMu.RLock()
	conn, ok := hs.wsConnections[analysisID]
	hs.wsMu.RUnlock()

	if !ok {
		return
	}

	// Send completion and result summary
	msg := map[string]interface{}{
		"analysis_id": analysisID,
		"status":      "complete",
		"nodes":       len(result.Nodes),
		"edges":       len(result.Edges),
		"rows":        len(result.Table),
		"duration":    result.Duration,
		"timestamp":   time.Now().Unix(),
	}

	if err := hs.writeWebSocketJSON(conn, msg); err != nil {
		log.Printf("Failed to send completion: %v", err)
	}
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, DELETE, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
