package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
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
	fmt.Println("Response recieved from server  - ", string(body))

	var peerJson PeerJson
	err = json.Unmarshal(body, &peerJson)

	if err != nil {
		panic(err)
	}

	fmt.Println("List of all the peers - ", peerJson.Peers)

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
	fmt.Println("Response recieved from server  - ", string(body))

	var torrentJson TorrentJson
	err = json.Unmarshal(body, &torrentJson)

	if err != nil {
		panic(err)
	}

	fmt.Println("List of all the peers - ", torrentJson.TorrentFile)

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

	peer := peers[0]

	conn, err := net.Dial("tcp", peer.Ip+":"+peer.Port)

	if err != nil {
		panic(err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	handShake, _ := reader.ReadString('\n')
	fmt.Println(strings.TrimSpace(handShake))

	conn.Write([]byte("Hello from client\n"))

	res, err := reader.ReadString('\n')
	if err != nil {
		panic(err)
	}

	res = strings.TrimSpace(res)
	fmt.Println(res)

	if err != nil {
		panic(err)
	}

	res, _ = reader.ReadString('\n')
	fmt.Println(res)

	var userResponse string
	fmt.Scanln(&userResponse)

	conn.Write([]byte(userResponse + "\n"))

	res, _ = reader.ReadString('\n')
	fmt.Println(res)

	// src := rand.NewSource(time.Now().UnixNano())
	// r := rand.New(src)
	// randNum := r.Intn(int(torrentFile.PieceCount))
	randNum := 1

	fmt.Println("Client:  asking user for peice - ", randNum)
	conn.Write([]byte(strconv.Itoa(randNum) + "\n"))

	filePath := torrentFile.Name

	buf := make([]byte, PIECE_SIZE)
	n, err := reader.Read(buf)
	if err != nil {
		panic(err)
	}

	shaOfPiece := torrentFile.Pieces[randNum*64 : (randNum+1)*64]
	newSha := sha256.Sum256(buf[:n])

	fmt.Println("SHA prev, new - ", shaOfPiece, " ", hex.EncodeToString(newSha[:]))

	if shaOfPiece != hex.EncodeToString(newSha[:]) {
		fmt.Println("are mdc galat file send kriba hein")
		conn.Close()
		return
	}

	file, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	file.WriteAt(buf[:n], int64(randNum*PIECE_SIZE))

}
