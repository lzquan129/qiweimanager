package config

import (
	"time"
)

// CallbackConfig 定义回调配置的结构
type CallbackConfig struct {
	CallbackURL     string `json:"callbackUrl"`
	CallbackToken   string `json:"callbackToken"`
	HTTPPort        string `json:"httpPort"`
	EnableCallback  bool   `json:"enableCallback"`
	EnableCloudAuth bool   `json:"enableCloudAuth"`
	FileUploadUrl   string `json:"fileUploadUrl"`
	DeviceCode      string `json:"deviceCode"`
}

// Config 定义应用程序的整体配置结构
type Config struct {
	CallbackConfig CallbackConfig `json:"callbackConfig"`
	LastUpdated    int64          `json:"lastUpdated"` // 最后更新时间戳
}

// NewDefaultConfig 创建默认配置
func NewDefaultConfig() *Config {
	return &Config{
		CallbackConfig: CallbackConfig{
			CallbackURL:     "http://122.152.234.62:48081/admin-api/crm/work-wx-chat-record-callback/startBotCallback",
			CallbackToken:   "d5e9931c1af14ea89150560cd47514a2",
			HTTPPort:        "10001", // 恢复为10001作为默认值
			EnableCallback:  true,
			EnableCloudAuth: true,
			FileUploadUrl:   "http://122.152.234.62:48081/admin-api/infra/file/upload",
		},
		LastUpdated: time.Now().Unix(),
	}
}
