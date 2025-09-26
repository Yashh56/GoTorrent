package main

import (
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/Yashh56/GoTorrent/pkg/daemon"
)

func printUsage() {
	fmt.Println("Usage: gotorrent <command> [argument]")
	fmt.Println("\nAvailable Commands:")
	fmt.Println("  add <torrent-file or magnet-link>   Adds a new torrent to the daemon.")
	fmt.Println("  list                                Lists all torrents managed by the daemon.")
	fmt.Println("  pause <info-hash>                   Pauses a downloading torrent.")
	fmt.Println("  resume <info-hash>                  Resumes a paused torrent.")
	fmt.Println("  remove <info-hash>                  Removes a torrent.")
	fmt.Println("  status                              Shows daemon statistics.")
}

func connectToDaemon() (*rpc.Client, error) {
	ports := []string{"5000", "9999"}

	for _, port := range ports {
		client, err := rpc.Dial("tcp", "localhost:"+port)
		if err == nil {
			return client, nil
		}
	}

	return nil, fmt.Errorf("failed to connect to GoTorrent daemon on ports %v. Is it running?", ports)
}

func handleAdd(client *rpc.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("'add' command requires a torrent file or magnet link.")
	}

	pathOrMagnet := args[0]
	rpcArgs := &daemon.AddTorrentArgs{PathOrMagnet: pathOrMagnet}
	var reply daemon.AddTorrentReply

	fmt.Printf("Adding torrent: %s\n", pathOrMagnet)

	err := client.Call("Server.AddTorrent", rpcArgs, &reply)
	if err != nil {
		log.Fatalf("Error adding torrent: %v", err)
	}

	fmt.Printf("Successfully added torrent: %s\n", reply.Name)
	fmt.Printf("Info Hash: %s\n", reply.InfoHash)
	fmt.Println("Use 'gotorrent list' to check download progress.")
}

func handleList(client *rpc.Client) {
	var reply daemon.ListTorrentsReply
	err := client.Call("Server.ListTorrents", &struct{}{}, &reply)
	if err != nil {
		log.Fatalf("Error listing torrents: %v", err)
	}

	if len(reply.Torrents) == 0 {
		fmt.Println("No active torrents.")
		fmt.Println("Use 'gotorrent add <torrent-file>' to add a new torrent.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSIZE (MB)\tPROGRESS\tSTATUS\tPEERS\tINFO HASH")
	fmt.Fprintln(w, "----\t---------\t--------\t------\t-----\t---------")

	for _, t := range reply.Torrents {
		sizeMB := float64(t.TotalLength) / (1024 * 1024)
		var progress float64
		if t.TotalLength > 0 {
			progress = float64(t.BytesDownloaded) / float64(t.TotalLength) * 100
		} else if t.Status == "Completed" {
			progress = 100
		}

		name := t.Name
		if len(name) > 30 {
			name = name[:27] + "..."
		}

		infoHash := t.InfoHash
		if len(infoHash) > 16 {
			infoHash = infoHash[:13] + "..."
		}

		status := t.Status
		switch {
		case strings.Contains(status, "Completed"):
			status = "✓ " + status
		case strings.Contains(status, "Failed"):
			status = "✗ " + status
		case strings.Contains(status, "Downloading"):
			status = "↓ " + status
		case strings.Contains(status, "Paused"):
			status = "⏸ " + status
		}

		fmt.Fprintf(w, "%s\t%.2f\t%.2f%%\t%s\t%d\t%s\n",
			name, sizeMB, progress, status, t.ActivePeers, infoHash)
	}
	w.Flush()
}

func handlePause(client *rpc.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("'pause' command requires an info-hash.")
	}

	infoHash := args[0]
	rpcArgs := &daemon.PauseResumeArgs{InfoHash: infoHash}

	err := client.Call("Server.PauseTorrent", rpcArgs, &struct{}{})
	if err != nil {
		log.Fatalf("Error pausing torrent: %v", err)
	}

	fmt.Printf("Successfully paused torrent: %s\n", infoHash)
	fmt.Println("Use 'gotorrent resume <info-hash>' to resume the download.")
}

func handleResume(client *rpc.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("'resume' command requires an info-hash.")
	}

	infoHash := args[0]
	rpcArgs := &daemon.PauseResumeArgs{InfoHash: infoHash}

	err := client.Call("Server.ResumeTorrent", rpcArgs, &struct{}{})
	if err != nil {
		log.Fatalf("Error resuming torrent: %v", err)
	}

	fmt.Printf("Successfully resumed torrent: %s\n", infoHash)
	fmt.Println("Use 'gotorrent list' to check download progress.")
}

func handleRemove(client *rpc.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("'remove' command requires an info-hash.")
	}

	infoHash := args[0]
	rpcArgs := &daemon.RemoveTorrentArgs{
		InfoHash:   infoHash,
		DeleteData: true,
	}

	err := client.Call("Server.RemoveTorrent", rpcArgs, &struct{}{})
	if err != nil {
		log.Fatalf("Error removing torrent: %v", err)
	}

	fmt.Printf("Successfully removed torrent: %s\n", infoHash)
}

func handleStatus(client *rpc.Client) {
	// First get the torrent list
	var reply daemon.ListTorrentsReply
	err := client.Call("Server.ListTorrents", &struct{}{}, &reply)
	if err != nil {
		log.Fatalf("Error getting daemon status: %v", err)
	}

	fmt.Println("=== GoTorrent Daemon Status ===")
	fmt.Printf("Total Torrents: %d\n", len(reply.Torrents))

	if len(reply.Torrents) == 0 {
		fmt.Println("No active torrents.")
		return
	}

	// Count by status
	statusCounts := make(map[string]int)
	var totalSize, totalDownloaded int64
	var activePeers int

	for _, t := range reply.Torrents {
		statusCounts[t.Status]++
		totalSize += int64(t.TotalLength)
		totalDownloaded += t.BytesDownloaded
		activePeers += t.ActivePeers
	}

	fmt.Printf("Active Peers: %d\n", activePeers)
	fmt.Printf("Total Size: %.2f GB\n", float64(totalSize)/(1024*1024*1024))
	fmt.Printf("Downloaded: %.2f GB (%.2f%%)\n",
		float64(totalDownloaded)/(1024*1024*1024),
		float64(totalDownloaded)/float64(totalSize)*100)

	fmt.Println("\nBy Status:")
	for status, count := range statusCounts {
		fmt.Printf("  %s: %d\n", status, count)
	}
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	client, err := connectToDaemon()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "add":
		handleAdd(client, args)
	case "list":
		handleList(client)
	case "pause":
		handlePause(client, args)
	case "resume":
		handleResume(client, args)
	case "remove":
		handleRemove(client, args)
	case "status":
		handleStatus(client)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}
