package http

import (
	"github.com/gin-gonic/gin"
	"memoryDB/internal/storage"
	"time"
)

// SetRequest 定义设置post请求set key value的结构体
type SetRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// registerPublicRoutes 注册公共 API 路由
func registerPublicRoutes(r *gin.Engine, h *APIHandler) {
	r.POST("/set", h.SetHandler)
	r.GET("/get/:key", h.GetHandler)
	r.DELETE("/delete/:key", h.DeleteHandler)
	r.GET("/stats", h.StatsHandler)
}

// SetHandler 方法用于处理 POST /set 请求
func (h *APIHandler) SetHandler(c *gin.Context) {
	var req SetRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request body"})
		return
	}

	// 创建一个命令对象
	cmd := storage.Command{
		Action: "SET",
		Key:    req.Key,
		Value:  req.Value,
		TTL:    50 * time.Second, // 手动设置过期时间，其实我是为了方便测试，可以再存入数据的同时也设置过期时间。
		Result: make(chan interface{}),
		Error:  make(chan error),
	}

	// 将命令发送到存储引擎中的命令通道
	h.engine.CommandChan <- cmd

	// 等待命令执行结果
	select {
	case <-cmd.Result:
		c.JSON(200, gin.H{"message": "set success"})
	case err := <-cmd.Error:
		c.JSON(500, gin.H{"error": err.Error()})
	}
}

// GetHandler 方法用于处理 GET /get/:key 请求
func (h *APIHandler) GetHandler(c *gin.Context) {
	key := c.Param("key")

	// 创建一个命令对象
	cmd := storage.Command{
		Action: "GET",
		Key:    key,
		Result: make(chan interface{}),
		Error:  make(chan error),
	}

	// 将命令发送给存储引擎中的命令通道
	h.engine.CommandChan <- cmd

	// 等待命令执行结果
	select {
	case result := <-cmd.Result:
		if result == nil {
			c.JSON(404, gin.H{"error": "key not found in memoryDB"})
		} else {
			c.JSON(200, gin.H{"value": result})
		}
	case err := <-cmd.Error:
		c.JSON(500, gin.H{"error": err.Error()})
	}
}

// DeleteHandler 方法用于处理 DELETE /delete/:key 请求
func (h *APIHandler) DeleteHandler(c *gin.Context) {
	key := c.Param("key")

	// 创建一个命令对象
	cmd := storage.Command{
		Action: "DEL",
		Key:    key,
		Result: make(chan interface{}),
		Error:  make(chan error),
	}

	// 将命令发送给存储引擎中的命令通道
	h.engine.CommandChan <- cmd

	// 等待命令执行结果
	select {
	case result := <-cmd.Result:
		if result.(bool) {
			c.JSON(200, gin.H{"message": "delete success"})
		} else {
			c.JSON(404, gin.H{"error": "key not found"})
		}
	case err := <-cmd.Error:
		c.JSON(500, gin.H{"error": err.Error()})
	}
}

// StatsHandler 方法用于处理 GET /stats 请求
func (h *APIHandler) StatsHandler(c *gin.Context) {
	// 返回统计信息
	// 调用 h.engine 的相应方法获取存储引擎的统计信息，如存储的键值对数量、内存使用情况等
	// 将统计信息以合适的格式（如 JSON）返回给客户端，并返回 200 OK 状态码

	// 创建一个命令对象
	cmd := storage.Command{
		Action: "STATS",
		Result: make(chan interface{}),
		Error:  make(chan error),
	}

	// 将命令发送给存储引擎中的命令通道
	h.engine.CommandChan <- cmd

	// 等待命令执行结果
	select {
	case result := <-cmd.Result:
		c.JSON(200, result)
	case err := <-cmd.Error:
		c.JSON(500, gin.H{"error": err.Error()})
	}
}
