package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sachinnagesh/gin-web-app/internal/store"
)

func AddAlbum(c *gin.Context) {
	var newAlbum store.Album

	// Call BindJSON to bind the received JSON to
	// newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// Add the new album to the store
	store.AddAlbum(newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}
