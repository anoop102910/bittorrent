package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func announce(hash string, torrentFile *TorrentFile) {
	data := map[string]interface{}{
		"trackerHash": hash,
		"peer": map[string]interface{}{
			"ip":   "localhost",
			"port": PORT,
		},
		"torrentFile": torrentFile,
	}

	jsonData, _ := json.Marshal(data)

	resp, err := http.Post("http://localhost:8000/announce", "applicaton/json", bytes.NewBuffer(jsonData))

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Server resposne: ", string(body))
}
