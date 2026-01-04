package main

import (
	"chess-api/db"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// db connection
	database, err := db.CreateConnection()
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
	err = database.Ping()
	if err != nil {
		log.Fatal("Error pinging database: ", err)
	}
	defer database.Close()

	router := gin.Default()
	err = router.Run("localhost:4000")
	if err != nil {
		panic(err)
	}
}
