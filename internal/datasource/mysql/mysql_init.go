package mysql

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
	"memoryDB/internal/config/config_types"
)

var mysqlDB *gorm.DB

// DataEntry 定义 MySQL 中存储的数据表结构
type DataEntry struct {
	Key   string `gorm:"primaryKey"`
	Value string
}

// NewMySQLClient 初始化 MySQL 客户端
func NewMySQLClient(cfg config_types.MySQLConfig) error {
	var err error
	mysqlDB, err = gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %v", err)
	}
	// 自动迁移表结构，如果表不存在则创建
	err = mysqlDB.AutoMigrate(&DataEntry{})
	if err != nil {
		return fmt.Errorf("failed to migrate MySQL table: %v", err)
	}

	log.Println("成功连接到到 MySQL 服务器")
	return nil
}
