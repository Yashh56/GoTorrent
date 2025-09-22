package daemon

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"sync"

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
}

type ListTorrentsReply struct {
	Torrents map[string]TorrentStatus
}

type Server struct {
	torrents map[string]*p2p.Torrent
	store    *Store
	mu       sync.Mutex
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

	for _, torrentJob := range server.torrents {
		log.Printf("Initializing saved torrent: %s", torrentJob.Name)
		go torrentJob.DownloadTheFile(server.store)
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

func (s *Server) ListTorrents(args *struct{}, reply *ListTorrentsReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	reply.Torrents = make(map[string]TorrentStatus)
	for infoHashStr, torrentJob := range s.torrents {
		status, downloaded, peers := torrentJob.GetStatus()
		reply.Torrents[infoHashStr] = TorrentStatus{
			Name:            torrentJob.Name,
			InfoHash:        infoHashStr,
			TotalLength:     torrentJob.Length,
			BytesDownloaded: downloaded,
			ActivePeers:     peers,
			Status:          status,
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

// ResumeTorrent is the RPC method to resume a download.
func (s *Server) ResumeTorrent(args *PauseResumeArgs, reply *struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	torrentJob, ok := s.torrents[args.InfoHash]
	if !ok {
		return errors.New("torrent not found")
	}
	torrentJob.Resume()
	return nil
}
