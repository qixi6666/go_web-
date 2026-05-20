package middlewares

import (
	"fmt"
	"go_web/global"
	"go_web/response"
	"go_web/utils"
	"time"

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

		revoked, err := global.RedisDB.Exists(c.Request.Context(), utils.TokenBlacklistKey(token)).Result()
		if err != nil {
			response.InternalServerError(c, "token verification failed")
			c.Abort()
			return
		}
		if revoked > 0 {
			response.Unauthorized(c, "token revoked")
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

func RedisRateLimit(limit int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		key := fmt.Sprintf("rate_limit:%s:%s", c.ClientIP(), path)
		count, err := global.RedisDB.Incr(ctx, key).Result()
		if err != nil {
			response.InternalServerError(c, "rate limiter unavailable")
			c.Abort()
			return
		}

		if count == 1 {
			if err := global.RedisDB.Expire(ctx, key, window).Err(); err != nil {
				response.InternalServerError(c, "rate limiter unavailable")
				c.Abort()
				return
			}
		}

		if count > limit {
			if ttl, err := global.RedisDB.TTL(ctx, key).Result(); err == nil && ttl > 0 {
				c.Header("Retry-After", fmt.Sprintf("%.0f", ttl.Seconds()))
			}
			response.TooManyRequests(c, "too many requests")
			c.Abort()
			return
		}

		c.Next()
	}
}
