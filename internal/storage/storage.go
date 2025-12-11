package storage

import (
	"log"
	"time"
)

// NewEngine 创建一个新的存储引擎实例
func NewEngine(maxMemory uint64) *StorageEngine {
	engine := &StorageEngine{
		items:         make(map[string]Item),
		maxMemory:     maxMemory,
		currentMemory: 0,
		CommandChan:   make(chan Command, 100),
		lru:           NewLRU(),
	}
	log.Printf("开启事件命令监听器，存储引擎的最大内存空间为：%d bytes", maxMemory)
	// 初始化引擎后，同时，开启事件监听机制。
	go engine.listenCommands()
	return engine
}

// listenCommands 持续监听命令通道，收到命令后开启新 goroutine 处理
func (e *StorageEngine) listenCommands() {
	log.Println("事件命令监听器开启，等待命令中ing")
	for cmd := range e.CommandChan {
		e.wg.Add(1)
		// 每收到一个命令，交给一个goroutine去执行。
		go func(c Command) {
			defer e.wg.Done()
			log.Printf("正在处理的命令类型为：%s 键为：%s", c.Action, c.Key)
			// 根据不同的请求方式，交给不同的请求处理函数进行处理。
			switch c.Action {
			case "SET":
				e.handleSet(c)
			case "GET":
				e.handleGet(c)
			case "DEL":
				e.handleDelete(c)
			case "STATS":
				e.handleStats(c)
			}
		}(cmd)
	}
}

// LoadData 从外部数据源加载数据到存储引擎中
func (e *StorageEngine) LoadData(data map[string]interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()

	log.Printf("开始加载数据到内存中ing")
	// 遍历外部数据源中的所有键值对
	for key, value := range data {
		// 构造Item，进行存储。
		e.items[key] = Item{
			Value: value,
			// 从外部数据源--加载进来的数据50s之后过期。
			Expiration: time.Now().Add(50*time.Second).UnixNano() / int64(time.Millisecond), // 假设加载的数据不过期
		}
		// 增加当前使用的内存
		e.currentMemory += estimateMemoryUsage(value)
		log.Println(e.currentMemory)
		log.Println(len(e.items))
		// 将键值对添加到 LRU 缓存中
		e.lru.Put(key, value)
	}
}
