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

func main() {
	r := gin.Default()
	torrentToPeer := make(map[string][]Peer)

	r.POST("/announce", func(ctx *gin.Context) {
		var Body struct {
			TrackerHash string `json:"torrent"`
			Ip          string `json:"ip"`
			Port        string `json:"port"`
		}

		if err := ctx.ShouldBindJSON(&Body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		existingTracker := torrentToPeer[Body.TrackerHash]

		for _, peer := range existingTracker {
			if peer.Ip == Body.Ip {
				ctx.JSON(200, gin.H{"status": "peer already exists"})
				return
			}
		}

		newPeer := Peer{
			Ip:       Body.Ip,
			Port:     Body.Port,
			LastSeen: time.Now().UTC().Format(time.RFC1123),
		}

		existingTracker = append(existingTracker, newPeer)

		torrentToPeer[Body.TrackerHash] = existingTracker

		ctx.JSON(200, gin.H{"status": "success"})
	})

	r.GET("/list/:trackerHash", func(ctx *gin.Context) {
		var hash = ctx.Param("trackerHash")
		ctx.JSON(200, gin.H{"peers": torrentToPeer[hash]})
	})

	fmt.Println("running on port 8000")
	r.Run(":8000")
}
