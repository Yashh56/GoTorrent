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
	Interval       int    `bencode:"interval"`
	Peers          string `bencode:"peers"`
	FailureReason  string `bencode:"failure reason,omitempty"`
	WarningMessage string `bencode:"warning message,omitempty"`
	Complete       int    `bencode:"complete,omitempty"`   // number of seeders
	Incomplete     int    `bencode:"incomplete,omitempty"` // number of leechers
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

// RequestPeers handles both HTTP/HTTPS and UDP tracker protocols
func RequestPeers(tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
	u, err := url.Parse(tf.Announce)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tracker URL: %w", err)
	}

	switch u.Scheme {
	case "http", "https":
		return requestPeersHTTP(tf, peerID)
	case "udp":
		return RequestPeersUDPWithFallback(tf, peerID)
	default:
		return nil, fmt.Errorf("unsupported tracker protocol scheme: %s", u.Scheme)
	}
}

func requestPeersHTTP(tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
	port := uint16(6881)
	trackerURL, err := buildTrackerURL(tf, peerID, port)
	if err != nil {
		return nil, fmt.Errorf("failed to build tracker URL: %w", err)
	}

	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Get(trackerURL)
	if err != nil {
		return nil, fmt.Errorf("HTTP tracker request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tracker request failed with status: %s", resp.Status)
	}

	trackerResp := bencodeTrackerResp{}
	err = bencode.Unmarshal(resp.Body, &trackerResp)
	if err != nil {
		return nil, fmt.Errorf("failed to decode tracker response: %w", err)
	}

	// Check for tracker failure
	if trackerResp.FailureReason != "" {
		return nil, fmt.Errorf("tracker failure: %s", trackerResp.FailureReason)
	}

	// Log warning if present
	if trackerResp.WarningMessage != "" {
		fmt.Printf("Tracker warning: %s\n", trackerResp.WarningMessage)
	}

	// Optional: Log tracker stats
	if trackerResp.Complete > 0 || trackerResp.Incomplete > 0 {
		fmt.Printf("HTTP Tracker Response - Seeders: %d, Leechers: %d, Interval: %ds\n",
			trackerResp.Complete, trackerResp.Incomplete, trackerResp.Interval)
	}

	return peers.UnmarshalPeers([]byte(trackerResp.Peers))
}

// RequestPeersWithFallback tries multiple trackers if available
func RequestPeersWithFallback(tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
	// Try primary tracker first
	peersList, err := RequestPeers(tf, peerID)
	if err == nil && len(peersList) > 0 {
		return peersList, nil
	}

	// If the primary tracker fails and there are announce-list entries, try them
	if tf.AnnounceList != nil {
		for _, tierList := range tf.AnnounceList {
			for _, trackerURL := range tierList {
				trackerStr := string(trackerURL)
				if trackerStr == tf.Announce {
					continue // Skip the primary tracker we already tried
				}

				// Create a temporary TorrentFile with this tracker URL
				tempTF := *tf
				tempTF.Announce = trackerStr

				peersList, err := RequestPeers(&tempTF, peerID)
				if err == nil && len(peersList) > 0 {
					fmt.Printf("Successfully connected to fallback tracker: %s\n", trackerStr)
					return peersList, nil
				}
				fmt.Printf("Fallback tracker failed: %s, error: %v\n", trackerStr, err)
			}
		}
	}

	return nil, fmt.Errorf("all trackers failed, last error: %w", err)
}
