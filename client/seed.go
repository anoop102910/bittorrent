package main

import (
	"fmt"
	"net"
)

func seed() {
	var fileName string
	fmt.Print("Enter the file name: ")
	fmt.Scanln(&fileName)

	hash := getFileHash(fileName)
	torrentFile, _ := createTorrentFile(fileName)

	fmt.Println("Hash generated :", hash)

	announce(hash, torrentFile)

	startListening(torrentFile)

}
func startListening(torrentFile *TorrentFile) {
	var listener net.Listener
	var err error
	port := 8080

	for {
		listener, err = net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
		if err != nil {
			fmt.Println("Port", port, "busy, trying next...")
			port++
			continue
		}
		break
	}
	defer listener.Close()

	fmt.Println("Listening on", listener.Addr().String())

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err.Error())
			continue
		}
		fmt.Println("Accepted connection from", conn.RemoteAddr())
		go handleConnection(conn, torrentFile)
	}
}
