package main

import (
	"log"
	"os"

	"github.com/Yashh56/GoTorrent/pkg/torrent"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("Usage: %s <input path> <output path>", os.Args[0])
	}
	inPath := os.Args[1]
	outPath := os.Args[2]

	tf, err := torrent.Open(inPath)
	if err != nil {
		log.Fatal(err)
	}

	err = tf.DownloadToFile(outPath)
	if err != nil {
		log.Fatal(err)
	}
}
