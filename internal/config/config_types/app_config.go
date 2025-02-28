package config_types

import (
	"github.com/spf13/viper"
)

// AppConfig 定义应用程序的配置结构
// 该结构包含应用程序的端口和节点列表信息
type AppConfig struct {
	Port     int      `mapstructure:"port"`
	NodeList []string `mapstructure:"node_list"`
}

// LoadAppConfig 从配置文件中加载应用程序配置信息
func LoadAppConfig(v *viper.Viper) (*AppConfig, error) {
	app := &AppConfig{}
	if err := v.UnmarshalKey("app", app); err != nil {
		return nil, err
	}
	return app, nil
}
