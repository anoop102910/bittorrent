package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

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

	conn.Write([]byte("Let's startt sharing file ok\n"))
}
