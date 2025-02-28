package gossip

import (
	"math/rand"
	"time"
)

// selectRandomNodes 随机选择指定数量的节点（需线程安全）
func (g *GossipManager) selectRandomNodes(count int) []string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// 过滤掉自身节点
	var candidates []string
	for _, node := range g.nodeList {
		if node != g.selfAddr {
			candidates = append(candidates, node)
		}
	}

	if len(candidates) <= count {
		// 如果候选节点少于指定数量，返回所有节点。
		return candidates
	}

	// Fisher-Yates洗牌算法实现随机选择
	shuffled := make([]string, len(candidates))
	copy(shuffled, candidates)
	rand.Seed(time.Now().UnixNano())
	for i := len(shuffled) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	// 返回指定数量的节点，用来发送同步消息。
	return shuffled[:count]
}
