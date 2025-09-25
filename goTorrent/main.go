package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"path/filepath"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/api"
	"github.com/Yashh56/GoTorrent/pkg/daemon"
)

func main() {
	var (
		port   = flag.String("port", "5000", "Port to listen on")
		dbPath = flag.String("db", "./torrents.db", "Path to SQLite database file")
		help   = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	if *help {
		fmt.Println("GoTorrent Daemon Server")
		fmt.Println("=======================")
		fmt.Println("Usage: daemon [options]")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  daemon                    # Start on default port 12345")
		fmt.Println("  daemon -port 9999        # Start on port 9999")
		fmt.Println("  daemon -db /tmp/tor.db   # Use custom database location")
		return
	}

	dbDir := filepath.Dir(*dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	log.Printf("Initializing GoTorrent daemon...")
	log.Printf("Database: %s", *dbPath)

	server, err := daemon.NewServer(*dbPath)
	if err != nil {
		log.Fatalf("Failed to start daemon server: %v", err)
	}

	go func() {
		rpc.Register(daemonServer)
		listener, err := net.Listen("tcp", "localhost:5000")
		if err != nil {
			log.Fatalf("RPC Failed to listen: %v", err)
		}
		log.Println("GoTorrent RPC server started. Listening on localhost:5000")
		rpc.Accept(listener)
	}()

	apiServer := api.NewServer(daemonServer)

	go func() {
		ticker := time.NewTicker(1 * time.Second) // Push updates every second
		defer ticker.Stop()
		for range ticker.C {
			apiServer.BroadcastProgress()
		}
	}()

	log.Println("GoTorrent API server started. Listening on http://localhost:8080")
	if err := http.ListenAndServe(":8080", apiServer.Router()); err != nil {
		log.Fatalf("API Failed to listen: %v", err)
	}
}
