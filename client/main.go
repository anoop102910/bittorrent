package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	conn.Write([]byte("Hello from client\n"))

	var fileName string
	fmt.Print("Enter the file name to fetch: ")
	fmt.Scanln(&fileName)

	conn.Write([]byte(fileName + "\n"))

	torrentFile, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		panic(err)
	}
	fmt.Println(torrentFile)
}
