package daemon

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	dht "github.com/anacrolix/dht"

	"github.com/Yashh56/GoTorrent/pkg/p2p"
	"github.com/Yashh56/GoTorrent/pkg/peers"
	"github.com/Yashh56/GoTorrent/pkg/torrent"
)

type AddTorrentArgs struct {
	PathOrMagnet string
}

type AddTorrentReply struct {
	InfoHash string
	Name     string
}

type PauseResumeArgs struct {
	InfoHash string
}

type TorrentStatus struct {
	Name            string
	InfoHash        string
	TotalLength     int
	BytesDownloaded int64
	ActivePeers     int
	Status          string
	DownloadSpeed   float64
	UploadSpeed     float64
	Updated_at      time.Time
	ETA             int
}

type ListTorrentsReply struct {
	Torrents map[string]TorrentStatus
}

type RemoveTorrentArgs struct {
	InfoHash   string
	DeleteData bool
}

type Server struct {
	torrents     map[string]*p2p.Torrent
	store        *Store
	mu           sync.Mutex
	dht          *dht.Server
	dhtEnabled   bool
	downloadPath string
	broadcaster  Broadcaster // Use the interface type
}

type Broadcaster interface {
	BroadcastProgress()
}

type GlobalStats struct {
	TotalDownloadSpeed float64
	TotalUploadSpeed   float64
	TotalDownloaded    int64
	ActivePeers        int
}

type QuickStatsReply struct {
	TotalDownloaded    int64   `json:"totalDownloaded"`
	ActiveDownloads    int     `json:"activeDownloads"`
	TotalDownloadSpeed float64 `json:"totalDownloadSpeed"`
	TotalRows          int64   `json:"totalRows"`
}

type SetDownloadPathArgs struct {
	Path string
}

type GetDownloadPathReply struct {
	Path string
}

// NewServer creates a new daemon server and loads existing torrents from the database.
func NewServer(dbPath string, b Broadcaster) (*Server, error) {
	store, err := NewStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	path, err := store.GetSettings("download_path") // Corrected typo: GetSetting
	if err != nil {
		return nil, fmt.Errorf("failed to get download path: %w", err)
	}
	if path == "" {
		path = "./downloads"
		log.Printf("No download path set. Using default: %s", path)
		if err := store.SetSetting("download_path", path); err != nil {
			return nil, fmt.Errorf("failed to save default path: %w", err)
		}
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create download directory: %w", err)
	}
	log.Printf("Using download path: %s", path)

	dhtEnabledStr, err := store.GetSettings("dht_enabled")
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get dht setting: %w", err)
	}
	// Default to 'true' if the setting doesn't exist yet
	dhtEnabled := dhtEnabledStr != "false"

	var dhtServer *dht.Server

	if dhtEnabled {
		conn, err := net.ListenPacket("udp", ":0")
		if err != nil {
			return nil, fmt.Errorf("failed to create UDP connection for DHT: %w", err)
		}
		dhtConfig := dht.ServerConfig{Conn: conn, StartingNodes: dht.GlobalBootstrapAddrs}
		dhtServer, err = dht.NewServer(&dhtConfig)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("failed to create DHT server: %w", err)
		}
		log.Println("✅ DHT is ENABLED and server has started.")
	} else {
		log.Println("DHT is DISABLED by user setting.")
	}

	loadedTorrents, err := store.LoadTorrents()
	if err != nil {
		dhtServer.Close()
		return nil, fmt.Errorf("failed to load torrents from database: %w", err)
	}
	log.Printf("Loaded %d torrents from the database.", len(loadedTorrents))

	server := &Server{
		torrents:     loadedTorrents,
		store:        store,
		dht:          dhtServer,
		dhtEnabled:   dhtEnabled,
		downloadPath: path,
		broadcaster:  b,
	}

	return server, nil
}

// AddTorrent orchestrates adding a new torrent via file or magnet (stubbed).
func (s *Server) AddTorrent(args *AddTorrentArgs, reply *AddTorrentReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("Daemon: Received request to add torrent: %s", args.PathOrMagnet)

	var tf torrent.TorrentFile
	var err error
	isMagnet := strings.HasPrefix(args.PathOrMagnet, "magnet:")

	if isMagnet {
		return errors.New("magnet links not yet supported") // Stubbed as in your code
	} else {
		tf, err = torrent.Open(args.PathOrMagnet)
		if err != nil {
			return fmt.Errorf("failed to process input: %w", err)
		}
	}

	infoHashStr := fmt.Sprintf("%x", tf.InfoHash)
	if _, ok := s.torrents[infoHashStr]; ok {
		return errors.New("torrent is already being managed")
	}

	var ourPeerID [20]byte
	if _, err := rand.Read(ourPeerID[:]); err != nil {
		return errors.New("failed to generate peer ID")
	}

	// --- Hybrid Peer Discovery ---
	var initialPeers []peers.Peer
	peerMap := make(map[string]bool)

	// 1. Try the tracker first.
	if len(tf.AnnounceList) > 0 {
		log.Printf("Found %d trackers. Attempting to find peers...", len(tf.AnnounceList))
		for _, trackerURL := range tf.AnnounceList {
			log.Printf("Querying tracker: %s...", trackerURL)
			tempTF := tf
			tempTF.Announce = trackerURL

			// CORRECTED: Calls the tracker package, not the torrent package.
			trackerPeers, err := torrent.RequestPeers(&tempTF, ourPeerID)
			if err != nil {
				log.Printf("Tracker %s failed: %v", trackerURL, err)
				continue
			}

			if len(trackerPeers) > 0 {
				log.Printf("Found %d peers from tracker %s", len(trackerPeers), trackerURL)
				for _, p := range trackerPeers {
					// CORRECTED: Deduplicate by full IP:Port string.
					key := fmt.Sprintf("%s:%d", p.IP.String(), p.Port)
					if !peerMap[key] {
						initialPeers = append(initialPeers, p)
						peerMap[key] = true
					}
				}
				break // Found a working tracker, no need to try others.
			}
		}
	} else {
		log.Println("No trackers found in torrent file.")
	}

	// 2. Query the DHT network, respecting the dhtEnabled flag.
	if s.dhtEnabled && s.dht != nil {
		log.Printf("Querying DHT for peers for infohash: %x", tf.InfoHash)
		announce, err := s.dht.Announce(tf.InfoHash, 0, true)
		if err != nil {
			log.Printf("DHT announce error: %v", err)
		} else {
			defer announce.Close()
			timeout := time.After(15 * time.Second)
		DHTLoop:
			for {
				select {
				case dhtPeer := <-announce.Peers:
					peer := peers.Peer{IP: dhtPeer.Addr.IP, Port: uint16(dhtPeer.Addr.Port)}
					key := fmt.Sprintf("%s:%d", peer.IP.String(), peer.Port)
					if !peerMap[key] {
						initialPeers = append(initialPeers, peer)
						peerMap[key] = true
					}
				case <-timeout:
					break DHTLoop
				}
			}
		}
	} else {
		log.Println("DHT is disabled, skipping DHT peer discovery.")
	}

	log.Printf("Found a total of %d unique peers from all sources.", len(initialPeers))

	// --- "Go / No-Go" Validation ---
	if len(initialPeers) == 0 {
		return errors.New("no peers found from any source (Tracker or DHT)")
	}

	// --- Start Download Job ---
	torrentJob := &p2p.Torrent{
		Peers:        initialPeers,
		PeerID:       ourPeerID,
		InfoHash:     tf.InfoHash,
		PieceHashes:  tf.PieceHashes,
		PieceLength:  tf.PieceLength,
		Length:       tf.Length,
		Name:         tf.Name,
		Announce:     tf.Announce,
		DownloadPath: s.downloadPath,
	}

	if err := s.store.AddTorrent(torrentJob); err != nil {
		return fmt.Errorf("failed to save torrent to database: %w", err)
	}
	s.torrents[infoHashStr] = torrentJob

	go torrentJob.DownloadTheFile(s.store)
	log.Printf("Daemon: Started new download for '%s'", torrentJob.Name)

	reply.InfoHash = infoHashStr
	reply.Name = torrentJob.Name
	return nil
}

// ResumeTorrent is now responsible for starting and un-pausing downloads.
func (s *Server) ResumeTorrent(args *PauseResumeArgs, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	torrentJob, ok := s.torrents[args.InfoHash]
	if !ok {
		return errors.New("torrent not found")
	}

	status, _, _, _ := torrentJob.GetStatus()
	log.Printf("Attempting to resume '%s' (current status: %s)", torrentJob.Name, status)

	switch {
	case status == "Paused":
		// The worker is alive and waiting. Just send the resume signal.
		log.Printf("Un-pausing active download for '%s'", torrentJob.Name)
		torrentJob.Resume()
		return nil

	case status == "Stopped" || strings.HasPrefix(status, "Failed"):
		// The worker is dead. We need to start a new one.
		log.Printf("Restarting download worker for stopped/failed torrent '%s'", torrentJob.Name)
		go torrentJob.DownloadTheFile(s.store)
		return nil

	case status == "Completed" || status == "Seeding":
		return errors.New("torrent is already complete")

	case status == "Downloading":
		return errors.New("torrent is already downloading")

	default:
		return fmt.Errorf("cannot resume torrent in its current state: %s", status)
	}
}

func (s *Server) ListTorrents(args *struct{}, reply *ListTorrentsReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	reply.Torrents = make(map[string]TorrentStatus)
	for infoHashStr, torrentJob := range s.torrents {
		status, downloaded, peers, speed := torrentJob.GetStatus()
		var etaSeconds int
		if speed > 0 && torrentJob.Length > 0 {
			remainingBytes := torrentJob.Length - int(downloaded)
			if remainingBytes > 0 {
				etaSeconds = int(float64(remainingBytes) / speed)
			}
		}
		reply.Torrents[infoHashStr] = TorrentStatus{
			Name:            torrentJob.Name,
			InfoHash:        infoHashStr,
			TotalLength:     torrentJob.Length,
			BytesDownloaded: downloaded,
			ActivePeers:     peers,
			Status:          status,
			DownloadSpeed:   speed,
			ETA:             etaSeconds,
		}
	}
	return nil
}

// PauseTorrent is the RPC method to pause a download.
func (s *Server) PauseTorrent(args *PauseResumeArgs, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	torrentJob, ok := s.torrents[args.InfoHash]
	if !ok {
		return errors.New("torrent not found")
	}
	torrentJob.Pause()
	return nil
}

// RecentTorrent retrieves a list of all torrents with the status 'Completed'.
func (s *Server) RecentTorrent(args *struct{}, reply *ListTorrentsReply) error {
	rows, err := s.store.db.Query(`
		SELECT info_hash, name, length, status, bytes_downloaded,updated_at
		FROM torrents 
		WHERE status = 'Completed' 
		ORDER BY updated_at DESC
	`)
	if err != nil {
		log.Printf("Error querying for completed torrents: %v", err)
		return fmt.Errorf("failed to query database: %w", err)
	}
	defer rows.Close()

	reply.Torrents = make(map[string]TorrentStatus)

	for rows.Next() {
		var status TorrentStatus

		err := rows.Scan(
			&status.InfoHash,
			&status.Name,
			&status.TotalLength,
			&status.Status,
			&status.BytesDownloaded,
			&status.Updated_at,
		)
		if err != nil {
			log.Printf("Error scanning completed torrent row: %v", err)
			continue
		}

		status.ActivePeers = 0

		reply.Torrents[status.InfoHash] = status
	}

	if err = rows.Err(); err != nil {
		log.Printf("An error occurred while iterating over torrent rows: %v", err)
		return fmt.Errorf("error iterating over results: %w", err)
	}

	log.Printf("Successfully retrieved %d completed torrents.", len(reply.Torrents))
	return nil
}

func (s *Server) GetGlobalStats(args *struct{}, reply *GlobalStats) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var totalSpeed float64
	var totalPeers int

	for _, torrentJob := range s.torrents {
		status, _, peers, speed := torrentJob.GetStatus()
		if status == "Downloading" {
			totalSpeed += speed
			totalPeers += peers
		}
	}

	totalDownloaded, err := s.store.GetTotalDownloaded()
	if err != nil {
		return err
	}
	reply.TotalDownloadSpeed = totalSpeed
	reply.ActivePeers = totalPeers
	reply.TotalDownloaded = totalDownloaded

	return nil
}

func (s *Server) RemoveTorrent(args *RemoveTorrentArgs, reply *struct{}) error {
	log.Printf("Received request to remove torrent: %s", args.InfoHash)

	// Step 1: Find the torrent without holding the main lock for too long.
	s.mu.Lock()
	torrentJob, ok := s.torrents[args.InfoHash]
	s.mu.Unlock() // Release the lock immediately.

	if !ok {
		return errors.New("torrent not found")
	}

	// Step 2: Gracefully stop the torrent's goroutine.
	status, _, _, _ := torrentJob.GetStatus()
	log.Printf("Stopping torrent '%s' (current status: %s)", torrentJob.Name, status)

	if status == "Downloading" {
		torrentJob.Pause()
		time.Sleep(1 * time.Second) // Give it a moment to pause.
	}
	torrentJob.Stop()

	// Step 3: Re-acquire the lock to safely modify shared state.
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.torrents, args.InfoHash)
	s.store.RemoveTorrent(args.InfoHash)

	if args.DeleteData {
		filePath := torrentJob.DownloadPath + "/" + torrentJob.Name
		if err := os.RemoveAll(filePath); err != nil {
			log.Printf("Warning: failed to delete data for '%s': %v", torrentJob.Name, err)
		}
	}

	// Step 4: Trigger an immediate broadcast to update all web clients.
	if s.broadcaster != nil {
		go s.broadcaster.BroadcastProgress()
	}

	log.Printf("Successfully removed torrent: %s", torrentJob.Name)
	return nil
}

func (s *Server) SetDownloadPath(args *SetDownloadPathArgs, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("Updating Download Path : %s", args.Path)
	if err := os.MkdirAll(args.Path, 0755); err != nil {
		return fmt.Errorf("failed to create an new directory : %w", err)
	}
	s.downloadPath = args.Path
	return s.store.SetSetting("download_path", args.Path)
}

func (s *Server) GetDownloadPath(args *struct{}, reply *GetDownloadPathReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply.Path = s.downloadPath
	return nil
}

func (s *Server) GetQuickStats(args *struct{}, reply *QuickStatsReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var totalSpeed float64
	var activeCount int
	for _, torrentJob := range s.torrents {
		status, _, _, downSpeed := torrentJob.GetStatus()
		if status == "Downloading" {
			totalSpeed += downSpeed
			activeCount++
		}
	}
	totalDownloaded, err := s.store.GetTotalDownloaded()
	if err != nil {
		return err
	}
	totalRowCount, err := s.store.GetTotalRows()
	if err != nil {
		return err
	}

	reply.TotalDownloadSpeed = totalSpeed
	reply.ActiveDownloads = activeCount
	reply.TotalDownloaded = totalDownloaded
	reply.TotalRows = totalRowCount
	return nil
}

func (s *Server) ClearHistory(args *struct{}, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Println("Received request to clear all torrent history.")

	// 1. Signal all active torrent goroutines to stop.
	for _, torrentJob := range s.torrents {
		torrentJob.Stop()
	}

	// 2. Clear the in-memory map of torrents.
	s.torrents = make(map[string]*p2p.Torrent)

	// 3. Clear the torrents table in the database.
	return s.store.ClearHistory()
}

// NEW: The RPC method to reset all application settings.
func (s *Server) ResetSettings(args *struct{}, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Println("Received request to reset all settings to default.")

	// 1. Clear the settings table in the database.
	if err := s.store.ResetSettings(); err != nil {
		return err
	}

	// 2. Re-apply the default download path.
	defaultPath := "./downloads"
	s.downloadPath = defaultPath
	s.dhtEnabled = true
	log.Printf("Download path reset to default: %s", defaultPath)

	// 3. Save the new default path back to the (now empty) settings table.
	return s.store.SetSetting("download_path", defaultPath)
}

type SetDHTEnabledArgs struct {
	Enabled bool
}

type GetDHTEnabledReply struct {
	Enabled bool
}

func (s *Server) SetDHTEnabled(args *SetDHTEnabledArgs, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if args.Enabled == s.dhtEnabled {
		return nil // No change needed
	}

	s.dhtEnabled = args.Enabled
	if err := s.store.SetSetting("dht_enabled", strconv.FormatBool(args.Enabled)); err != nil {
		return err
	}

	if args.Enabled {
		// Start DHT if it's not already running
		if s.dht == nil {
			conn, err := net.ListenPacket("udp", ":0")
			if err != nil {
				return err
			}
			dhtConfig := dht.ServerConfig{Conn: conn, StartingNodes: dht.GlobalBootstrapAddrs}
			dhtServer, err := dht.NewServer(&dhtConfig)
			if err != nil {
				conn.Close()
				return err
			}
			s.dht = dhtServer
			log.Println("DHT has been ENABLED and started at runtime.")
		}
	} else {
		// Stop DHT if it is running
		if s.dht != nil {
			s.dht.Close()
			s.dht = nil
			log.Println("DHT has been DISABLED and stopped at runtime.")
		}
	}
	return nil
}

func (s *Server) GetDHTEnabled(args *struct{}, reply *GetDHTEnabledReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply.Enabled = s.dhtEnabled
	return nil
}
