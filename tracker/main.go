package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

type Peer struct {
	Ip       string `json:"ip"`
	Port     string `json:"port"`
	LastSeen string `json:"last_seen"`
}

type TorrentFile struct {
	Name       string `json:"name"`
	PieceCount int    `json:"pieceCount"`
	Pieces     string `json:"pieces"`
}

func main() {
	r := gin.Default()
	torrentToPeer := make(map[string][]Peer)
	torrentFileMap := make(map[string]TorrentFile)

	r.POST("/announce", func(ctx *gin.Context) {
		var Body struct {
			TrackerHash string      `json:"trackerHash"`
			Peer        Peer        `json:"peer"`
			TorrentFile TorrentFile `json:"torrentFile"`
		}

		if err := ctx.ShouldBindJSON(&Body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		bodyPeer := Body.Peer

		fmt.Println("File hash received", Body.TrackerHash)

		existingTracker := torrentToPeer[Body.TrackerHash]

		for _, peer := range existingTracker {
			if peer.Ip == bodyPeer.Ip {
				ctx.JSON(200, gin.H{"status": "peer already exists"})
				return
			}
		}

		newPeer := Peer{
			Ip:       bodyPeer.Ip,
			Port:     bodyPeer.Port,
			LastSeen: time.Now().UTC().Format(time.RFC1123),
		}

		fmt.Println("New client added ", newPeer)

		existingTracker = append(existingTracker, newPeer)

		torrentToPeer[Body.TrackerHash] = existingTracker
		torrentFileMap[Body.TrackerHash] = Body.TorrentFile

		ctx.JSON(200, gin.H{"status": "success"})
	})

	r.GET("/list/:trackerHash", func(ctx *gin.Context) {
		var hash = ctx.Param("trackerHash")
		ctx.JSON(200, gin.H{"peers": torrentToPeer[hash]})
	})

	r.GET("/torrent-file/:trackerHash", func(ctx *gin.Context) {
		var hash = ctx.Param("trackerHash")
		ctx.JSON(200, gin.H{"torrentFile": torrentFileMap[hash]})
	})

	fmt.Println("running on port 8000")
	r.Run(":8000")
}
