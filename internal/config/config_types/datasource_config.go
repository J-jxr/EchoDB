package config_types

import (
	"github.com/spf13/viper"
)

// DataSourceConfig 定义数据源的配置结构
// 该结构包含Redis和MySQL数据源的配置信息
type DataSourceConfig struct {
	Redis RedisConfig `mapstructure:"redis"`
	MySQL MySQLConfig `mapstructure:"mysql"`
}

// RedisConfig 定义Redis数据源的配置结构
// 该结构包含Redis服务器的地址、密码和数据库编号信息
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// MySQLConfig 定义MySQL数据源的配置结构
// 该结构包含MySQL数据库的数据源名称（DSN）信息
type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

// LoadDataSourceConfig 从配置文件中加载数据源配置信息
func LoadDataSourceConfig(v *viper.Viper) (*DataSourceConfig, error) {
	datasource := &DataSourceConfig{}
	if err := v.UnmarshalKey("datasource", datasource); err != nil {
		return nil, err
	}
	return datasource, nil
}
