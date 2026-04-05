package config

import (
	"context"
	"go_web/global"
	"log"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis() {
	adde := AppConfig.Redis.Addr
	db := AppConfig.Redis.DB
	paw := AppConfig.Redis.Password

	redisClient := redis.NewClient(&redis.Options{
		Addr:     adde,
		Password: paw,
		DB:       db,
	})
	ctx := context.Background()
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalln("redis连接失败", err)
	}
	global.RedisDB = redisClient
}
