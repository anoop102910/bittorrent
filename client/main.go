package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const PIECE_SIZE = 1024 * 10
const PORT = "8080"

var fileName string

func initClient() {
	fmt.Println("What to you want - seed or leech")

	var res string
	fmt.Scanln(&res)

	switch res {
	case "seed":
		seed()
	case "leech":
		leech()
	default:
		fmt.Println("I think u made a mistake bullshit")
	}

}

func main() {
	initClient()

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

	reader := bufio.NewReader(conn)
	fmt.Println(reader.ReadString('\n'))

	torrentFile, _ := createTorrentFile(fileName)

	jsonData, err := json.Marshal(torrentFile)

	conn.Write([]byte(string(jsonData) + "\n"))
	conn.Write([]byte("Do u want to start sharing files. Say - yes or no\n"))

	msg, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading:", err.Error())
	}

	fmt.Println("message recieved", msg)
	if strings.TrimSpace(msg) != "yes" {
		conn.Write([]byte("are u bullshit, go away"))
		conn.Close()
		return
	}
	fmt.Println("Server: askgin user to what peice to send")
	conn.Write([]byte("Which piece do you want to select - \n"))

	var pieceOffset int
	for {
		res, _ := reader.ReadString('\n')

		pieceOffset, _ = strconv.Atoi(strings.TrimSpace(res))
		fmt.Println("server: received - ", pieceOffset)

		if pieceOffset > torrentFile.PieceCount {
			conn.Write([]byte("Out of index bullshit"))
		} else {
			break
		}
	}

	piece, err := getPiece(torrentFile.Name, pieceOffset)
	conn.Write(piece)
}
