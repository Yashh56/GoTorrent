package main

import (
	"log"
	"net"
	"net/http"
	"net/rpc"
	"time"

	"github.com/Yashh56/GoTorrent/pkg/api"
	"github.com/Yashh56/GoTorrent/pkg/daemon"
)

func main() {
	apiServer := api.NewServer(nil)

	dbPath := "gotorrent.db"
	daemonServer, err := daemon.NewServer(dbPath, apiServer)
	if err != nil {
		log.Fatalf("Failed to start daemon server: %v", err)
	}

	apiServer.SetDaemon(daemonServer)

	go func() {
		rpc.Register(daemonServer)
		listener, err := net.Listen("tcp", "localhost:5000") // Changed port for clarity
		if err != nil {
			log.Fatalf("RPC Failed to listen: %v", err)
		}
		log.Println("GoTorrent RPC server started. Listening on localhost:5000")
		rpc.Accept(listener)
	}()

	go func() {
		ticker := time.NewTicker(1 * time.Second)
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
