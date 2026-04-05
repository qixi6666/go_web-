package middlewares

import (
	"go_web/response"
	"go_web/utils"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			response.Unauthorized(c, "token required")
			c.Abort()
			return
		}

		username, err := utils.ParseJWT(token)
		if err != nil || username == "" {
			response.Unauthorized(c, "invalid token")
			c.Abort()
			return
		}

		c.Set("username", username)
		c.Next()
	}
}
