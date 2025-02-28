package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"memoryDB/internal/algorithm/gossip"
	"memoryDB/internal/config"
	"memoryDB/internal/config/config_types"
	"memoryDB/internal/datasource/mysql"
	"memoryDB/internal/datasource/redis"
	"memoryDB/internal/http"
	"memoryDB/internal/storage"
)

// initialize 初始化整个应用程序所需的组件
func initialize() (*config_types.AppConfig, *storage.StorageEngine, *gossip.GossipManager) {
	appCfg, storageCfg, alfCfg, dsCfg := config.LoadConfig("config/config.yaml")

	// 初始化数据源
	if err := redis.NewRedisClient(dsCfg.Redis); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	if err := mysql.NewMySQLClient(dsCfg.MySQL); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}

	// 缓存预热——从redis和mysql中一次加载全部数据，要么从redis，要么从MySQL，可以选择
	data := redis.LoadDataFromRedis()
	if data != nil {
		log.Printf("已经从redis中加载到数据")
	}
	if data == nil {
		log.Printf("没有从redis中加载到数据")
		data = mysql.LoadDataFromMySQL()
	}

	// 初始化存储引擎
	engine := storage.NewEngine(storageCfg.MaxMemory)
	engine.LoadData(data)

	// 启动过期键检查
	interval := storageCfg.CheckInterval
	go engine.StartExpirationChecker(interval, storageCfg.DeleteBatch)

	// 初始化 Gossip 协议管理器
	gossipMgr := gossip.NewGossipManager(
		appCfg.NodeList,
		fmt.Sprintf("http://localhost:%d", appCfg.Port),
		alfCfg.Gossip.SyncInterval,
		engine,
	)
	// 将 GossipManager 注入到 StorageEngine
	engine.SyncNotifier = gossipMgr
	// 启动Gossip协议
	go gossipMgr.Start()

	return appCfg, engine, gossipMgr
}

// setupHTTPServer 初始化并配置 HTTP 服务器
func setupHTTPServer(engine *storage.StorageEngine, gossipMgr *gossip.GossipManager) *gin.Engine {
	r := gin.Default()
	apiHandler := http.NewAPIHandler(engine, gossipMgr)
	apiHandler.RegisterRoutes(r)
	return r
}
