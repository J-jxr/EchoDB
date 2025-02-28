package redis

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
)

// LoadDataFromRedis 从 Redis 中加载数据
func LoadDataFromRedis() map[string]interface{} {
	// 获取 Redis 中所有的键
	keys, err := redisClient.Keys(context.Background(), "*").Result()
	if err != nil {
		log.Printf("error loading data from Redis: %v", err)
		return nil
	}

	data := make(map[string]interface{})
	for _, key := range keys {
		// 获取每个键对应的值
		val, err := redisClient.Get(context.Background(), key).Result()
		if err != nil {
			if err == redis.Nil {
				// 键不存在，跳过
				continue
			}
			fmt.Printf("error getting value for key %s from Redis: %v\n", key, err)
			continue
		}
		// 将键值对存入 map
		data[key] = val
	}
	return data
}
