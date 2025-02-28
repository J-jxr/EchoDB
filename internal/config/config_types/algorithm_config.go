package config_types

import (
	"github.com/spf13/viper"
	"time"
)

// AlgorithmConfig 定义算法相关的配置结构
// 该结构包含gossip算法的间隔时间和同步模式信息
type AlgorithmConfig struct {
	Gossip struct {
		SyncInterval time.Duration `mapstructure:"sync_interval"`
	} `mapstructure:"gossip"`
}

// LoadAlgorithmConfig 从配置文件中加载算法配置信息
func LoadAlgorithmConfig(v *viper.Viper) (*AlgorithmConfig, error) {
	algorithm := &AlgorithmConfig{}
	if err := v.UnmarshalKey("algorithm", algorithm); err != nil {
		return nil, err
	}
	return algorithm, nil
}
