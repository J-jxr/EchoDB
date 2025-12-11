package gossip

import (
	"bytes"
	"encoding/json"
	"log"
	"memoryDB/internal/storage"
	"net/http"
	"sync"
	"time"
)

// SyncPayload 用于在节点间同步数据的结构体
type SyncPayload struct {
	Items     map[string]storage.Item `json:"items"`     // 要同步的键值对数据
	Timestamp int64                   `json:"timestamp"` // 当前同步数据的时间戳
}

func (g *GossipManager) doSync() {
	g.mu.RLock()
	defer g.mu.RUnlock()
	// 随机选择3个节点进行同步
	targets := g.selectRandomNodes(3)
	// 准备同步的数据
	payload := SyncPayload{
		Items:     g.engine.GetAllItems(), // 获取所有数据——————全量同步，每次把内存数据库中的全部知识都发送过去。
		Timestamp: time.Now().UnixNano(),  // 当前时间戳
	}

	// 同步到目标节点
	var wg sync.WaitGroup // 用于等待所有异步请求完成
	for _, nodeAddr := range targets {
		if nodeAddr == g.selfAddr { // 如果是自己的地址，跳过
			continue
		}
		wg.Add(1) // 增加并发等待数
		// 每个节点同步请求都启动一个 goroutine 用来去执行
		go func(addr string) {
			defer wg.Done()                  // 请求完成后减少等待数
			g.sendSyncRequest(addr, payload) // 发送同步请求
		}(nodeAddr)
	}
	wg.Wait() // 等待所有同步请求完成
}

// sendSyncRequest 向目标节点发送同步请求
// target: 目标节点的地址（URL）
// payload: 需要同步的数据负载
func (g *GossipManager) sendSyncRequest(target string, payload SyncPayload) {
	/*// 创建 HTTP客户端，并且设置请求超时时间为 3 s
	client := &http.Client{
		Timeout: 3 * time.Second, // 设置超时时间
	}*/

	payloadBytes, err := json.Marshal(payload) // 将同步负载序列化为JSON格式
	if err != nil {
		log.Printf("[Gossip] Failed to marshal payload: %v", err) // 错误处理
		return
	}

	// 创建HTTP POST请求
	req, err := http.NewRequest("POST", target+"/internal/sync", bytes.NewBuffer(payloadBytes))
	if err != nil {
		log.Printf("[Gossip] Failed to create request to %s: %v", target, err)
		return
	}
	req.Header.Set("Content-Type", "application/json") // 设置请求头

	// 发送请求并处理响应
	resp, err := g.httpClient.Do(req)
	if err != nil {
		log.Printf("[Gossip] Failed to send sync to %s: %v", target, err)
		return
	}
	// 确保在函数返回前关闭响应体，防止资源泄露
	defer resp.Body.Close()

	// 检查响应状态码是否为200
	if resp.StatusCode != http.StatusOK {
		log.Printf("[Gossip] Sync failed at %s with status: %s", target, resp.Status)
		return
	}
}
