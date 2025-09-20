package main

import (
	"log"
	"net"
	"net/rpc"

	"github.com/Yashh56/GoTorrent/pkg/daemon"
)

func main() {
	server := daemon.NewServer()
	rpc.Register(server)

	listener, err := net.Listen("tcp", "localhost:12345")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()

	log.Println("GoTorrent daemon started. Listening on localhost:12345")
	rpc.Accept(listener)
}
