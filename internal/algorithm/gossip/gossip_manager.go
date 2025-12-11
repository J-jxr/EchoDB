package gossip

import (
	"memoryDB/internal/storage"
	"net/http"
	"sync"
	"time"
)

// GossipManager 管理节点间的数据同步
type GossipManager struct {
	nodeList   []string               // 存储其他节点的地址列表
	selfAddr   string                 // 当前节点的地址，格式如 "http://localhost:8080"
	interval   time.Duration          // Gossip协议同步的时间间隔
	engine     *storage.StorageEngine // 存储引擎，用来管理本地存储的数据
	mu         sync.RWMutex           // 读写锁，用于确保多线程环境下的线程安全
	stopChan   chan struct{}          // 用于停止 Gossip 协议的同步操作
	httpClient *http.Client           // gossip协议结构体中，都复用
}

func NewGossipManager(nodes []string, selfAddr string, interval time.Duration, engine *storage.StorageEngine) *GossipManager {
	return &GossipManager{
		nodeList: nodes,               // 初始化节点地址列表
		selfAddr: selfAddr,            // 设置当前节点地址
		interval: interval,            // 设置同步间隔
		engine:   engine,              // engine注入进来
		stopChan: make(chan struct{}), // 创建停止同步的通道
		httpClient: &http.Client{
			Timeout: 3 * time.Second, // 统一设置超时时间，HTTP客户端复用，提高利用率。
		},
	}
}

// Start 启动Gossip协议的同步循环
func (g *GossipManager) Start() {
	ticker := time.NewTicker(g.interval) // 创建定时器，按照指定时间间隔触发同步操作
	for {
		select {
		case <-ticker.C: // 当定时器触发时，执行数据同步操作
			g.doSync()
		case <-g.stopChan: // 如果收到停止信号，停止同步操作，但这个停止信号其实我没有用到。
			ticker.Stop() // 停止定时器
			return
		}
	}
}

// SendDeleteSync 实现 SyncNotifier 接口的删除同步方法
func (g *GossipManager) SendDeleteSync(key string) {
	// 构建一个包含删除键信息的同步负载
	syncPayload := SyncPayload{
		Items: map[string]storage.Item{
			key: {
				Value:      nil,
				Expiration: 0,
			},
		},
		Timestamp: time.Now().UnixNano(), //设置为当前时间戳。
	}
	// 随机选择一些节点进行同步（除了自身）
	targets := g.selectRandomNodes(3)
	for _, node := range targets {
		if node != g.selfAddr {
			g.sendSyncRequest(node, syncPayload)
			break
		}
	}
}
