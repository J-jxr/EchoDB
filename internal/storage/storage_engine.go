package storage

import (
	"log"
	"memoryDB/internal/datasource/mysql"
	"memoryDB/internal/datasource/redis"
	"sync"
	"time"
)

// Item 结构体代表存储在存储引擎里的一个键值对
// Value 为键对应的值，使用 interface{} 类型可以存储任意类型的数据
// Expiration 是该键值对的过期时间，以毫秒为单位，0 表示永不过期
type Item struct {
	Value      interface{}
	Expiration int64 // 用来判断键值对是否过期。
}

// StorageEngine 是存储引擎的核心结构体，封装了存储引擎的主要状态和功能
type StorageEngine struct {
	items         map[string]Item
	mu            sync.RWMutex
	maxMemory     uint64
	currentMemory uint64
	lru           *LRUCache    // LRU（Least Recently Used）缓存，用于实现内存淘汰策略
	CommandChan   chan Command // 命令通道，用于接收外部发送的操作命令
	wg            sync.WaitGroup
	SyncNotifier  SyncNotifier // 同步通知器，用于在数据删除时通知其他组件进行同步操作
}

// GetAllItems 方法用于获取存储引擎中的全部数据
func (s *StorageEngine) GetAllItems() map[string]Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copy := make(map[string]Item)
	for k, v := range s.items {
		copy[k] = v
	}
	return copy
}

// MergeData 方法用于同步数据
func (s *StorageEngine) MergeData(items map[string]Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 遍历传入的键值对
	for k, v := range items {
		// 如果值为 nil 且过期时间为 0，表示要删除该键
		if v.Value == nil && v.Expiration == 0 {
			if existing, ok := s.items[k]; ok {
				memoryUsage := estimateMemoryUsage(existing.Value)
				// 减少当前已使用的内存
				if s.currentMemory >= memoryUsage {
					s.currentMemory -= memoryUsage
				} else {
					// 避免删除产生非0数字
					s.currentMemory = 0
				}
				// 从存储引擎中删除该键
				delete(s.items, k)
				// 从 LRU 缓存中移除该键
				s.lru.Remove(k)
				log.Printf("[MergeData] Removed key %s from LRU cache", k)
			}
		} else {
			// 如果该键不存在或者新的过期时间晚于旧的过期时间，则更新该键
			if existing, ok := s.items[k]; !ok || v.Expiration > existing.Expiration {
				if ok {
					// 减少旧值占用的内存
					s.currentMemory -= estimateMemoryUsage(existing.Value)
				}
				// 更新存储引擎中的键值对
				s.items[k] = v
				// 增加新值占用的内存
				s.currentMemory += estimateMemoryUsage(v.Value)
				// 将该键添加到 LRU 缓存中
				s.lru.Put(k, v.Value)
				log.Printf("[MergeData] Added or updated key %s in LRU cache", k)
			}
		}
	}
}

// syncDeletedKey 方法用于在删除键时通知同步组件进行同步操作
func (e *StorageEngine) syncDeletedKey(key string) {
	e.SyncNotifier.SendDeleteSync(key)
}

// handleSet 方法用于处理 SET 命令，向存储引擎中设置一个键值对
func (e *StorageEngine) handleSet(cmd Command) {
	log.Printf("Handling SET command for key: %s", cmd.Key)
	e.mu.Lock()
	defer e.mu.Unlock()

	valueMemoryUsage := estimateMemoryUsage(cmd.Value)
	log.Printf("Estimated memory usage for value of key %s: %d bytes", cmd.Key, valueMemoryUsage)

	e.evictOldKeys(valueMemoryUsage)

	// 计算该键值对的过期时间
	now := time.Now()
	expiration := now.Add(cmd.TTL).UnixNano() / int64(time.Millisecond)

	// 调用公共函数更新键值对
	e.updateItemInMemory(cmd.Key, cmd.Value, expiration)

	// TODO 数据持久化机制？？？
	/*
		// 更新 Redis 和 MySQL
		if err := datasource.SetToRedis(cmd.Key, cmd.Value); err != nil {
			log.Printf("Error setting key %s in Redis: %v", cmd.Key, err)
		} else {
			log.Printf("[更新Redis]Set key %s in Redis", cmd.Key)
		}
		if err := datasource.SetToMySQL(cmd.Key, cmd.Value.(string)); err != nil {
			log.Printf("Error setting key %s in MySQL: %v", cmd.Key, err)
		} else {
			log.Printf("[更新MySQL]Set key %s in MySQL", cmd.Key)
		}
	*/

	// 向命令结果通道发送 nil 表示操作成功
	cmd.Result <- nil
	// 关闭结果通道和错误通道
	close(cmd.Result)
	close(cmd.Error)
}

// handleGet 方法用于处理 GET 命令，从存储引擎中获取一个键的值
func (e *StorageEngine) handleGet(cmd Command) {
	// 记录开始处理 GET 命令的日志
	log.Printf("Handling GET command for key: %s", cmd.Key)
	// 加读锁，允许多个读操作并发执行，保证数据读取时的一致性
	e.mu.RLock()
	// 函数结束时释放读锁
	defer e.mu.RUnlock()

	// 检查键是否存在于存储引擎中
	if item, exists := e.items[cmd.Key]; exists {
		// TODO 惰性删除  检查键值对是否未过期
		if item.Expiration > time.Now().UnixNano()/int64(time.Millisecond) {
			// 将该键添加到 LRU 缓存，标记为最近使用
			e.lru.Put(cmd.Key, item.Value)
			log.Printf("Key %s found in memory and not expired. Returning value.", cmd.Key)
			// 将键对应的值发送到结果通道
			cmd.Result <- item.Value
		} else {
			// 若键值对已过期，从存储引擎和 LRU 缓存中移除
			delete(e.items, cmd.Key)
			e.lru.Remove(cmd.Key)
			// TODO 通知同步组件删除该键
			e.syncDeletedKey(cmd.Key)
			log.Printf("Key %s found in memory but expired. Removed from memory and LRU cache.", cmd.Key)
			// 向结果通道发送 nil 表示未找到有效数据
			cmd.Result <- nil
		}
	} else {
		// 键不在存储引擎中，尝试从 Redis 查找
		log.Printf("Key %s not found in memory. Checking Redis...", cmd.Key)
		value, err := redis.GetFromRedis(cmd.Key)
		if err == nil && value != "" {
			log.Printf("Key %s found in Redis. Updating memory...", cmd.Key)
			// 计算新的过期时间
			now := time.Now()
			expiration := now.Add(60*time.Second).UnixNano() / int64(time.Millisecond)
			// 估算值占用的内存
			valueMemoryUsage := estimateMemoryUsage(value)

			// 若内存不足，使用 LRU 策略淘汰旧键
			e.evictOldKeys(valueMemoryUsage)

			// 更新存储引擎中的键值对及相关信息
			e.updateItemInMemory(cmd.Key, value, expiration)

			// 将从 Redis 获取的值发送到结果通道
			cmd.Result <- value
		} else {
			// 键不在 Redis 中，尝试从 MySQL 查找
			log.Printf("Key %s not found in Redis. Checking MySQL...", cmd.Key)
			value, err := mysql.GetFromMySQL(cmd.Key)
			if err == nil && value != "" {
				log.Printf("Key %s found in MySQL. Updating Redis and memory...", cmd.Key)
				// 将键值对更新到 Redis
				redis.SetToRedis(cmd.Key, value)
				// 计算新的过期时间
				now := time.Now()
				expiration := now.Add(60*time.Second).UnixNano() / int64(time.Millisecond)
				// 估算值占用的内存
				valueMemoryUsage := estimateMemoryUsage(value)

				// 若内存不足，使用 LRU 策略淘汰旧键
				e.evictOldKeys(valueMemoryUsage)

				// 更新存储引擎中的键值对及相关信息
				e.updateItemInMemory(cmd.Key, value, expiration)

				// 将从 MySQL 获取的值发送到结果通道
				cmd.Result <- value
			} else {
				// 键在 MySQL 中也未找到，记录日志并返回 nil
				log.Printf("Key %s not found in MySQL. Returning nil.", cmd.Key)
				cmd.Result <- nil
			}
		}
	}
	// 处理完成后，关闭结果通道和错误通道
	close(cmd.Result)
	close(cmd.Error)
}

// handleDelete 方法用于处理 DEL 命令，从存储引擎中删除一个键
func (e *StorageEngine) handleDelete(cmd Command) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// 检查该键是否存在于存储引擎中
	if item, exists := e.items[cmd.Key]; exists {
		// 减少该键对应值占用的内存
		e.currentMemory -= estimateMemoryUsage(item.Value)
		// 从存储引擎中删除该键
		delete(e.items, cmd.Key)
		// 从 LRU 缓存中移除该键
		e.lru.Remove(cmd.Key)

		// 将该键在 Redis 和 MySQL 中的值置为空
		redis.SetToRedis(cmd.Key, "")
		mysql.SetToMySQL(cmd.Key, "")

		// 通知同步组件删除该键
		e.syncDeletedKey(cmd.Key)

		// 向命令结果通道发送 true 表示删除成功
		cmd.Result <- true
	} else {
		// 向命令结果通道发送 false 表示该键不存在
		cmd.Result <- false
	}
	// 关闭结果通道和错误通道
	close(cmd.Result)
	close(cmd.Error)
}

// handleStats 方法用于处理 STATS 命令，获取存储引擎的统计信息
func (e *StorageEngine) handleStats(cmd Command) {
	log.Printf("Handling STATS command")
	e.mu.RLock()
	defer e.mu.RUnlock()

	log.Println("开始收集存储引擎的统计信息")
	// 收集存储引擎的统计信息
	stats := map[string]interface{}{
		"item_count":  len(e.items),
		"memory_used": e.currentMemory,
		"max_memory":  e.maxMemory,
	}
	// 向命令结果通道发送统计信息
	cmd.Result <- stats
	// 关闭结果通道和错误通道
	close(cmd.Result)
	close(cmd.Error)
}

// estimateMemoryUsage 函数用于估算一个值占用的内存

// TODO 目前简单返回 1，实际应用中需要根据具体情况实现更准确的估算方法
func estimateMemoryUsage(value interface{}) uint64 {
	return 1
	/*
		switch v := value.(type) {
		case string:
			// 字符串类型，占用的内存大小为字符串的长度
			return uint64(len(v))
		case []byte:
			// 字节切片类型，占用的内存大小为切片的长度
			return uint64(len(v))
		case int, bool:
			// 整数和布尔类型，假设在 64 位系统上占用 8 字节
			return 8
		default:
			// 其他类型，使用 unsafe.Sizeof 进行简单的内存估算
			return uint64(unsafe.Sizeof(v))
		}

	*/
}

// 抽取了两个公共函数。

// evictOldKeys 当内存不足时，使用 LRU 策略淘汰旧键
func (e *StorageEngine) evictOldKeys(valueMemoryUsage uint64) {
	for e.currentMemory+valueMemoryUsage > e.maxMemory {
		// 这个 RemoveOldest 已经将节点从 LRU缓存队列当中删除了
		if key := e.lru.RemoveOldest(); key != "" {
			if item, exists := e.items[key]; exists {
				e.currentMemory -= estimateMemoryUsage(item.Value)
				delete(e.items, key)
				log.Printf("[内存淘汰策略]Evicted key %s from memory due to LRU policy. Current memory usage: %d bytes", key, e.currentMemory)
				e.syncDeletedKey(key)
			}
		}
	}
}

// updateItemInMemory 更新存储引擎中的键值对，并更新内存使用情况和 LRU 缓存
func (e *StorageEngine) updateItemInMemory(key string, value interface{}, expiration int64) {
	if oldItem, exists := e.items[key]; exists {
		e.currentMemory -= estimateMemoryUsage(oldItem.Value)
	}

	e.items[key] = Item{
		Value:      value,
		Expiration: expiration,
	}
	e.currentMemory += estimateMemoryUsage(value)
	e.lru.Put(key, value)
	log.Printf("[更新键值对]Updated key %s in memory. Current memory usage: %d bytes", key, e.currentMemory)
}
