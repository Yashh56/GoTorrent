package p2p

import (
	"encoding/binary"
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

func (p *Peer) SendUnchoke() error {
	msg := Message{
		ID: MsgUnChoke,
	}
	_, err := p.Conn.Write(msg.Serialize())
	return err
}

func (p *Peer) SendInterested() error {
	msg := Message{
		ID: MsgInterested,
	}
	_, err := p.Conn.Write(msg.Serialize())
	return err
}

func (p *Peer) SendRequest(index, begin, length int) error {
	payload := make([]byte, 12)
	binary.BigEndian.PutUint32(payload[0:4], uint32(index))
	binary.BigEndian.PutUint32(payload[4:8], uint32(begin))
	binary.BigEndian.PutUint32(payload[8:12], uint32(length))
	msg := Message{ID: MsgRequest, Payload: payload}
	_, err := p.Conn.Write(msg.Serialize())
	return err
}

func (p *Peer) Close() error {
	return p.Conn.Close()
}
