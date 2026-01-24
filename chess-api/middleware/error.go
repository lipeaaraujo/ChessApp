package middleware

import (
	"chess-api/api"
	"net/http"

	"chess-api/error"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		for _, err := range c.Errors {
			switch e := err.Err.(type) {
			case error.HttpError:
				c.AbortWithStatusJSON(e.Code, api.Response{
					Success: false,
					Error:   e.Err,
					Message: e.Msg,
				})
			default:
				c.AbortWithStatusJSON(http.StatusInternalServerError, api.Response{
					Success: false,
					Error:   e.Error(),
					Message: "Unexpected Error",
				})
			}
		}
	}
}
