package main

import (
	"bufio"
	"bytes"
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

type TorrentFile struct {
	Name       string `json:"name"`
	PieceCount int    `json:"pieceCount"`
	Pieces     string `json:"pieces"`
}

const PIECE_SIZE = 1024 * 10
const PORT = 8080

func getIp() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		panic(err)
	}

	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}

	panic("Error getting IP")
}

func getFileHash(fileName string) string {
	file, err := os.Open(fileName)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		panic(err)
	}

	return hex.EncodeToString(hash.Sum(nil))
}

func seed() {
	fmt.Print("Enter the file name: ")
	var fileName string
	fmt.Scanf(fileName)

	hash := getFileHash(fileName)

	data := map[string]interface{}{
		"torrentHash": fmt.Sprintf("%x", hash),
		"ip":          getIp(),
		"port":        PORT,
	}
	jsonData, _ := json.Marshal(data)

	resp, err := http.Post("http://localhost:8000/announce", "applicaton/json", bytes.NewBuffer(jsonData))

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))

}

type Peer struct {
	Ip       string `json:"ip"`
	Port     string `json:"port"`
	LastSeen string `json:"last_seen"`
}

func leech() {
	fmt.Println("Enter the file name: ")
	var name string
	fmt.Scanf(name)

	hash := getFileHash(name)

	resp, err := http.Get("http://localhost:8000/" + hash)

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var peers []Peer
	err = json.Unmarshal(body, &peers)

	if err != nil {
		panic(err)
	}

	peer := peers[0]

	conn, err := net.Dial("tcp", peer.Ip+":"+peer.Port)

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

func initClient() {
	fmt.Println("What to you want - seed or leech")

	var res string
	fmt.Scanf(res)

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
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		return
	}
	defer listener.Close()

	initClient()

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
