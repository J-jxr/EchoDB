package mysql

import (
	"fmt"
	"log"
)

// LoadDataFromMySQL 从 MySQL 数据库中加载所有键值对数据，并返回 map 结构
func LoadDataFromMySQL() map[string]interface{} {
	var entries []DataEntry // 定义一个切片，用于存储从 MySQL 查询出来的数据

	// 执行查询，查找 `data_entries` 表中的所有数据，并存入 `entries` 切片
	if err := mysqlDB.Find(&entries).Error; err != nil {
		log.Printf("error loading data from MySQL: %v", err)   // 记录错误日志
		fmt.Printf("error loading data from MySQL: %v\n", err) // 控制台打印错误信息
		return nil                                             // 返回 nil，表示查询失败
	}

	// 创建一个 map 结构，用于存储查询结果
	data := make(map[string]interface{})

	// 遍历查询结果，将每条数据存入 map，键为 `Key`，值为 `Value`
	for _, entry := range entries {
		data[entry.Key] = entry.Value
	}

	// 返回存储了 MySQL 数据的 map
	return data
}
