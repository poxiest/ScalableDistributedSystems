package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

// album represents data about a record album.
type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albumStore is a struct that holds the map of albums and a mutex to protect it.
// This is the idiomatic way to handle shared state in Go.
type albumStore struct {
	mu     sync.RWMutex
	albums map[string]album
}

// Initialize our concurrent-safe store with some seed data.
var store = albumStore{
	albums: map[string]album{
		"1": {ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
		"2": {ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
		"3": {ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
	},
}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	allAlbums := make([]album, 0, len(store.albums))
	for _, a := range store.albums {
		allAlbums = append(allAlbums, a)
	}
	c.IndentedJSON(http.StatusOK, allAlbums)
}

// postAlbums adds an album from JSON received in the request body.
func postAlbums(c *gin.Context) {
	var newAlbum album

	// Call BindJSON to bind the received JSON to
	// newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	store.albums[newAlbum.ID] = newAlbum
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// getAlbumByID locates the album whose ID value matches the id parameter.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")
	store.mu.RLock()
	defer store.mu.RUnlock()

	album, ok := store.albums[id]
	if ok {
		c.IndentedJSON(http.StatusOK, album)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)

	router.Run(":8080")
}
