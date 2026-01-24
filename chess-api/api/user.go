package api

import (
	"chess-api/db"
	"chess-api/error"
	"errors"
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
		c.Error(error.NewHttpError(err, http.StatusBadRequest, "Invalid Request Body"))
		return
	}

	if newUser.Email == "" || newUser.Username == "" || newUser.Pwd == "" {
		err := errors.New("missing required fields")
		c.Error(error.NewHttpError(err, http.StatusBadRequest, "Missing required fields (name, email, pwd)"))
		return
	}

	dbConn, err := db.CreateConnection()
	if err != nil {
		c.Error(error.NewDBConnectionError(err))
		return
	}

	statement, err := dbConn.Prepare("insert into users (email, username, password) values ($1, $2, $3) returning id")
	if err != nil {
		c.Error(error.NewPrepareSQLStatementError(err))
		return
	}

	var insertedId string
	err = statement.QueryRow(newUser.Email, newUser.Username, newUser.Pwd).Scan(&insertedId)
	if err != nil {
		c.Error(error.NewExecSQLStatementError(err))
		return
	}

	newUser.Id = insertedId

	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Success: true,
		Data:    newUser,
		Message: "Successfully created new user.",
	})
}
