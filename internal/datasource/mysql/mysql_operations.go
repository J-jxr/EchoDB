package mysql

import (
	"fmt"
	"gorm.io/gorm"
)

// GetFromMySQL 从 MySQL 获取数据
func GetFromMySQL(key string) (string, error) {
	var entry DataEntry
	if err := mysqlDB.Where("`key` = ?", key).First(&entry).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", fmt.Errorf("error fetching from MySQL: %v", err)
	}
	return entry.Value, nil
}

// SetToMySQL 将数据存储到 MySQL
func SetToMySQL(key, value string) error {
	entry := DataEntry{Key: key, Value: value}
	result := mysqlDB.Where("`key` = ?", key).Assign(entry).FirstOrCreate(&entry)
	if result.Error != nil {
		return fmt.Errorf("error setting to MySQL: %v", result.Error)
	}
	return nil
}
