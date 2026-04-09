package config

import (
	"encoding/json"
	"os"

	"github.com/botuniverse/go-libonebot"
	"github.com/sirupsen/logrus"
)

// Config 项目配置
type Config struct {
	Telegram TelegramConfig   `json:"telegram"`
	OneBot   libonebot.Config `json:"onebot"`
	LogLevel string           `json:"log_level"`
}

// TelegramConfig Telegram Bot 配置
type TelegramConfig struct {
	Proxy string `json:"proxy"` // HTTP/HTTPS 代理地址
}

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	return &cfg, nil
}

// GetLogLevel 返回 logrus 日志级别
func (c *Config) GetLogLevel() logrus.Level {
	level, err := logrus.ParseLevel(c.LogLevel)
	if err != nil {
		return logrus.InfoLevel
	}
	return level
}
