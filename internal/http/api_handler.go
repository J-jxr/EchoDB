package http

import (
	"github.com/gin-gonic/gin"
	"memoryDB/internal/algorithm/gossip"
	"memoryDB/internal/storage"
)

// APIHandler 是一个处理 HTTP 请求的结构体
// 它包含一个指向 storage.StorageEngine 实例的指针，用于与存储引擎进行交互
type APIHandler struct {
	engine    *storage.StorageEngine
	gossipMgr *gossip.GossipManager
}

// NewAPIHandler 是一个构造函数，用于创建 APIHandler 实例
func NewAPIHandler(engine *storage.StorageEngine, gossipMgr *gossip.GossipManager) *APIHandler {
	return &APIHandler{
		engine:    engine,
		gossipMgr: gossipMgr,
	}
}

// RegisterRoutes 方法用于将不同的 HTTP 请求路径和对应的处理函数注册到 Gin 引擎中
func (h *APIHandler) RegisterRoutes(r *gin.Engine) {
	registerPublicRoutes(r, h)
	registerInternalRoutes(r, h)
}
