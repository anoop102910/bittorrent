package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	// "math/rand"
	"net"
	"os"
	"strconv"
	"strings"
	// "time"
)

type TorrentFile struct {
	Name       string `json:"name"`
	PieceCount int    `json:"pieceCount"`
	Pieces     string `json:"pieces"`
}

const PIECE_SIZE = 1024 * 10

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)

	handleshaeke, err := reader.ReadString('\n')
	fmt.Println(handleshaeke)
	handleshaeke2, err := reader.ReadString('\n')
	fmt.Println(handleshaeke2)

	conn.Write([]byte("Hello from client\n"))

	var fileName string
	fmt.Print("Enter the file name to fetch: ")
	fmt.Scanln(&fileName)

	conn.Write([]byte(fileName + "\n"))

	// read the torrent file
	res, err := reader.ReadString('\n')
	if err != nil {
		panic(err)
	}

	res = strings.TrimSpace(res)
	fmt.Println(res)

	var torrentFile TorrentFile
	err = json.Unmarshal([]byte(res), &torrentFile)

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
