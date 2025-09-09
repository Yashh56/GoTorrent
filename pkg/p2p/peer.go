package p2p

import (
	"net"
	"strconv"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/tracker"
)

type Peer struct {
	Conn     net.Conn
	Choked   bool
	Bitfield []byte
	ID       [20]byte
	Address  string
}

func New(peerInfo tracker.Peer, ourPeerID, infoHash [20]byte) (*Peer, error) {
	address := net.JoinHostPort(peerInfo.IP.String(), strconv.Itoa(int(peerInfo.Port)))

	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return nil, err
	}

	conn.SetDeadline(time.Now().Add(5 * time.Second))
	defer conn.SetDeadline(time.Time{})

	handshake, err := completeHandshake(conn, infoHash, ourPeerID)

	if err != nil {
		return nil, err
	}
	return &Peer{
		Conn:    conn,
		Choked:  true,
		ID:      handshake.PeerID,
		Address: address,
	}, nil
}

func (p *Peer) Close() error {
	return p.Conn.Close()
}
