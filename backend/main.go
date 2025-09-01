package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
)

type TorrentFile struct {
	Name        string `json:name`
	Length      uint   `json:length`
	PieceLength uint   `json:pieceLength`
	Pieces      string `json:pieces`
}

func main() {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		return
	}
	defer listener.Close()
	fmt.Println("Listening on " + listener.Addr().String())
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err.Error())
			return
		}
		fmt.Println("Accepted connection from ", conn.RemoteAddr())
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Handling connection from ", conn.RemoteAddr())
	conn.Write([]byte("Hello from server!\n"))
	conn.Write([]byte("What do you want from me bullshit\n"))
	fmt.Println(bufio.NewReader(conn).ReadString('\n'))
	for {
		fileReq, err := bufio.NewReader(conn).ReadString('\n')

		fileReq = strings.TrimSpace(fileReq)
		fmt.Println(fileReq)
		if err != nil {
			fmt.Println("Error reading:", err.Error())
			continue
		}

		file, err := os.Open(fileReq)

		if err != nil {
			fmt.Println(err)
			conn.Write([]byte(err.Error()))
			continue
		}

		defer file.Close()

		buf := make([]byte, 1024*10)
		pieces := ""
		var l uint = 0
		for {
			n, err := file.Read(buf)

			if n > 0 {
				bytePiece := sha256.Sum256(buf[n:])
				piece := hex.EncodeToString(bytePiece[:])
				pieces += piece
				l++
			}

			if err != nil {
				fmt.Println(err)
				conn.Write([]byte(err.Error()))
				break
			}
		}

		fileName := file.Name()

		data := TorrentFile{fileName, 1, l, pieces}

		jsonData, err := json.Marshal(data)

		fmt.Println(string(jsonData))

		if err != nil {
			conn.Write([]byte(err.Error()))
		}

		conn.Write([]byte(string(jsonData) + "\n"))
		break
	}
	for {
		msg, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("Error reading:", err.Error())
			return
		}

		fmt.Print("Message from client: ", msg)
		conn.Write([]byte("Message received: " + msg))

	}
}
