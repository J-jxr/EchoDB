package redis

import (
	"context"
	"fmt"
)

// GetFromRedis 从 Redis 获取数据
func GetFromRedis(key string) (string, error) {
	val, err := redisClient.Get(context.Background(), key).Result()
	if err != nil {
		return "", fmt.Errorf("error fetching from Redis: %v", err)
	}
	return val, nil
}

// SetToRedis 将数据存储到 Redis
func SetToRedis(key string, value interface{}) error {
	err := redisClient.Set(context.Background(), key, value, 0).Err()
	if err != nil {
		return fmt.Errorf("error setting to Redis: %v", err)
	}
	return nil
}
