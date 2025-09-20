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
	mu       sync.Mutex
}

// NewServer creates a new daemon server instance.
func NewServer() *Server {
	return &Server{
		torrents: make(map[string]*p2p.Torrent),
	}
}

func (s *Server) AddTorrent(args *AddTorrentArgs, reply *AddTorrentReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("Daemon: Received request to add torrent: %s", args.PathOrMagnet)

	// Step 1: Use the 'torrent' package to parse the file.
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

	// Step 2: Use the 'tracker' package to get peers.
	var initialPeers []peers.Peer
	if tf.Announce != "" {
		log.Printf("Requesting peers from tracker...")
		initialPeers, err = torrent.RequestPeers(&tf, ourPeerID)
		if err != nil {
			log.Printf("Warning: could not get peers from tracker: %v", err)
		}
	}

	// Step 3: Assemble the 'p2p.Torrent' job.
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

	// Store the job.
	s.torrents[infoHashStr] = torrentJob

	// Step 4: Tell the worker ('p2p.Torrent') to start the job.
	go torrentJob.DownloadTheFile()
	log.Printf("Daemon: Started download for '%s'", torrentJob.Name)

	reply.InfoHash = infoHashStr
	reply.Name = torrentJob.Name
	return nil
}

// ListTorrents is the RPC method to get the status of all torrents.
func (s *Server) ListTorrents(args *struct{}, reply *ListTorrentsReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	reply.Torrents = make(map[string]TorrentStatus)
	for infoHashStr, torrentJob := range s.torrents {
		status, downloaded, peers := torrentJob.GetStatus()
		reply.Torrents[infoHashStr] = TorrentStatus{
			Name:            torrentJob.Name,
			InfoHash:        fmt.Sprintf("%x", torrentJob.InfoHash),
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
