package daemon

import (
	"bytes"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"

	"github.com/Yashh56/GoTorrent/pkg/bitfield"
	"github.com/Yashh56/GoTorrent/pkg/p2p"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

// NewStore connects to the SQLite database and initializes the necessary tables.
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS torrents (
		info_hash TEXT PRIMARY KEY,
		name TEXT,
		length INTEGER,
		piece_length INTEGER,
		piece_hashes BLOB,
		announce TEXT,
		status TEXT,
		bytes_downloaded INTEGER,
		bitfield BLOB,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	log.Println("Database initialized successfully.")
	return &Store{db: db}, nil
}

// AddTorrent saves a new torrent's metadata using a standard "upsert" command.
func (s *Store) AddTorrent(t *p2p.Torrent) error {
	var hashesBlob bytes.Buffer
	for _, hash := range t.PieceHashes {
		hashesBlob.Write(hash[:])
	}

	bitfield := t.OurBitfield
	if bitfield == nil {
		bitfield = make([]byte, (len(t.PieceHashes)+7)/8)
	}

	_, err := s.db.Exec(`
		INSERT INTO torrents (info_hash, name, length, piece_length, piece_hashes, announce, status, bytes_downloaded, bitfield)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(info_hash) DO UPDATE SET
			name=excluded.name,
			announce=excluded.announce;`,
		fmt.Sprintf("%x", t.InfoHash), t.Name, t.Length, t.PieceLength, hashesBlob.Bytes(),
		t.Announce, "Stopped", 0, bitfield)

	return err
}

// LoadTorrents retrieves all torrents from the database to be managed by the daemon.
func (s *Store) LoadTorrents() (map[string]*p2p.Torrent, error) {
	rows, err := s.db.Query(`SELECT info_hash, name, length, piece_length, piece_hashes, announce, 
		status, bytes_downloaded, bitfield FROM torrents ORDER BY updated_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("failed to query torrents: %w", err)
	}
	defer rows.Close()

	torrents := make(map[string]*p2p.Torrent)
	for rows.Next() {
		var t p2p.Torrent
		var infoHashStr, name, announce, status string
		var length, pieceLength int
		var bytesDownloaded int64
		var hashesBlob, bitfieldBlob []byte

		if err := rows.Scan(&infoHashStr, &name, &length, &pieceLength, &hashesBlob, &announce,
			&status, &bytesDownloaded, &bitfieldBlob); err != nil {
			log.Printf("Error scanning torrent row: %v", err)
			continue
		}

		infoHashBytes, _ := hex.DecodeString(infoHashStr)
		copy(t.InfoHash[:], infoHashBytes)
		t.Name = name
		t.Length = length
		t.PieceLength = pieceLength
		t.Announce = announce
		t.Status = "Stopped" // All torrents start as "Stopped"
		t.State = p2p.StatePaused
		t.BytesDownloaded = bytesDownloaded

		const hashLen = 20
		numHashes := len(hashesBlob) / hashLen
		t.PieceHashes = make([][20]byte, numHashes)
		for i := 0; i < numHashes; i++ {
			copy(t.PieceHashes[i][:], hashesBlob[i*hashLen:(i+1)*hashLen])
		}

		// Set bitfield
		t.OurBitfield = make(bitfield.Bitfield, len(bitfieldBlob))
		copy(t.OurBitfield, bitfieldBlob)

		torrents[infoHashStr] = &t
	}
	return torrents, nil
}

// UpdateTorrentState updates the full state of a torrent in the database.
func (s *Store) UpdateTorrentProgress(t *p2p.Torrent) error {
	status, downloaded, _ := t.GetStatus()
	t.Mu.RLock()
	bitfield := t.OurBitfield
	state := t.State
	t.Mu.RUnlock()

	_, err := s.db.Exec(`
		UPDATE torrents SET status = ?, bytes_downloaded = ?, bitfield = ?, state = ?, updated_at = CURRENT_TIMESTAMP
		WHERE info_hash = ?`,
		status, downloaded, bitfield, state, fmt.Sprintf("%x", t.InfoHash))

	return err
}

// RemoveTorrent removes a torrent from the database.
func (s *Store) RemoveTorrent(infoHashStr string) error {
	res, err := s.db.Exec("DELETE FROM torrents WHERE info_hash = ?", infoHashStr)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("torrent not found in database")
	}
	return nil
}

// Close gracefully closes the database connection.
func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
