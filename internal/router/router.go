package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sachinnagesh/gin-web-app/internal/handler"
)

func IntializeRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/ping", func(ctx *gin.Context) { ctx.JSON(200, gin.H{"message": "pong"}) })
	router.GET("/albums", handler.GetAlbums)
	router.POST("/albums", handler.AddAlbum)
	return router
}
