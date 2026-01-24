package api

import (
	"chess-api/db"
	"net/http"

	"github.com/gin-gonic/gin"
)

type user struct {
	Id       string `json:"id"`
	Username string `json:"name"`
	Email    string `json:"email"`
	Pwd      string `json:"pwd"`
}

func InsertUser(c *gin.Context) {
	var newUser user

	if err := c.BindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   err.Error(),
			Message: "Failed to bind user JSON.",
		})
		return
	}

	if newUser.Email == "" || newUser.Username == "" || newUser.Pwd == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Missing required fields.",
			Message: "Missing required fields (name, email, pwd).",
		})
		return
	}

	dbConn, err := db.CreateConnection()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
			Message: "Failed to connect to database",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Success: true,
		Data:    newUser,
		Message: "Successfully created new user.",
	})
}
