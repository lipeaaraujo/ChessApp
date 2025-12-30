package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	err := router.Run("localhost:4000")
	if err != nil {
		panic("Failed to start server")
	}
}
