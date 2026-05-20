package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type MessageResponse struct {
	Msg string `json:"msg"`
}

func JSON(c *gin.Context, httpStatus int, data interface{}) {
	c.JSON(httpStatus, data)
}

func Success(c *gin.Context, data interface{}) {
	JSON(c, http.StatusOK, data)
}

func SuccessRequest(c *gin.Context) {
	Success(c, MessageResponse{Msg: "ok"})
}

func Token(c *gin.Context, token string) {
	Success(c, gin.H{"token": token})
}

func Message(c *gin.Context, httpStatus int, msg string) {
	JSON(c, httpStatus, MessageResponse{Msg: msg})
}

func BadRequest(c *gin.Context) {
	Message(c, http.StatusBadRequest, "bad request")
}

func Unauthorized(c *gin.Context, msg string) {
	Message(c, http.StatusUnauthorized, msg)
}

func Conflict(c *gin.Context, msg string) {
	Message(c, http.StatusConflict, msg)
}

func TooManyRequests(c *gin.Context, msg string) {
	Message(c, http.StatusTooManyRequests, msg)
}

func Baddb(c *gin.Context) {
	Message(c, http.StatusInternalServerError, "database error")
}

func InternalServerError(c *gin.Context, msg string) {
	Message(c, http.StatusInternalServerError, msg)
}
