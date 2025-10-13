package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/daemon"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gorilla/websocket"
)

// Server holds all the dependencies for our API.
type Server struct {
	daemon       *daemon.Server
	router       *chi.Mux
	wsUpgrader   websocket.Upgrader
	clients      map[*websocket.Conn]bool
	statsClients map[*websocket.Conn]bool
	mu           sync.Mutex
	statsMu      sync.Mutex
}
type Broadcaster interface {
	BroadcastProgress()
}

func (s *Server) SetDaemon(d *daemon.Server) {
	s.daemon = d
}

// NewServer creates and configures a new API server.
func NewServer(d *daemon.Server) *Server {
	s := &Server{
		daemon:       d,
		router:       chi.NewRouter(),
		clients:      make(map[*websocket.Conn]bool),
		statsClients: make(map[*websocket.Conn]bool),
		wsUpgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
	s.router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	s.setupRoutes()

	go s.startStatsBroadcaster()

	return s
}

// Router returns the configured chi router.
func (s *Server) Router() *chi.Mux {
	return s.router
}

// setupRoutes defines all the API endpoints.
func (s *Server) setupRoutes() {
	s.router.Get("/torrents", s.handleListTorrents)
	s.router.Get("/torrents/recent", s.handleRecentTorrent)
	s.router.Get("/stats", s.handleGetStats)
	s.router.Post("/torrents/add", s.handleAddTorrent)
	s.router.Post("/torrents/{infoHash}/pause", s.handlePauseTorrent)
	s.router.Post("/torrents/{infoHash}/resume", s.handleResumeTorrent)
	s.router.Delete("/torrents/{infoHash}", s.handleRemoveTorrent)
	s.router.Post("/settings/download-path", s.handleSetDownloadPath)
	s.router.Get("/settings/download-path", s.handleGetDownloadPath)
	s.router.Get("/quick-stats", s.handleGetQuickStats)
	s.router.Post("/history/clear", s.handleClearHistory)
	s.router.Post("/settings/reset", s.handleResetSettings)
	s.router.Get("/settings/dht", s.handleGetDHTEnabled)
	s.router.Post("/settings/dht", s.handleSetDHTEnabled)
	// WebSocket endpoints
	s.router.Get("/ws", s.handleWebSocket)
	s.router.Get("/ws/stats", s.handleStatsWebSocket)
}

// startStatsBroadcaster runs in a goroutine and broadcasts stats every second
func (s *Server) startStatsBroadcaster() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		s.broadcastStats()
	}
}

// broadcastStats gets the latest stats and sends them to all connected stats WebSocket clients.
func (s *Server) broadcastStats() {
	s.statsMu.Lock()
	defer s.statsMu.Unlock()

	// Skip if no clients are connected
	if len(s.statsClients) == 0 {
		return
	}

	// Get the latest stats from the daemon
	var reply daemon.GlobalStats
	if err := s.daemon.GetGlobalStats(&struct{}{}, &reply); err != nil {
		log.Printf("Error getting stats for broadcast: %v", err)
		return
	}

	// Send the stats to every connected stats client
	for client := range s.statsClients {
		err := client.WriteJSON(reply)
		if err != nil {
			log.Printf("Stats WebSocket write error: %v", err)
			client.Close()
			delete(s.statsClients, client)
		}
	}
}

// BroadcastProgress gets the latest torrent statuses and sends them to all connected WebSocket clients.
func (s *Server) BroadcastProgress() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Get the latest list of torrents from the daemon
	var reply daemon.ListTorrentsReply
	s.daemon.ListTorrents(&struct{}{}, &reply)

	// Send the full list to every connected client
	for client := range s.clients {
		err := client.WriteJSON(reply)
		if err != nil {
			log.Printf("WebSocket write error: %v", err)
			client.Close()
			delete(s.clients, client)
		}
	}
}

// --- WebSocket Handlers ---

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	s.mu.Lock()
	s.clients[conn] = true
	s.mu.Unlock()

	log.Println("New WebSocket client connected")
	// We don't need to read messages from the client for now, just keep the connection open.
	// A real app might have a read loop here to handle client pings.
}

func (s *Server) handleStatsWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Stats WebSocket upgrade error: %v", err)
		return
	}

	s.statsMu.Lock()
	s.statsClients[conn] = true
	s.statsMu.Unlock()

	log.Println("New stats WebSocket client connected")

	// Send initial stats immediately
	var reply daemon.GlobalStats
	if err := s.daemon.GetGlobalStats(&struct{}{}, &reply); err == nil {
		conn.WriteJSON(reply)
	}

	// Handle client disconnections by reading messages
	// This is important for proper cleanup when clients close
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Stats WebSocket client disconnected: %v", err)
			s.statsMu.Lock()
			delete(s.statsClients, conn)
			s.statsMu.Unlock()
			conn.Close()
			break
		}
	}
}

// --- REST API Handlers ---

func (s *Server) handleAddTorrent(w http.ResponseWriter, r *http.Request) {
	var pathOrMagnet string

	// Try to parse as a multipart form first (for file uploads)
	// We set a max memory size for the upload, e.g., 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err == nil {
		file, handler, err := r.FormFile("torrentfile") // The key from our FormData
		if err == nil {
			defer file.Close()
			log.Printf("Received file upload: %s", handler.Filename)

			// Create an 'uploads' directory if it doesn't exist
			if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
				respondWithError(w, http.StatusInternalServerError, "Could not create uploads directory")
				return
			}

			// Create a destination file
			dstPath := fmt.Sprintf("./uploads/%s", handler.Filename)
			dst, err := os.Create(dstPath)
			if err != nil {
				respondWithError(w, http.StatusInternalServerError, "Could not save uploaded file")
				return
			}
			defer dst.Close()

			// Copy the uploaded file's content to the destination file
			if _, err := io.Copy(dst, file); err != nil {
				respondWithError(w, http.StatusInternalServerError, "Could not copy file content")
				return
			}

			// Use the path of the newly saved file
			pathOrMagnet = dstPath
		}
	}

	// If it wasn't a file upload, try to parse it as JSON (for magnet links)
	if pathOrMagnet == "" {
		var args daemon.AddTorrentArgs
		if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid request: must be a file upload or a JSON payload for a magnet link")
			return
		}
		pathOrMagnet = args.PathOrMagnet
	}

	// Now, call the daemon with either the file path or the magnet link
	rpcArgs := &daemon.AddTorrentArgs{PathOrMagnet: pathOrMagnet}
	var reply daemon.AddTorrentReply
	if err := s.daemon.AddTorrent(rpcArgs, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, reply)
}

func (s *Server) handleListTorrents(w http.ResponseWriter, r *http.Request) {
	var reply daemon.ListTorrentsReply
	if err := s.daemon.ListTorrents(&struct{}{}, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, reply)
}

func (s *Server) handlePauseTorrent(w http.ResponseWriter, r *http.Request) {
	infoHash := chi.URLParam(r, "infoHash")
	args := daemon.PauseResumeArgs{InfoHash: infoHash}
	if err := s.daemon.PauseTorrent(&args, &struct{}{}); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Torrent paused"})
}

func (s *Server) handleResumeTorrent(w http.ResponseWriter, r *http.Request) {
	infoHash := chi.URLParam(r, "infoHash")
	args := daemon.PauseResumeArgs{InfoHash: infoHash}
	if err := s.daemon.ResumeTorrent(&args, &struct{}{}); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Torrent resumed"})
}

// handleRecentTorrent is the HTTP handler for the /torrents/recent API endpoint.
func (s *Server) handleRecentTorrent(w http.ResponseWriter, r *http.Request) {
	// Ensure we are only handling GET requests for this endpoint.
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	args := &struct{}{}
	var reply daemon.ListTorrentsReply

	if err := s.daemon.RecentTorrent(args, &reply); err != nil {
		log.Printf("API Error: Failed to get recent torrents: %v", err)
		http.Error(w, "Failed to retrieve recent torrents from the server.", http.StatusInternalServerError)
		return
	}

	torrentsList := make([]daemon.TorrentStatus, 0, len(reply.Torrents))
	for _, torrent := range reply.Torrents {
		torrentsList = append(torrentsList, torrent)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(torrentsList); err != nil {
		log.Printf("API Error: Failed to encode recent torrents response: %v", err)
	}
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	var reply daemon.GlobalStats
	if err := s.daemon.GetGlobalStats(&struct{}{}, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, reply)
}

func (s *Server) handleRemoveTorrent(w http.ResponseWriter, r *http.Request) {
	infohash := chi.URLParam(r, "infoHash")
	deleteData := r.URL.Query().Get("deleteData") == "true"
	args := daemon.RemoveTorrentArgs{
		InfoHash:   infohash,
		DeleteData: deleteData,
	}
	if err := s.daemon.RemoveTorrent(&args, &struct{}{}); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	message := "Torrent removed successfully."
	if deleteData {
		message = "Torrent and its data removed successfully."
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": message})
}

// --- JSON Response Helpers ---

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (s *Server) handleGetQuickStats(w http.ResponseWriter, r *http.Request) {
	var reply daemon.QuickStatsReply
	if err := s.daemon.GetQuickStats(&struct{}{}, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, reply)
}

func (s *Server) handleSetDownloadPath(w http.ResponseWriter, r *http.Request) {
	var args daemon.SetDownloadPathArgs
	if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if args.Path == "" {
		respondWithError(w, http.StatusBadRequest, "Path cannot be empty")
		return
	}

	if err := s.daemon.SetDownloadPath(&args, &struct{}{}); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Download path updated successfully"})
}

func (s *Server) handleGetDownloadPath(w http.ResponseWriter, r *http.Request) {
	var reply daemon.GetDownloadPathReply
	if err := s.daemon.GetDownloadPath(&struct{}{}, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Return the path in a simple JSON object: {"path": "/your/path"}
	respondWithJSON(w, http.StatusOK, reply)
}

func (s *Server) handleClearHistory(w http.ResponseWriter, r *http.Request) {
	if err := s.daemon.ClearHistory(&struct{}{}, &struct{}{}); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Torrent history cleared successfully."})
}

func (s *Server) handleResetSettings(w http.ResponseWriter, r *http.Request) {
	if err := s.daemon.ResetSettings(&struct{}{}, &struct{}{}); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "All settings have been reset to their default values."})
}

func (s *Server) handleGetDHTEnabled(w http.ResponseWriter, r *http.Request) {
	var reply daemon.GetDHTEnabledReply
	if err := s.daemon.GetDHTEnabled(&struct{}{}, &reply); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, reply)
}

// NEW: Handler to enable or disable DHT.
func (s *Server) handleSetDHTEnabled(w http.ResponseWriter, r *http.Request) {
	var args daemon.SetDHTEnabledArgs
	if err := json.NewDecoder(r.Body).Decode(&args); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload, expected {\"enabled\": true/false}")
		return
	}

	if err := s.daemon.SetDHTEnabled(&args, &struct{}{}); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	message := "DHT has been disabled."
	if args.Enabled {
		message = "DHT has been enabled."
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": message})
}
