package main

import (
	"fmt"
	"log"
	"net/rpc"
	"os"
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
}

func connectToDaemon() (*rpc.Client, error) {
	client, err := rpc.Dial("tcp", "localhost:12345")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to GoTorrent daemon. Is it running? Error: %w", err)
	}
	return client, nil
}

func handleAdd(client *rpc.Client, args []string) {
	if len(args) < 1 {
		log.Fatal("'add' command requires a torrent file or magnet link.")
	}
	pathOrMagnet := args[0]
	rpcArgs := &daemon.AddTorrentArgs{PathOrMagnet: pathOrMagnet}
	var reply daemon.AddTorrentReply
	err := client.Call("Server.AddTorrent", rpcArgs, &reply)
	if err != nil {
		log.Fatalf("Error adding torrent: %v", err)
	}
	fmt.Printf("Successfully added torrent: %s\n", reply.Name)
}

func handleList(client *rpc.Client) {
	var reply daemon.ListTorrentsReply
	err := client.Call("Server.ListTorrents", &struct{}{}, &reply)
	if err != nil {
		log.Fatalf("Error listing torrents: %v", err)
	}

	if len(reply.Torrents) == 0 {
		fmt.Println("No active torrents.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "INFOHASH\tNAME\tSIZE (MB)\tPROGRESS\tSTATUS")
	for _, t := range reply.Torrents {
		sizeMB := float64(t.TotalLength) / (1024 * 1024)
		var progress float64
		if t.TotalLength > 0 {
			progress = float64(t.BytesDownloaded) / float64(t.TotalLength) * 100
		} else if t.Status == "Completed" {
			progress = 100
		}

		fmt.Fprintf(w, "%s\t%s\t%.2f\t%.2f%%\t%s\n", t.InfoHash, t.Name, sizeMB, progress, t.Status)
	}
	w.Flush()
}

// handleControlCommand is a generic handler for pause and resume.
func handleControlCommand(client *rpc.Client, rpcMethod string, args []string, commandName string) {
	if len(args) < 1 {
		log.Fatalf("'%s' command requires an info-hash.", commandName)
	}
	infoHash := args[0]
	rpcArgs := &daemon.PauseResumeArgs{InfoHash: infoHash}
	err := client.Call(rpcMethod, rpcArgs, &struct{}{})
	if err != nil {
		log.Fatalf("Error %sing torrent: %v", commandName, err)
	}
	fmt.Printf("Request to %s torrent %s sent successfully.\n", commandName, infoHash)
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
		handleControlCommand(client, "Server.PauseTorrent", args, "pause")
	case "resume":
		handleControlCommand(client, "Server.ResumeTorrent", args, "resume")
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}
