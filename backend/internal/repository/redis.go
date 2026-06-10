package repository

import (
	"fmt"
	"log"

	"gitua/internal/config"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis() *redis.Client {
	cfg := config.GlobalConfig.Redis
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	RedisClient = client
	log.Println("Redis client initialized")
	return client
}
