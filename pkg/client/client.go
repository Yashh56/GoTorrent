package client

import (
	"log"

	"github.com/Yashh56/GoTorrent/pkg/p2p"
	"github.com/Yashh56/GoTorrent/pkg/torrent"
	"github.com/Yashh56/GoTorrent/pkg/tracker"
)

type Client struct {
	TorrentFile torrent.TorrentFile
	PeerID      [20]byte
	Peers       []*p2p.Peer
}

func New(tf torrent.TorrentFile, peerID [20]byte) (*Client, error) {
	return &Client{
		TorrentFile: tf,
		PeerID:      peerID,
	}, nil
}

func (c *Client) Download() error {
	log.Println("Starting Download for ", c.TorrentFile.Name)
	peersInfo, err := tracker.RequestPeers(&c.TorrentFile, c.PeerID)
	if err != nil {
		return err
	}
	if len(peersInfo) == 0 {
		log.Println("No Peers Found.")
		return nil
	}
	log.Printf("Found %d peers", len(peersInfo))

	for _, peerInfo := range peersInfo {
		go c.startPeerSession(peerInfo)
	}
	select {}
}

func (c *Client) startPeerSession(peerInfo tracker.Peer) {
	log.Printf("Connecting to %s", peerInfo.IP.String())
	peer, err := p2p.New(peerInfo, c.PeerID, c.TorrentFile.InfoHash)
	if err != nil {
		log.Printf("Failed to connect to %s. Disconnecting. Error: %v", peerInfo.IP.String(), err)
		return
	}
	log.Printf("Connection established with %s", peer.Address)
	defer peer.Close()

	msg, err := p2p.ReadMessage(peer.Conn)
	if err != nil || msg == nil || msg.ID != p2p.MsgBitfield {
		log.Printf("Expected bitfield from %s but got something else. Disconnecting.", peer.Address)
		return
	}

	peer.Bitfield = msg.Payload
	log.Printf("Received BitField from %s", peer.Address)

	if err := peer.SendUnchoke(); err != nil {
		log.Printf("Failed to send unchoke to %s. Disconnected")
		return
	}
	if err := peer.SendInterested(); err != nil {
		log.Printf("Failed to send interested to %s. Disconnecting.", peer.Address)
		return
	}

	for {
		msg, err := p2p.ReadMessage(peer.Conn)
		if err != nil {
			log.Printf("Connection with %s lost. Error: %v", peer.Address, err)
			return
		}
		if msg == nil {
			continue
		}

		switch msg.ID {
		case p2p.MsgChoke:
			peer.Choked = true
		case p2p.MsgUnChoke:
			peer.Choked = false
		case p2p.MsgPiece:
			//Todo : will implement soon
		}
	}
}
