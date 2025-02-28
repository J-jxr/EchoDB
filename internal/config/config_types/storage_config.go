package config_types

import (
	"github.com/spf13/viper"
	"time"
)

// StorageConfig 定义存储模块的配置结构
// 该结构包含存储模块的最大内存、检查间隔和每次删除的键数量信息
type StorageConfig struct {
	MaxMemory     uint64        `mapstructure:"max_memory"`
	CheckInterval time.Duration `mapstructure:"check_interval"`
	DeleteBatch   int           `mapstructure:"delete_batch"`
}

// LoadStorageConfig 从配置文件中加载存储模块配置信息
func LoadStorageConfig(v *viper.Viper) (*StorageConfig, error) {
	storage := &StorageConfig{}
	if err := v.UnmarshalKey("storage", storage); err != nil {
		return nil, err
	}
	return storage, nil
}
