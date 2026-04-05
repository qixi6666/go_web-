package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"go_web/global"
	"go_web/models"
	"go_web/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	articles = "articles"
	id       = "articleID"
)

func GetArticles(c *gin.Context) {
	ctx := c.Request.Context()
	var arts []models.Art
	if res, err := global.RedisDB.Get(ctx, articles).Result(); err == redis.Nil {
		if err := global.Db.WithContext(ctx).Find(&arts).Error; err != nil {
			response.Baddb(c)
			return
		}
		artsJSON, err := json.Marshal(arts)
		if err != nil {
			response.InternalServerError(c, err.Error())
		}
		if err := global.RedisDB.Set(ctx, articles, artsJSON, 10*time.Minute).Err(); err != nil {
			response.InternalServerError(c, err.Error())
		}
		response.JSON(c, http.StatusOK, arts)
	} else if err != nil {
		response.Baddb(c)
		return
	} else {
		if err := json.Unmarshal([]byte(res), &arts); err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		response.JSON(c, http.StatusOK, arts)
	}
}
func CreateArticle(c *gin.Context) {
	var art models.Art
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&art); err != nil {
		response.BadRequest(c)
		return
	}
	global.Db.AutoMigrate(&models.Art{})
	if err := global.Db.WithContext(ctx).Create(&art).Error; err != nil {
		response.Baddb(c)
		return
	}
	if err := global.RedisDB.Del(ctx, articles).Err(); err != nil {
		response.Baddb(c)
		return
	}
	response.JSON(c, http.StatusOK, art)
}
func CreateExchangeRate(c *gin.Context) {
	var rate models.ExchangeRate
	if err := c.ShouldBindJSON(&rate); err != nil {
		response.BadRequest(c)
		return
	}
	rate.Date = time.Now()
	global.Db.AutoMigrate(&models.ExchangeRate{})
	if err := global.Db.Create(&rate).Error; err != nil {
		response.Baddb(c)
		return

	}
	response.JSON(c, http.StatusCreated, rate)
}

func GetArticle(c *gin.Context) {
	id := c.Param("id")
	var art models.Art
	if err := global.Db.Where("id=?", id).Take(&art).Error; err != nil {
		response.Baddb(c)
		return
	}
	response.JSON(c, http.StatusOK, art)
}

func LikeArticle(c *gin.Context) {
	id := c.Param("id")
	key := "aeticle:" + id + ":likes"
	ctx := c.Request.Context()
	if err := global.RedisDB.Incr(ctx, key).Err(); err != nil {
		response.Baddb(c)
		return
	}
	response.SuccessRequest(c)
}

func GetArticleLikes(c *gin.Context) {
	id := c.Param("id")
	key := "aeticle:" + id + ":likes"
	ctx := c.Request.Context()
	likes, err := global.RedisDB.Get(ctx, key).Result()
	if err == redis.Nil {
		likes = "0"
	} else if err != nil {
		response.Baddb(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"likes": likes})
}

func GetExchangeRates(c *gin.Context) {
	var rates []models.ExchangeRate
	if err := global.Db.Find(&rates).Error; err != nil {
		response.Baddb(c)
		return

	}
	response.JSON(c, http.StatusOK, rates)

}
