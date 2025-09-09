package p2p

import (
	"bytes"
	"fmt"
	"io"
)

type Handshake struct {
	Pstr     string
	InfoHash [20]byte
	PeerID   [20]byte
}

func (h *Handshake) Serialize() []byte {
	buf := make([]byte, 49+len(h.Pstr))
	buf[0] = byte(len(h.Pstr))
	curr := 1
	curr += copy(buf[curr:], []byte(h.Pstr))
	curr += copy(buf[curr:], make([]byte, 8))
	curr += copy(buf[curr:], h.InfoHash[:])
	curr += copy(buf[curr:], h.PeerID[:])
	return buf
}

func ReadHandshake(r io.Reader) (*Handshake, error) {
	pstrlenBuf := make([]byte, 1)
	_, err := io.ReadFull(r, pstrlenBuf)
	if err != nil {
		return nil, err
	}
	pstrlen := int(pstrlenBuf[0])
	if pstrlen == 0 {
		return nil, fmt.Errorf("pstrlen cannot be 0")
	}
	handshakeBuf := make([]byte, 48+pstrlen)
	_, err = io.ReadFull(r, handshakeBuf)
	if err != nil {
		return nil, err
	}

	var infoHash, peerID [20]byte
	pstr := string(handshakeBuf[0:pstrlen])

	copy(infoHash[:], handshakeBuf[pstrlen+8:pstrlen+8+20])
	copy(peerID[:], handshakeBuf[pstrlen+8+20:])

	return &Handshake{
		Pstr:     pstr,
		InfoHash: infoHash,
		PeerID:   peerID,
	}, nil
}

func completeHandshake(conn io.ReadWriter, infohash, peerID [20]byte) (*Handshake, error) {
	myHandshake := Handshake{
		Pstr:     "BitTorrent protocol",
		InfoHash: infohash,
		PeerID:   peerID,
	}
	_, err := conn.Write(myHandshake.Serialize())
	if err != nil {
		return nil, err
	}
	peerHandshake, err := ReadHandshake(conn)
	if err != nil {
		return nil, err
	}

	if !bytes.Equal(peerHandshake.InfoHash[:], infohash[:]) {
		return nil, fmt.Errorf("expected infoHash %x but got %x", infohash, peerHandshake.InfoHash)
	}
	return peerHandshake, nil
}
