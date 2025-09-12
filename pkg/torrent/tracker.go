package torrent

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/peers"
	"github.com/jackpal/bencode-go"
)

type bencodeTrackerResp struct {
	Interval int    `bencode:"interval"`
	Peers    string `bencode:"peers"`
}

func buildTrackerURL(tf *TorrentFile, peerID [20]byte, port uint16) (string, error) {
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

func RequestPeers(tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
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

	return peers.UnmarshalPeers([]byte(trackerResp.Peers))
}
