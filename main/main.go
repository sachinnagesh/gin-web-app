package main

import (
	"github.com/sachinnagesh/gin-web-app/internal/router"
)

func main() {
	router := router.IntializeRouter()
	router.Run("localhost:8086")
}
