package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go_web/global"
	"go_web/models"
	"go_web/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	articlesCacheKey      = "cache:articles:list"
	exchangeRatesCacheKey = "cache:exchange_rates:list"
	cacheTTL              = 10 * time.Minute
)

func articleLikesKey(articleID string) string {
	return fmt.Sprintf("article:%s:likes", articleID)
}

func GetArticles(c *gin.Context) {
	ctx := c.Request.Context()
	var arts []models.Art
	if res, err := global.RedisDB.Get(ctx, articlesCacheKey).Result(); err == redis.Nil {
		if err := global.Db.WithContext(ctx).Find(&arts).Error; err != nil {
			response.Baddb(c)
			return
		}
		artsJSON, err := json.Marshal(arts)
		if err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		if err := global.RedisDB.Set(ctx, articlesCacheKey, artsJSON, cacheTTL).Err(); err != nil {
			response.InternalServerError(c, err.Error())
			return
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
	if err := global.RedisDB.Del(ctx, articlesCacheKey).Err(); err != nil {
		response.Baddb(c)
		return
	}
	response.JSON(c, http.StatusOK, art)
}
func CreateExchangeRate(c *gin.Context) {
	var rate models.ExchangeRate
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&rate); err != nil {
		response.BadRequest(c)
		return
	}
	rate.Date = time.Now()
	global.Db.AutoMigrate(&models.ExchangeRate{})
	if err := global.Db.WithContext(ctx).Create(&rate).Error; err != nil {
		response.Baddb(c)
		return
	}
	if err := global.RedisDB.Del(ctx, exchangeRatesCacheKey).Err(); err != nil {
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
	key := articleLikesKey(id)
	ctx := c.Request.Context()
	if err := global.RedisDB.Incr(ctx, key).Err(); err != nil {
		response.Baddb(c)
		return
	}
	response.SuccessRequest(c)
}

func GetArticleLikes(c *gin.Context) {
	id := c.Param("id")
	key := articleLikesKey(id)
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
	ctx := c.Request.Context()
	var rates []models.ExchangeRate
	if res, err := global.RedisDB.Get(ctx, exchangeRatesCacheKey).Result(); err == redis.Nil {
		if err := global.Db.WithContext(ctx).Find(&rates).Error; err != nil {
			response.Baddb(c)
			return
		}
		ratesJSON, err := json.Marshal(rates)
		if err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		if err := global.RedisDB.Set(ctx, exchangeRatesCacheKey, ratesJSON, cacheTTL).Err(); err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		response.JSON(c, http.StatusOK, rates)
	} else if err != nil {
		response.Baddb(c)
		return
	} else {
		if err := json.Unmarshal([]byte(res), &rates); err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		response.JSON(c, http.StatusOK, rates)
	}
}
