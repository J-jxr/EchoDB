package mysql

import (
	"fmt"
	"log"
)

// LoadDataFromMySQL 从 MySQL 中加载数据
func LoadDataFromMySQL() map[string]interface{} {
	var entries []DataEntry
	// 查询 MySQL 中 data 表的所有数据
	if err := mysqlDB.Find(&entries).Error; err != nil {
		log.Printf("error loading data from MySQL: %v", err)
		fmt.Printf("error loading data from MySQL: %v\n", err)
		return nil
	}
	data := make(map[string]interface{})
	// 将查询结果存储到 map 中
	for _, entry := range entries {
		data[entry.Key] = entry.Value
	}
	return data
}
