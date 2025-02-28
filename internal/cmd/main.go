package main

import (
	"log"
	"strconv"
)

func main() {
	// 调用初始化函数
	appCfg, engine, gossipMgr := initialize()

	// 启动服务
	log.Printf("Starting server on port %d", appCfg.Port)
	r := setupHTTPServer(engine, gossipMgr)
	// 监听指定端口
	r.Run(":" + strconv.Itoa(appCfg.Port))
}
