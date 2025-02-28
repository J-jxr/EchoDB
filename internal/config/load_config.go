package config

import (
	"github.com/spf13/viper"
	"memoryDB/internal/config/config_types"
)

// LoadConfig 从指定路径的配置文件中加载所有配置信息
// 参数 path 为配置文件的路径
// 返回值为应用程序、存储模块、算法和数据源的配置结构体指针
func LoadConfig(path string) (*config_types.AppConfig, *config_types.StorageConfig, *config_types.AlgorithmConfig, *config_types.DataSourceConfig) {
	// 设置配置文件的路径
	viper.SetConfigFile(path)
	// 允许从环境变量中自动覆盖配置项
	viper.AutomaticEnv()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		// 如果读取配置文件出错，则抛出异常
		panic(err)
	}

	app, err := config_types.LoadAppConfig(viper.GetViper())
	if err != nil {
		panic(err)
	}

	storage, err := config_types.LoadStorageConfig(viper.GetViper())
	if err != nil {
		panic(err)
	}

	algorithm, err := config_types.LoadAlgorithmConfig(viper.GetViper())
	if err != nil {
		panic(err)
	}

	datasource, err := config_types.LoadDataSourceConfig(viper.GetViper())
	if err != nil {
		panic(err)
	}

	return app, storage, algorithm, datasource
}
