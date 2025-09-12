package peers

import (
	"encoding/binary"
	"fmt"
	"net"
)

type Peer struct {
	IP   net.IP
	Port uint16
}

func UnmarshalPeers(peersBin []byte) ([]Peer, error) {
	const peerSize = 6
	numPeers := len(peersBin) / peerSize
	if len(peersBin)%peerSize != 0 {
		return nil, fmt.Errorf("Received MalFormed Peers")
	}

	peers := make([]Peer, numPeers)
	for i := 0; i < numPeers; i++ {
		offSet := i * peerSize
		peers[i].IP = net.IP(peersBin[offSet : offSet+4])
		peers[i].Port = binary.BigEndian.Uint16([]byte(peersBin[offSet+4 : offSet+6]))
	}

	return peers, nil
}
