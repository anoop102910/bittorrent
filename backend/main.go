package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type TorrentFile struct {
	Name       string `json:"name"`
	PieceCount int    `json:"pieceCount"`
	Pieces     string `json:"pieces"`
}

const PIECE_SIZE = 1024 * 10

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

func createTorrentFile(fileName string) (*TorrentFile, error) {
	file, err := os.Open(fileName)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	buf := make([]byte, PIECE_SIZE)
	pieces := ""
	var l int = 0
	for {
		n, err := file.Read(buf)

		if n > 0 {
			bytePiece := sha256.Sum256(buf[:n])
			piece := hex.EncodeToString(bytePiece[:])
			pieces += piece
			l++
		}

		if err != nil {
			if err.Error() == "EOF" {
				break
			} else {
				return nil, err
			}
		}
	}

	return &TorrentFile{file.Name(), l, pieces}, nil
}

func getPiece(fileName string, offset int) ([]byte, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	buf := make([]byte, PIECE_SIZE)
	n, err := file.ReadAt(buf, int64(offset*PIECE_SIZE))
	if err != nil && err.Error() != "EOF" {
		return nil, err
	}

	return buf[:n], nil
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Handling connection from ", conn.RemoteAddr())

	conn.Write([]byte("Hello from server!\n"))
	conn.Write([]byte("What do you want from me bullshit\n"))

	reader := bufio.NewReader(conn)
	fmt.Println(reader.ReadString('\n'))

	// read file request
	fileReq, err := reader.ReadString('\n')
	fileReq = strings.TrimSpace(fileReq)
	fmt.Println(fileReq)

	if err != nil {
		fmt.Println("Error reading:", err.Error())
	}

	torrentFile, err := createTorrentFile(fileReq)

	jsonData, err := json.Marshal(torrentFile)

	// send torrent file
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
