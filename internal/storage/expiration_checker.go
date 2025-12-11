package storage

import (
	"log"
	"math/rand"
	"time"
)

// StartExpirationChecker 启动过期键定期删除功能
func (e *StorageEngine) StartExpirationChecker(interval time.Duration, batchSize int) {
	// 创建一个时间定时器，每隔 interval 时间触发一次
	ticker := time.NewTicker(interval)
	rand.Seed(time.Now().UnixNano())

	// 开启一个无限循环，每次定时器触发时执行以下操作
	for range ticker.C {
		log.Println("[过期键定期删除]Expiration checker triggered. Starting key expiration check...")
		e.mu.Lock()

		totalKeys := len(e.items)
		if totalKeys == 0 {
			e.mu.Unlock()
			continue
		}

		actualCheckCount := batchSize
		if actualCheckCount > totalKeys {
			actualCheckCount = totalKeys
		}

		// 用于记录已经检查过的键，避免重复检查
		checkedKeys := make(map[string]bool)
		count := 0

		// 循环检查键，直到达到实际要检查的键的数量
		for count < actualCheckCount {
			allKeys := make([]string, 0, totalKeys)
			for key := range e.items {
				allKeys = append(allKeys, key)
			}

			// 随机选择一个键，进行过期检查
			// 生成一个 0 到 allKeys 长度之间的随机索引
			randomIndex := rand.Intn(len(allKeys))
			randomKey := allKeys[randomIndex]

			// 如果该键还没有被检查过
			if !checkedKeys[randomKey] {
				checkedKeys[randomKey] = true

				item, exists := e.items[randomKey]
				// 如果键存在，并且该项设置了过期时间，并且过期时间已经到了
				if exists && item.Expiration != 0 && item.Expiration <= time.Now().UnixNano()/int64(time.Millisecond) {
					log.Printf("删除了过期的键: %s", randomKey)
					// 减少该键占用的内存
					e.currentMemory -= estimateMemoryUsage(item.Value)
					// 从数据库中删除该键
					delete(e.items, randomKey)
					// 从LRU队列中删除该键
					e.lru.Remove(randomKey)
					// 节点之间发送一次同步请求，同步删除
					e.syncDeletedKey(randomKey)
				}
				count++
			}
		}
		// TODO 锁的粒度比较大
		e.mu.Unlock()
	}
}
