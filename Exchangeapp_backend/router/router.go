package router

import (
	"go_web/controllers"
	"go_web/middlewares"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	auth := r.Group("/api/auth")
	{
		auth.POST("/login", middlewares.RedisRateLimit(5, time.Minute), controllers.Login)
		auth.POST("/register", middlewares.RedisRateLimit(3, time.Minute), controllers.Register)
		auth.POST("/logout", middlewares.Auth(), controllers.Logout)
	}

	api := r.Group("/api")
	api.Use(middlewares.Auth())
	{
		api.GET("/articles", controllers.GetArticles)
		api.GET("/articles/:id", controllers.GetArticle)
		api.POST("/articles/:id/like", middlewares.RedisRateLimit(30, time.Minute), controllers.LikeArticle)
		api.GET("/articles/:id/like", controllers.GetArticleLikes)
		api.GET("/exchangeRates", controllers.GetExchangeRates)
		api.POST("/exchangeRates", controllers.CreateExchangeRate)
		api.POST("/articles", middlewares.RedisRateLimit(3, time.Minute), controllers.CreateArticle)
	}

	return r
}
