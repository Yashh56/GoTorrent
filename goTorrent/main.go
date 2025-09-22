package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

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
		log.Fatalf("Failed to initialize daemon: %v", err)
	}

	err = rpc.Register(server)
	if err != nil {
		log.Fatalf("Failed to register RPC server: %v", err)
	}

	listener, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		log.Fatalf("Failed to start listener on port %s: %v", *port, err)
	}

	log.Printf("GoTorrent daemon started successfully!")
	log.Printf("Listening on port: %s", *port)
	log.Printf("Database path: %s", *dbPath)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Ready to accept RPC connections...")
		log.Println("Use the command client to interact with the daemon:")
		log.Printf("  gotorrent add <torrent-file>")
		log.Printf("  gotorrent list")
		log.Printf("  gotorrent pause <info-hash>")
		log.Printf("  gotorrent resume <info-hash>")
		log.Printf("  gotorrent remove <info-hash>")
		log.Printf("  gotorrent status")

		for {
			conn, err := listener.Accept()
			if err != nil {
				log.Printf("Failed to accept connection: %v", err)
				continue
			}

			log.Printf("New RPC connection from: %s", conn.RemoteAddr())
			go rpc.ServeConn(conn)
		}
	}()

	sig := <-sigChan
	log.Printf("Received signal: %v", sig)
	log.Println("Shutting down daemon...")

	listener.Close()

	log.Println("GoTorrent daemon stopped.")
}
