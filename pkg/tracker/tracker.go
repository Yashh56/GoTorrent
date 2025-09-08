package tracker

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/torrent"
	"github.com/jackpal/bencode-go"
)

type Peer struct {
	IP   net.IP
	Port uint16
}

type bencodeTrackerResp struct {
	Interval int    `bencode:"interval"`
	Peers    string `bencode:"peers"`
}

func buildTrackerURL(tf *torrent.TorrentFile, peerID [20]byte, port uint16) (string, error) {
	base, err := url.Parse(tf.Announce)
	if err != nil {
		return "", err
	}

	params := url.Values{
		"info_hash":  []string{string(tf.InfoHash[:])},
		"peer_id":    []string{string(peerID[:])},
		"port":       []string{strconv.Itoa(int(port))},
		"uploaded":   []string{"0"},
		"downloaded": []string{"0"},
		"left":       []string{strconv.Itoa(tf.Length)},
		"compact":    []string{"1"},
	}
	base.RawQuery = params.Encode()

	return base.String(), nil
}

func RequestPeers(tf *torrent.TorrentFile, peerID [20]byte) ([]Peer, error) {
	port := uint16(6881)

	trackerURL, err := buildTrackerURL(tf, peerID, port)
	if err != nil {
		return nil, err
	}
	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Get(trackerURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tracker request failed with status: %s", resp.Status)
	}

	trackerResp := bencodeTrackerResp{}
	err = bencode.Unmarshal(resp.Body, &trackerResp)
	if err != nil {
		return nil, err
	}

	return UnmarshalPeers([]byte(trackerResp.Peers))
}

func UnmarshalPeers(peersBin []byte) ([]Peer, error) {
	const peerSize = 6
	numPeers := len(peersBin) / peerSize
	if len(peersBin)%peerSize != 0 {
		return nil, fmt.Errorf("Received MalFormed Peers")
	}

	peers := make([]Peer, numPeers)
	for i := 0; i < numPeers; i++ {
		offSet := i * peerSize
		peers[i].IP = net.IP(peersBin[offSet : offSet+4])
		peers[i].Port = binary.BigEndian.Uint16([]byte(peersBin[offSet+4 : offSet+6]))
	}

	return peers, nil
}
