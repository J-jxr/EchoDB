package redis

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
	"memoryDB/internal/config/config_types"
)

var redisClient *redis.Client

// NewRedisClient 初始化 Redis 客户端
func NewRedisClient(cfg config_types.RedisConfig) error {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试是否连接成功
	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		return fmt.Errorf("error connecting to Redis: %v", err)
	}
	log.Printf("成功连接到了 redis 服务器")
	return nil
}
