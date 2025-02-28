package http

import (
	"github.com/gin-gonic/gin"
	"memoryDB/internal/algorithm/gossip"
)

// SyncPayload 用于接收同步请求的 JSON 数据
type SyncPayload = gossip.SyncPayload

// registerInternalRoutes 注册内部 API 路由
func registerInternalRoutes(r *gin.Engine, h *APIHandler) {
	r.POST("/internal/sync", h.SyncHandler)
}

// SyncHandler 方法用于处理 POST /internal/sync 请求
func (h *APIHandler) SyncHandler(c *gin.Context) {
	var payload SyncPayload
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": "invalid payload"})
		return
	}
	// 同步数据
	h.engine.MergeData(payload.Items)
	c.JSON(200, gin.H{"status": "success"})

}
