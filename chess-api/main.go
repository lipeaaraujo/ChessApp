package main

import (
	"chess-api/api"
	"chess-api/middleware"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.Use(middleware.ErrorHandler())

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	router.POST("/users", api.InsertUser)

	err := router.Run("localhost:4000")
	if err != nil {
		log.Fatal(err)
	}
}
