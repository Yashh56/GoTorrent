package p2p

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/bitfield"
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
	StateStopping
)

type Torrent struct {
	Peers               []peers.Peer
	PeerID              [20]byte
	InfoHash            [20]byte
	PieceHashes         [][20]byte
	PieceLength         int
	Length              int
	Name                string
	Announce            string
	Mu                  sync.RWMutex
	BytesDownloaded     int64
	Status              string
	ActivePeers         int
	State               uint8
	stateCh             chan uint8
	lastBytesDownloaded int64
	DownloadSpeed       float64
	OurBitfield         bitfield.Bitfield
	DownloadPath        string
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

type StoreInterface interface {
	UpdateTorrentProgress(t *Torrent) error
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

func (t *Torrent) Stop() {
	if t.stateCh != nil {
		t.stateCh <- StateStopping
	}
}

func (t *Torrent) startSpeedCalculator() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		t.Mu.Lock()
		if t.Status != "Downloading" {
			t.DownloadSpeed = 0
			t.lastBytesDownloaded = t.BytesDownloaded
			t.Mu.Unlock()
			continue
		}

		bytesSinceLastTick := t.BytesDownloaded - t.lastBytesDownloaded
		t.DownloadSpeed = float64(bytesSinceLastTick) / 2
		t.lastBytesDownloaded = t.BytesDownloaded
		t.Mu.Unlock()
	}
}

func (t *Torrent) Download(store StoreInterface, file *os.File) error {
	log.Printf("Starting download for: %s\n", t.Name)
	t.stateCh = make(chan uint8)

	t.Mu.Lock()
	if t.OurBitfield == nil {
		t.OurBitfield = make(bitfield.Bitfield, (len(t.PieceHashes)+7)/8)
	}
	actualBytesDownloaded := int64(0)
	completedPieces := 0
	for i := 0; i < len(t.PieceHashes); i++ {
		if t.OurBitfield.HasPiece(i) {
			pieceSize := t.calculatePieceSize(i)
			actualBytesDownloaded += int64(pieceSize)
			completedPieces++
		}
	}
	t.BytesDownloaded = actualBytesDownloaded
	t.State = StateDownloading
	t.Status = "Downloading"
	t.Mu.Unlock()
	go store.UpdateTorrentProgress(t)
	log.Printf("Resume state: %d/%d pieces completed, %.2f MB downloaded",
		completedPieces, len(t.PieceHashes), float64(actualBytesDownloaded)/(1024*1024))

	if completedPieces == len(t.PieceHashes) {
		log.Printf("All pieces already downloaded for: %s", t.Name)
		return nil
	}
	if len(t.Peers) == 0 {
		return fmt.Errorf("no peers available for download")
	}

	workQueue := make(chan *pieceWork, len(t.PieceHashes))
	results := make(chan *pieceResult, len(t.PieceHashes))
	done := make(chan struct{}, len(t.Peers))

	for index, hash := range t.PieceHashes {
		if !t.OurBitfield.HasPiece(index) {
			length := t.calculatePieceSize(index)
			workQueue <- &pieceWork{index, hash, length}
		}
	}

	activeWorkers := 0
	for _, peer := range t.Peers {
		go t.startDownloadWorker(peer, workQueue, results, done)
		activeWorkers++
		t.Mu.Lock()
		t.ActivePeers++
		t.Mu.Unlock()
	}

	var resultsChan <-chan *pieceResult = results
	var isPaused bool = false

	donePieces := completedPieces
	totalPieces := len(t.PieceHashes)
	downloadTimeout := time.After(10 * time.Minute)

	progressUpdates := make(chan struct{}, 1)
	var dbUpdateWg sync.WaitGroup
	dbUpdateWg.Add(1)

	go func() {
		defer dbUpdateWg.Done()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case _, ok := <-progressUpdates:
				if !ok {
					if err := store.UpdateTorrentProgress(t); err != nil {
						log.Printf("CRITICAL: Failed to save final progress to DB: %v", err)
					}
					return
				}
			case <-ticker.C:
				if err := store.UpdateTorrentProgress(t); err != nil {
					log.Printf("ERROR: Failed to save progress to DB: %v", err)

				}
			}
		}
	}()

	for donePieces < totalPieces && activeWorkers > 0 {
		select {
		case newState := <-t.stateCh:
			if newState == StateStopping {
				log.Printf("Stopping Download For: %s", t.Name)
				return nil
			}
			if newState == StatePaused && !isPaused {
				t.Mu.Lock()
				t.Status = "Paused"
				t.Mu.Unlock()
				isPaused = true
				resultsChan = nil // Disable the results case by setting its channel to nil
				log.Printf("Pausing Download for: %s", t.Name)
				store.UpdateTorrentProgress(t)
			} else if newState == StateDownloading && isPaused {
				t.Mu.Lock()
				t.Status = "Downloading"
				t.Mu.Unlock()
				isPaused = false
				resultsChan = results // Re-enable the results case
				log.Printf("Resuming download for: %s", t.Name)
				store.UpdateTorrentProgress(t)
			}

		case res := <-resultsChan:
			beginOffset := int64(res.index) * int64(t.PieceLength)
			_, err := file.WriteAt(res.buf, beginOffset)
			if err != nil {
				log.Printf("ERROR: Failed to write piece #%d to disk: %v", res.index, err)
				workQueue <- &pieceWork{res.index, t.PieceHashes[res.index], len(res.buf)}
				continue
			}

			t.Mu.Lock()
			if !t.OurBitfield.HasPiece(res.index) {
				t.OurBitfield.SetPiece(res.index)
				t.BytesDownloaded += int64(len(res.buf))
				donePieces++
			}
			t.Mu.Unlock()
			percent := float64(t.BytesDownloaded) / float64(t.Length) * 100
			log.Printf("(%.2f%%) Downloaded piece #%d / %d for '%s'", percent, donePieces, totalPieces, t.Name)

			select {
			case progressUpdates <- struct{}{}:
			default:
			}
		case <-done:
			activeWorkers--
			t.Mu.Lock()
			t.ActivePeers--
			if t.ActivePeers < 0 {
				t.ActivePeers = 0
			}
			t.Mu.Unlock()
			log.Printf("Worker finished, %d workers remaining", activeWorkers)
			if activeWorkers == 0 {
				return fmt.Errorf("all workers finished but only downloaded %d/%d pieces", donePieces, totalPieces)
			}

		case <-downloadTimeout:
			return fmt.Errorf("download timeout: only downloaded %d/%d pieces", donePieces, totalPieces)

		case <-time.After(30 * time.Second):
			t.Mu.RLock()
			currentDownloaded := t.BytesDownloaded
			t.Mu.RUnlock()
			if currentDownloaded == actualBytesDownloaded {
				return fmt.Errorf("no progress after 30 seconds")
			}
			actualBytesDownloaded = currentDownloaded
		}
	}

	close(workQueue)
	close(progressUpdates)
	dbUpdateWg.Wait()

	if donePieces < totalPieces {
		return fmt.Errorf("incomplete download: %d/%d pieces", donePieces, totalPieces)
	}

	t.Mu.Lock()
	t.Status = "Completed"
	t.State = StateSeeding
	t.Mu.Unlock()

	log.Printf("Download completed for '%s'. Performing final save to DB.", t.Name)
	if err := store.UpdateTorrentProgress(t); err != nil {
		log.Printf("CRITICAL: Failed to save final 'Completed' status to database: %v", err)
		return err
	}
	return nil
}

func (t *Torrent) startDownloadWorker(peer peers.Peer, workQueue chan *pieceWork, results chan *pieceResult, done chan struct{}) {
	defer func() {
		select {
		case done <- struct{}{}:
		default:
		}
	}()

	c, err := client.New(peer, t.PeerID, t.InfoHash)
	if err != nil {
		log.Printf("Worker failed to connect to peer %s: %v", peer.IP, err)
		return
	}
	defer c.Conn.Close()

	log.Printf("Worker connected to %s, waiting for initial messages...", peer.IP)

	c.SendUnchoke()
	c.SendInterested()

	for {
		select {
		case pw, ok := <-workQueue:
			if !ok {
				// log.Printf("Work queue closed, worker for %s exiting", peer.IP)
				return
			}

			t.Mu.RLock()
			alreadyHave := t.OurBitfield.HasPiece(pw.index)
			t.Mu.RUnlock()

			if alreadyHave {
				// log.Printf("Piece #%d already completed, skipping", pw.index)
				continue
			}

			if !c.Bitfield.HasPiece(pw.index) {
				// Put work back and continue
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
				}
				continue
			}

			buf, err := attemptDownloadPiece(c, pw)
			if err != nil {
				log.Printf("Worker for %s failed to download piece #%d: %v", peer.IP, pw.index, err)
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
				}
				return
			}

			err = checkIntegrity(pw, buf)
			if err != nil {
				log.Printf("Worker for %s failed integrity check for piece #%d", peer.IP, pw.index)
				// Put work back and continue
				select {
				case workQueue <- pw:
				case <-time.After(1 * time.Second):
				}
				continue
			}

			c.SendHave(pw.index)

			select {
			case results <- &pieceResult{pw.index, buf}:
				// log.Printf("Successfully downloaded piece #%d from %s (%d bytes)", pw.index, peer.IP, len(buf))
			case <-time.After(5 * time.Second):
				log.Printf("Worker for %s timed out sending result for piece #%d", peer.IP, pw.index)
				return
			}

		case <-time.After(30 * time.Second):
			log.Printf("Worker for %s timed out waiting for work", peer.IP)
			return
		}
	}
}

func (t *Torrent) GetStatus() (string, int64, int, float64) {
	t.Mu.RLock()
	defer t.Mu.RUnlock()
	return t.Status, t.BytesDownloaded, t.ActivePeers, t.DownloadSpeed
}

func (t *Torrent) StartStatusMonitor() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			status, bytesDownloaded, activePeers, _ := t.GetStatus()

			var progress float64
			if t.Length > 0 {
				progress = float64(bytesDownloaded) / float64(t.Length) * 100
			}

			downloadedMB := float64(bytesDownloaded) / (1024 * 1024)
			totalMB := float64(t.Length) / (1024 * 1024)

			log.Printf("[STATUS] %s | Active Peers: %d | Progress: %.2f%% (%.2f/%.2f MB)",
				status, activePeers, progress, downloadedMB, totalMB)

			if status == "Completed" || strings.HasPrefix(status, "Failed") {
				return
			}
		}
	}()
}

func (t *Torrent) DownloadTheFile(store StoreInterface) error {

	filePath := filepath.Join(t.DownloadPath, t.Name)
	log.Printf("Preparing to download file to: %s", filePath)

	outFile, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return fmt.Errorf("could not open output file: %w", err)
	}

	if err := outFile.Truncate(int64(t.Length)); err != nil {
		outFile.Close() // Close the file on error
		return fmt.Errorf("could not set file size: %w", err)
	}
	go t.startSpeedCalculator()
	downloadErr := t.Download(store, outFile)

	if closeErr := outFile.Close(); closeErr != nil {
		log.Printf("Warning: failed to close the output file: %v", closeErr)
	}

	if downloadErr != nil {
		return downloadErr
	}

	log.Println("Download finished successfully and file is now unlocked.")

	return nil
}
