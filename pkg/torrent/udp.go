package torrent

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/peers"
)

const (
	protocolID        = 0x41727101980 // Correct protocol ID for BitTorrent UDP tracker
	actionConnect     = 0
	actionAnnounce    = 1
	actionScrape      = 2
	actionError       = 3
	announceEventNone = 0
	maxRetries        = 3 // Reduced retries for faster fallback
)

// Enhanced diagnostic function to test DNS resolution
func testDNSResolution(hostname string) error {
	fmt.Printf("Testing DNS resolution for: %s\n", hostname)

	// Try to resolve the hostname
	ips, err := net.LookupHost(hostname)
	if err != nil {
		fmt.Printf("DNS lookup failed: %v\n", err)
		return err
	}

	fmt.Printf("DNS resolution successful. IPs found: %v\n", ips)
	return nil
}

// Test connectivity to a host:port
func testConnectivity(host string, port string) error {
	fmt.Printf("Testing connectivity to %s:%s\n", host, port)

	conn, err := net.DialTimeout("udp", net.JoinHostPort(host, port), 5*time.Second)
	if err != nil {
		fmt.Printf("Connectivity test failed: %v\n", err)
		return err
	}
	defer conn.Close()

	fmt.Printf("Connectivity test successful\n")
	return nil
}

// Enhanced sendAndReceive with better error reporting
func sendAndReceive(conn *net.UDPConn, req []byte, buf []byte) (int, error) {
	var finalErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		// Calculate timeout with exponential backoff: 5 * (2^attempt) seconds
		timeout := time.Duration(5*(1<<uint(attempt))) * time.Second
		fmt.Printf("Attempt %d/%d with timeout %v\n", attempt+1, maxRetries, timeout)

		// Set deadline for this attempt
		deadline := time.Now().Add(timeout)
		conn.SetDeadline(deadline)

		// Send the request
		_, err := conn.Write(req)
		if err != nil {
			finalErr = fmt.Errorf("write failed on attempt %d: %w", attempt+1, err)
			fmt.Printf("Send failed: %v\n", err)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}

		// Wait for the response
		bytesRead, err := conn.Read(buf)
		if err != nil {
			finalErr = fmt.Errorf("read failed on attempt %d: %w", attempt+1, err)
			fmt.Printf("Receive failed: %v\n", err)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}

		// Success! Clear the deadline and return
		conn.SetDeadline(time.Time{})
		fmt.Printf("Request successful, received %d bytes\n", bytesRead)
		return bytesRead, nil
	}

	return 0, fmt.Errorf("all %d UDP retries failed, last error: %w", maxRetries, finalErr)
}

func requestPeersUDP(u *url.URL, tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
	fmt.Printf("Starting UDP tracker request to: %s\n", u.Host)

	// Extract host and port for diagnostics
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		// If no port specified, assume default port 80
		host = u.Host
		port = "80"
	}

	// Step 1: Test DNS resolution
	if err := testDNSResolution(host); err != nil {
		return nil, fmt.Errorf("DNS resolution failed for %s: %w", host, err)
	}

	// Step 2: Test basic connectivity
	if err := testConnectivity(host, port); err != nil {
		fmt.Printf("Warning: Connectivity test failed, but proceeding anyway: %v\n", err)
	}

	// Step 3: Resolve UDP address
	addr, err := net.ResolveUDPAddr("udp", u.Host)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve UDP address %s: %w", u.Host, err)
	}
	fmt.Printf("Resolved UDP address: %s\n", addr.String())

	// Step 4: Create UDP connection
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial UDP %s: %w", addr, err)
	}
	defer conn.Close()
	fmt.Printf("UDP connection established\n")

	// Step 5: Connect Phase
	fmt.Printf("Starting connect phase...\n")
	transactionID := generateTransactionID()
	connectReq := buildConnectRequest(transactionID)
	buf := make([]byte, 2048)

	n, err := sendAndReceive(conn, connectReq, buf)
	if err != nil {
		return nil, fmt.Errorf("connect request failed: %w", err)
	}

	connectionID, err := parseConnectResponse(buf[:n], transactionID)
	if err != nil {
		return nil, fmt.Errorf("connect response parsing failed: %w", err)
	}
	fmt.Printf("Connect successful, connection ID: 0x%016x\n", connectionID)

	// Step 6: Announce Phase
	fmt.Printf("Starting announce phase...\n")
	transactionID = generateTransactionID()
	announceReq := buildAnnounceRequest(connectionID, transactionID, tf, peerID, 6881)

	n, err = sendAndReceive(conn, announceReq, buf)
	if err != nil {
		return nil, fmt.Errorf("announce request failed: %w", err)
	}

	peersList, err := parseAnnounceResponse(buf[:n], transactionID)
	if err != nil {
		return nil, fmt.Errorf("announce response parsing failed: %w", err)
	}

	fmt.Printf("Announce successful, found %d peers\n", len(peersList))
	return peersList, nil
}

// Alternative tracker URLs for fallback
var fallbackTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://9.rarbg.to:2710/announce",
	"udp://tracker.coppersurfer.tk:6969/announce",
	"udp://exodus.desync.com:6969/announce",
	"udp://tracker.torrent.eu.org:451/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.tiny-vps.com:6969/announce",
}

// RequestPeersUDPWithFallback tries the original tracker and fallbacks
func RequestPeersUDPWithFallback(tf *TorrentFile, peerID [20]byte) ([]peers.Peer, error) {
	// Try original tracker first
	u, err := url.Parse(tf.Announce)
	if err != nil {
		return nil, fmt.Errorf("failed to parse original tracker URL: %w", err)
	}

	if u.Scheme == "udp" {
		fmt.Printf("Trying original tracker: %s\n", tf.Announce)
		peers, err := requestPeersUDP(u, tf, peerID)
		if err == nil {
			return peers, nil
		}
		fmt.Printf("Original tracker failed: %v\n", err)
	}

	// Try fallback trackers
	fmt.Printf("Trying fallback trackers...\n")
	for i, trackerURL := range fallbackTrackers {
		fmt.Printf("Trying fallback %d/%d: %s\n", i+1, len(fallbackTrackers), trackerURL)

		u, err := url.Parse(trackerURL)
		if err != nil {
			fmt.Printf("Invalid fallback URL: %v\n", err)
			continue
		}

		peers, err := requestPeersUDP(u, tf, peerID)
		if err == nil {
			fmt.Printf("Fallback tracker successful: %s\n", trackerURL)
			return peers, nil
		}
		fmt.Printf("Fallback tracker failed: %v\n", err)
	}

	return nil, fmt.Errorf("all UDP trackers failed")
}

func generateTransactionID() uint32 {
	var b [4]byte
	_, err := rand.Read(b[:])
	if err != nil {
		return uint32(time.Now().UnixNano() & 0xFFFFFFFF)
	}
	return binary.BigEndian.Uint32(b[:])
}

func buildConnectRequest(transactionID uint32) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, uint64(protocolID))
	binary.Write(buf, binary.BigEndian, uint32(actionConnect))
	binary.Write(buf, binary.BigEndian, transactionID)
	return buf.Bytes()
}

func parseConnectResponse(data []byte, expectedTransactionID uint32) (uint64, error) {
	if len(data) < 8 {
		return 0, errors.New("connect response too short (minimum 8 bytes required)")
	}

	action := binary.BigEndian.Uint32(data[0:4])
	transactionID := binary.BigEndian.Uint32(data[4:8])

	if action == actionError {
		if len(data) > 8 {
			errorMsg := string(data[8:])
			return 0, fmt.Errorf("tracker error: %s", errorMsg)
		}
		return 0, errors.New("tracker returned error (no message)")
	}

	if action != actionConnect {
		return 0, fmt.Errorf("invalid action in connect response: got %d, expected %d", action, actionConnect)
	}

	if transactionID != expectedTransactionID {
		return 0, fmt.Errorf("transaction ID mismatch: got %d, expected %d", transactionID, expectedTransactionID)
	}

	if len(data) < 16 {
		return 0, errors.New("connect response too short for connection ID (16 bytes required)")
	}

	connectionID := binary.BigEndian.Uint64(data[8:16])
	return connectionID, nil
}

func buildAnnounceRequest(connectionID uint64, transactionID uint32, tf *TorrentFile, peerID [20]byte, port uint16) []byte {
	buf := new(bytes.Buffer)

	binary.Write(buf, binary.BigEndian, connectionID)
	binary.Write(buf, binary.BigEndian, uint32(actionAnnounce))
	binary.Write(buf, binary.BigEndian, transactionID)
	binary.Write(buf, binary.BigEndian, tf.InfoHash)
	binary.Write(buf, binary.BigEndian, peerID)
	binary.Write(buf, binary.BigEndian, uint64(0))                 // downloaded
	binary.Write(buf, binary.BigEndian, uint64(tf.Length))         // left
	binary.Write(buf, binary.BigEndian, uint64(0))                 // uploaded
	binary.Write(buf, binary.BigEndian, uint32(announceEventNone)) // event
	binary.Write(buf, binary.BigEndian, uint32(0))                 // IP address
	binary.Write(buf, binary.BigEndian, generateKey())             // key
	binary.Write(buf, binary.BigEndian, int32(-1))                 // num_want
	binary.Write(buf, binary.BigEndian, port)                      // port

	return buf.Bytes()
}

func parseAnnounceResponse(data []byte, expectedTransactionID uint32) ([]peers.Peer, error) {
	if len(data) < 8 {
		return nil, errors.New("announce response too short (minimum 8 bytes required)")
	}

	action := binary.BigEndian.Uint32(data[0:4])
	transactionID := binary.BigEndian.Uint32(data[4:8])

	if action == actionError {
		if len(data) > 8 {
			errorMsg := string(data[8:])
			return nil, fmt.Errorf("tracker error: %s", errorMsg)
		}
		return nil, errors.New("tracker returned error (no message)")
	}

	if action != actionAnnounce {
		return nil, fmt.Errorf("invalid action in announce response: got %d, expected %d", action, actionAnnounce)
	}

	if transactionID != expectedTransactionID {
		return nil, fmt.Errorf("transaction ID mismatch: got %d, expected %d", transactionID, expectedTransactionID)
	}

	if len(data) < 20 {
		return nil, errors.New("announce response too short for announce data (20 bytes required)")
	}

	interval := binary.BigEndian.Uint32(data[8:12])
	leechers := binary.BigEndian.Uint32(data[12:16])
	seeders := binary.BigEndian.Uint32(data[16:20])

	fmt.Printf("UDP Tracker Response - Interval: %ds, Seeders: %d, Leechers: %d\n",
		interval, seeders, leechers)

	peersData := data[20:]
	return peers.UnmarshalPeers(peersData)
}

func generateKey() uint32 {
	var b [4]byte
	_, err := rand.Read(b[:])
	if err != nil {
		return uint32(time.Now().UnixNano() & 0xFFFFFFFF)
	}
	return binary.BigEndian.Uint32(b[:])
}
