package p2p

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/client"
	"github.com/Yashh56/GoTorrent/pkg/message"
	"github.com/Yashh56/GoTorrent/pkg/peers"
)

const MaxBlockSize = 16384
const MaxBacklog = 5

const (
	StatePaused uint8 = iota
	StateDownloading
	StateSeeding
	StateFailed
)

type Torrent struct {
	Peers           []peers.Peer
	PeerID          [20]byte
	InfoHash        [20]byte
	PieceHashes     [][20]byte
	PieceLength     int
	Length          int
	Name            string
	Announce        string
	Mu              sync.RWMutex
	BytesDownloaded int64
	Status          string
	ActivePeers     int
	State           uint8
	stateCh         chan uint8
}

type pieceWork struct {
	index  int
	hash   [20]byte
	length int
}

type pieceResult struct {
	index int
	buf   []byte
}

type pieceProgress struct {
	index      int
	client     *client.Client
	buf        []byte
	downloaded int
	requested  int
	backlog    int
}

func attemptDownloadPiece(c *client.Client, pw *pieceWork) ([]byte, error) {
	state := pieceProgress{
		index:  pw.index,
		client: c,
		buf:    make([]byte, pw.length),
	}

	c.Conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.Conn.SetDeadline(time.Time{})

	for state.downloaded < pw.length {
		if !state.client.Choked {
			for state.backlog < MaxBacklog && state.requested < pw.length {
				blockSize := MaxBlockSize

				if pw.length-state.requested < blockSize {
					blockSize = pw.length - state.requested
				}

				err := c.SendRequest(pw.index, state.requested, blockSize)
				if err != nil {
					return nil, err
				}
				state.backlog++
				state.requested += blockSize
			}
		}

		err := state.readMessage()
		if err != nil {
			return nil, err
		}
	}
	return state.buf, nil
}

func (state *pieceProgress) readMessage() error {
	msg, err := state.client.Read()
	if err != nil {
		return err
	}
	if msg == nil {
		return nil
	}

	switch msg.ID {
	case message.MsgUnChoke:
		state.client.Choked = false
	case message.MsgChoke:
		state.client.Choked = true
	case message.MsgHave:
		index, err := message.ParseHave(msg)
		if err != nil {
			return err
		}
		state.client.Bitfield.SetPiece(index)
	case message.MsgPiece:
		n, err := message.ParsePiece(state.index, state.buf, msg)
		if err != nil {
			return err
		}
		state.downloaded += n
		state.backlog--
	}
	return nil
}

func checkIntegrity(pw *pieceWork, buf []byte) error {
	hash := sha1.Sum(buf)
	if !bytes.Equal(hash[:], pw.hash[:]) {
		return fmt.Errorf("piece %d failed integrity check", pw.index)
	}
	return nil
}

func (t *Torrent) calculatePieceSize(index int) int {
	begin, end := t.calculateBoundsForPiece(index)
	return end - begin
}

func (t *Torrent) calculateBoundsForPiece(index int) (begin, end int) {
	begin = index * t.PieceLength
	end = begin + t.PieceLength
	if end > t.Length {
		end = t.Length
	}
	return begin, end
}

func (t *Torrent) Pause() {
	if t.stateCh != nil {
		t.stateCh <- StatePaused
	}
}

func (t *Torrent) Resume() {
	if t.stateCh != nil {
		t.stateCh <- StateDownloading
	}
}

func (t *Torrent) Download() ([]byte, error) {
	log.Printf("Starting download for: %s\n", t.Name)
	t.stateCh = make(chan uint8)
	t.Mu.Lock()
	t.Status = "Downloading"
	t.BytesDownloaded = 0 // Reset counter
	t.ActivePeers = 0     // Reset counter
	t.Mu.Unlock()

	// Check if we have any peers
	if len(t.Peers) == 0 {
		return nil, fmt.Errorf("no peers available for download")
	}

	log.Printf("Found %d peers for download\n", len(t.Peers))

	workQueue := make(chan *pieceWork, len(t.PieceHashes))
	results := make(chan *pieceResult)
	done := make(chan struct{}, len(t.Peers))

	// Fill work queue
	for index, hash := range t.PieceHashes {
		length := t.calculatePieceSize(index)
		workQueue <- &pieceWork{index, hash, length}
	}

	// Start workers
	activeWorkers := 0
	for _, peer := range t.Peers {
		go t.startDownloadWorker(peer, workQueue, results, done)
		activeWorkers++

		t.Mu.Lock()
		t.ActivePeers++
		t.Mu.Unlock()
	}

	buf := make([]byte, t.Length)
	donePieces := 0
	totalPieces := len(t.PieceHashes)

	downloadTimeout := time.After(10 * time.Minute)

	for donePieces < totalPieces && activeWorkers > 0 {
		select {
		case newState := <-t.stateCh:
			if newState == StatePaused {
				t.Mu.Lock()
				t.State = StatePaused
				t.Status = "Paused"
				t.Mu.Unlock()
				log.Printf("Pausing Download for :%s", t.Name)
				for resumedState := range t.stateCh {
					if resumedState == StateDownloading {
						t.Mu.Lock()
						t.State = StateDownloading
						t.Status = "Downloading"
						t.Mu.Unlock()
						log.Printf("Resuming download for %s:", t.Name)
						break
					}
				}
			}
		case res := <-results:
			t.Mu.Lock()
			begin, end := t.calculateBoundsForPiece(res.index)
			copy(buf[begin:end], res.buf)
			donePieces++
			t.BytesDownloaded += int64(len(res.buf))
			t.Mu.Unlock()

			percent := float64(donePieces) / float64(totalPieces) * 100
			log.Printf("(%0.2f%%) Downloaded piece #%d (bytes: %d)\n", percent, res.index, len(res.buf))

		case <-done:
			activeWorkers--

			// Update ActivePeers counter
			t.Mu.Lock()
			t.ActivePeers--
			if t.ActivePeers < 0 {
				t.ActivePeers = 0 // Safety check
			}
			t.Mu.Unlock()

			log.Printf("Worker finished, %d workers remaining\n", activeWorkers)

			if activeWorkers == 0 {
				t.Mu.Lock()
				t.Status = "Failed - No active peers"
				t.Mu.Unlock()
				return nil, fmt.Errorf("all workers finished but only downloaded %d/%d pieces", donePieces, totalPieces)
			}

		case <-downloadTimeout:
			close(workQueue)
			t.Mu.Lock()
			t.Status = "Failed - Timeout"
			t.Mu.Unlock()
			return nil, fmt.Errorf("download timeout: only downloaded %d/%d pieces", donePieces, totalPieces)

		case <-time.After(30 * time.Second):
			t.Mu.RLock()
			downloaded := t.BytesDownloaded
			t.Mu.RUnlock()
			if downloaded == 0 {
				close(workQueue)
				t.Mu.Lock()
				t.Status = "Failed - No progress"
				t.Mu.Unlock()
				return nil, fmt.Errorf("no progress after 30 seconds, downloaded %d/%d pieces", donePieces, totalPieces)
			}
		}
	}

	if donePieces < totalPieces {
		close(workQueue)
		t.Mu.Lock()
		t.Status = "Failed - Incomplete"
		t.Mu.Unlock()
		return nil, fmt.Errorf("incomplete download: %d/%d pieces", donePieces, totalPieces)
	}

	close(workQueue)
	t.Mu.Lock()
	t.Status = "Completed"
	t.ActivePeers = 0 // No active download peers after completion
	t.Mu.Unlock()

	log.Printf("Download completed successfully: %s (Total bytes: %d)\n", t.Name, t.BytesDownloaded)
	return buf, nil
}

func (t *Torrent) startDownloadWorker(peer peers.Peer, workQueue chan *pieceWork, results chan *pieceResult, done chan struct{}) {
	defer func() {
		// Always signal that this worker is done
		select {
		case done <- struct{}{}:
		default: // Channel might be full, don't block
		}
	}()

	c, err := client.New(peer, t.PeerID, t.InfoHash)
	if err != nil {
		log.Printf("Handshake failed with %s: %v\n", peer.IP, err)
		return
	}
	defer c.Conn.Close()

	log.Printf("Worker started for peer %s\n", peer.IP)

	c.SendUnchoke()
	c.SendInterested()

	for {
		select {
		case pw, ok := <-workQueue:
			if !ok {
				// Work queue closed, exit
				log.Printf("Work queue closed, worker for %s exiting\n", peer.IP)
				return
			}

			if !c.Bitfield.HasPiece(pw.index) {
				// Put work back and continue to next iteration
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
					// If we can't put it back, just continue
				}
				continue
			}

			buf, err := attemptDownloadPiece(c, pw)
			if err != nil {
				log.Printf("Failed to download piece #%d from %s: %v\n", pw.index, peer.IP, err)
				// Put work back and exit this worker
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
				}
				return
			}

			err = checkIntegrity(pw, buf)
			if err != nil {
				log.Printf("Piece #%d failed integrity check from %s\n", pw.index, peer.IP)
				// Put work back and continue
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
				}
				continue
			}

			c.SendHave(pw.index)

			// Send result
			select {
			case results <- &pieceResult{pw.index, buf}:
				log.Printf("Successfully downloaded piece #%d from %s (%d bytes)\n", pw.index, peer.IP, len(buf))
			case <-time.After(5 * time.Second):
				log.Printf("Timeout sending result for piece #%d from %s\n", pw.index, peer.IP)
				return
			}

		case <-time.After(30 * time.Second):
			// Worker timeout - no work available
			log.Printf("Worker for %s timed out waiting for work\n", peer.IP)
			return
		}
	}
}

func (t *Torrent) GetStatus() (string, int64, int) {
	t.Mu.RLock()
	defer t.Mu.RUnlock()
	return t.Status, t.BytesDownloaded, t.ActivePeers
}

func (t *Torrent) StartStatusMonitor() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			status, bytesDownloaded, activePeers := t.GetStatus()

			// Calculate progress percentage
			var progress float64
			if t.Length > 0 {
				progress = float64(bytesDownloaded) / float64(t.Length) * 100
			}

			// Convert bytes to MB for readability
			downloadedMB := float64(bytesDownloaded) / (1024 * 1024)
			totalMB := float64(t.Length) / (1024 * 1024)

			log.Printf("[STATUS] %s | Active Peers: %d | Progress: %.2f%% (%.2f/%.2f MB)",
				status, activePeers, progress, downloadedMB, totalMB)

			// Stop monitoring if download is complete or failed
			if status == "Completed" || strings.HasPrefix(status, "Failed") {
				return
			}
		}
	}()
}

func (t *Torrent) DownloadTheFile() error {
	// Step 1: Call the main Download method to get the file data in a buffer.
	data, err := t.Download()
	if err != nil {
		return fmt.Errorf("download process failed: %w", err)
	}

	if data == nil {
		return fmt.Errorf("download completed but returned no data")
	}

	// Step 2: Create and write to the output file.
	outFile, err := os.Create(t.Name)
	if err != nil {
		return fmt.Errorf("could not create output file: %w", err)
	}
	defer outFile.Close()

	_, err = outFile.Write(data)
	if err != nil {
		return fmt.Errorf("could not write to output file: %w", err)
	}

	log.Printf("File saved successfully to %s", t.Name)
	return nil
}
