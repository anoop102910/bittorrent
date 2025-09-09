package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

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

type TorrentFile struct {
	Name       string `json:"name"`
	PieceCount int    `json:"pieceCount"`
	Pieces     string `json:"pieces"`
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

// func getIp() string {
// 	addrs, err := net.InterfaceAddrs()
// 	if err != nil {
// 		panic(err)
// 	}

// 	for _, addr := range addrs {
// 		ipnet, ok := addr.(*net.IPNet)
// 		if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
// 			return ipnet.IP.String()
// 		}
// 	}

// 	panic("Error getting IP")
// }
