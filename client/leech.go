package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"time"
)

type Peer struct {
	Ip       string `json:"ip"`
	Port     string `json:"port"`
	LastSeen string `json:"last_seen"`
}

type PeerJson struct {
	Peers []Peer `json:"peers"`
}

func getPeers(hash string) []Peer {
	resp, err := http.Get("http://localhost:8000/list/" + hash)

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var peerJson PeerJson
	err = json.Unmarshal(body, &peerJson)

	if err != nil {
		panic(err)
	}

	return peerJson.Peers
}

type TorrentJson struct {
	TorrentFile TorrentFile `json:"torrentFile"`
}

func getTorrentFile(hash string) TorrentFile {
	resp, err := http.Get("http://localhost:8000/torrent-file/" + hash)

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))

	var torrentJson TorrentJson
	err = json.Unmarshal(body, &torrentJson)

	if err != nil {
		panic(err)
	}

	return torrentJson.TorrentFile
}

func leech() {
	fmt.Print("Enter the file name: ")
	var name string
	fmt.Scanln(&name)

	hash := getFileHash(name)
	peers := getPeers(hash)
	torrentFile := getTorrentFile(hash)

	fmt.Println(peers)
	fmt.Println(torrentFile)

	for _, peer := range peers {
		wg.Add(1)
		go func(p Peer) {
			defer wg.Done()
			handlePeers(peer, torrentFile)
		}(peer)
	}

}

type BitHandShake struct {
	Pstrlen   int    `json:"pstrlen"`
	Pstr      string `json:"pstr"`
	Reserved  string `json:"reserved"`
	Info_hash string `json:"info_hash"`
	Peer_id   string `json:"peer_id"`
}

func verifyHandShake(bitHandShake BitHandShake) bool {
	return true
}

func handkeShake(decoder *json.Decoder) {
	var bitHandShake BitHandShake
	decoder.Decode(&bitHandShake)
	fmt.Println(bitHandShake)

	if !verifyHandShake(bitHandShake) {
		return
	}
}

func handlePeers(peer Peer, torrentFile TorrentFile) {
	fmt.Println("handlePeers")

	conn, err := net.Dial("tcp", peer.Ip+":"+peer.Port)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	fmt.Println("Connection success")

	handkeShake(decoder)

	peerBitField := make([]byte, torrentFile.PieceCount)
	decoder.Decode(&peerBitField)
	fmt.Println("peerbitfield - ", peerBitField)

	fmt.Println("Client: Here is the bitfield I have- ", string(peerBitField))

	fmt.Print("Do you want to start leeching - yes/no: ")
	var input string
	fmt.Scanln(&input)
	if input != "yes" {
		os.Exit(0)
	}
	pieceCount := torrentFile.PieceCount

	myBitField := make([]byte, pieceCount)
	var piecesReq []int
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	var i = 0
	for {
		randNum := r.Intn(int(pieceCount))
		if peerBitField[randNum] == 1 && myBitField[randNum] == 0 {
			piecesReq = append(piecesReq, randNum)
			myBitField[randNum] = 1
			i++
			if i > pieceCount/4 {
				break
			}
		}
	}

	fmt.Println("Me:  Requesting for piece 	- ", piecesReq)

	err = encoder.Encode(piecesReq)
	if err != nil {
		panic(err)
	}

	filePath := torrentFile.Name

	type PieceOutput struct {
		Piece  []byte `json:"piece"`
		Offset int    `json:"offset"`
	}
	var pieces []PieceOutput

	decoder.Decode(&pieces)

	for _, piece := range pieces {

		shaOfPiece := torrentFile.Pieces[piece.Offset*64 : (piece.Offset+1)*64]
		newSha := sha256.Sum256(piece.Piece)

		fmt.Println("SHA prev, new - ", shaOfPiece, " ", hex.EncodeToString(newSha[:]))

		if shaOfPiece != hex.EncodeToString(newSha[:]) {
			fmt.Println("Piece SHA not matched. Closing connection...")
			conn.Close()
			return
		}

		file, err := os.Create(filePath)
		if err != nil {
			panic(err)
		}
		defer file.Close()

		file.WriteAt(piece.Piece, int64(piece.Offset*PIECE_SIZE))
		time.Sleep(10 * time.Second)
	}
}
