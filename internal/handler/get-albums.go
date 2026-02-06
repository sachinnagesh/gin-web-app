package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sachinnagesh/gin-web-app/internal/store"
)

func GetAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, store.GetAlbums())
}
