package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Yashh56/GoTorrent/pkg/torrent"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: program <inPath> [outPath]")
		os.Exit(1)
	}

	inPath := os.Args[1]

	outPath := ""
	if len(os.Args) > 2 {
		outPath = os.Args[2]
	}
	tf, err := torrent.Open(inPath)
	if err != nil {
		log.Fatal(err)
	}
	if len(outPath) == 0 {

		err = tf.DownloadToFile("")
		if err != nil {
			log.Fatal(err)
		}
	} else {

		err = tf.DownloadToFile(outPath)
		if err != nil {
			log.Fatal(err)
		}

	}
}
