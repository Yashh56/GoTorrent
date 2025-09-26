package daemon

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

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
}

type ListTorrentsReply struct {
	Torrents map[string]TorrentStatus
}

type RemoveTorrentArgs struct {
	InfoHash   string
	DeleteData bool
}

type Server struct {
	torrents map[string]*p2p.Torrent
	store    *Store
	mu       sync.Mutex
}

type GlobalStats struct {
	TotalDownloadSpeed float64
	TotalUploadSpeed   float64
	TotalDownloaded    int64
	ActivePeers        int
}

// NewServer creates a new daemon server and loads existing torrents from the database.
func NewServer(dbPath string) (*Server, error) {
	store, err := NewStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	loadedTorrents, err := store.LoadTorrents()
	if err != nil {
		return nil, fmt.Errorf("failed to load torrents from database: %w", err)
	}
	log.Printf("Loaded %d torrents from the database.", len(loadedTorrents))

	server := &Server{
		torrents: loadedTorrents,
		store:    store,
	}

	return server, nil
}

// AddTorrent is the RPC method that the client will call to add a new download.
func (s *Server) AddTorrent(args *AddTorrentArgs, reply *AddTorrentReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("Daemon: Received request to add torrent: %s", args.PathOrMagnet)

	tf, err := torrent.Open(args.PathOrMagnet)
	if err != nil {
		return fmt.Errorf("failed to open torrent file: %w", err)
	}

	infoHashStr := fmt.Sprintf("%x", tf.InfoHash)
	if _, ok := s.torrents[infoHashStr]; ok {
		return errors.New("torrent is already being managed")
	}

	var ourPeerID [20]byte
	_, err = rand.Read(ourPeerID[:])
	if err != nil {
		return errors.New("failed to generate peer ID")
	}

	var initialPeers []peers.Peer
	if tf.Announce != "" {
		initialPeers, err = torrent.RequestPeers(&tf, ourPeerID)
		if err != nil {
			log.Printf("Warning: could not get peers from tracker: %v. Continuing...", err)
		}
	}

	torrentJob := &p2p.Torrent{
		Peers:       initialPeers,
		PeerID:      ourPeerID,
		InfoHash:    tf.InfoHash,
		PieceHashes: tf.PieceHashes,
		PieceLength: tf.PieceLength,
		Length:      tf.Length,
		Name:        tf.Name,
		Announce:    tf.Announce,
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
		reply.Torrents[infoHashStr] = TorrentStatus{
			Name:            torrentJob.Name,
			InfoHash:        infoHashStr,
			TotalLength:     torrentJob.Length,
			BytesDownloaded: downloaded,
			ActivePeers:     peers,
			Status:          status,
			DownloadSpeed:   speed,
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
	s.mu.Lock()
	defer s.mu.Unlock()

	torrentJob, ok := s.torrents[args.InfoHash]
	if !ok {
		return errors.New("Torrent Not Found")
	}
	log.Printf("Stopping torrent: %s", torrentJob.Name)
	torrentJob.Stop()

	delete(s.torrents, args.InfoHash)

	if err := s.store.RemoveTorrent(args.InfoHash); err != nil {
		log.Printf("Warning: Failed to remove torrent from database : %v", err)
	}

	if args.DeleteData {
		log.Printf("Deleting data for torrent: %s", torrentJob.Name)
		err := os.Remove(torrentJob.Name)
		if err != nil {
			log.Printf("Warning: failed to delete file '%s': %v", torrentJob.Name, err)
		} else {
			log.Printf("Successfully deleted file: %s", torrentJob.Name)
		}
	}

	log.Printf("Successfully remove torrent: %s", torrentJob.Name)
	return nil
}
