package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	// "time"
)

func genPeerId() string {
	peerID := make([]byte, 20)

	copy(peerID, []byte("-GO0001-"))

	_, err := rand.Read(peerID[8:])
	if err != nil {
		panic(err)
	}
	return string(peerID)
}

type PieceOutput struct {
	Piece  []byte `json:"piece"`
	Offset int    `json:"offset"`
}

func handleConnection(conn net.Conn, torrentFile *TorrentFile) {
	peerId := genPeerId()
	// reader := bufio.NewReader(conn)
	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	defer conn.Close()
	fmt.Println("Handling connection from ", conn.RemoteAddr())

	handShake := map[string]interface{}{
		"pstrlen":   19,
		"pstr":      "BitTorrent protocol",
		"reserved":  "0000000000000000",
		"info_hash": "d2474e86c95b19b8bcfdb92bc12c9d44667cfa36",
		"peer_id":   peerId,
	}

	fmt.Println("Me: Sending handshake to leecher")
	encoder.Encode(&handShake)

	bitField := make([]byte, torrentFile.PieceCount)
	for i := range bitField {
		bitField[i] = 1
	}
	encoder.Encode(bitField)

	for {
		var piecesReq []int

		var pieces []PieceOutput

		decoder.Decode(&piecesReq)

		fmt.Println("Client: Requesting for piece - ", piecesReq)

		for _, pieceOffset := range piecesReq {

			if pieceOffset > torrentFile.PieceCount {
				panic("Out of index")
			}

			piece, err := getPiece(torrentFile.Name, pieceOffset)
			fmt.Println("got piece", string(piece))

			if err != nil {
				panic(err)
			}
			pieces = append(pieces, PieceOutput{piece, pieceOffset})
		}
		fmt.Println("Me: Sending pieces: ", len(pieces))
		encoder.Encode(pieces)
		// time.Sleep(10 * time.Second)
		break
	}

}
