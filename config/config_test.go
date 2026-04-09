package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLoadConfig(t *testing.T) {
	// 创建临时配置文件
	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// 写入测试配置
	testConfig := Config{
		Telegram: TelegramConfig{
			Proxy: "http://127.0.0.1:7891",
		},
		LogLevel: "debug",
	}

	encoder := json.NewEncoder(tmpFile)
	if err := encoder.Encode(testConfig); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	tmpFile.Close()

	// 测试加载配置
	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Telegram.Proxy != "http://127.0.0.1:7891" {
		t.Errorf("Expected proxy 'http://127.0.0.1:7891', got '%s'", cfg.Telegram.Proxy)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("Expected log_level 'debug', got '%s'", cfg.LogLevel)
	}
}

func TestGetLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		expected logrus.Level
	}{
		{"Debug", "debug", logrus.DebugLevel},
		{"Info", "info", logrus.InfoLevel},
		{"Warn", "warn", logrus.WarnLevel},
		{"Error", "error", logrus.ErrorLevel},
		{"Invalid", "invalid", logrus.InfoLevel},
		{"Empty", "", logrus.InfoLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{LogLevel: tt.logLevel}
			level := cfg.GetLogLevel()
			if level != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, level)
			}
		})
	}
}

func TestDefaultValues(t *testing.T) {
	// 创建临时配置文件，不包含 log_level
	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	testConfig := map[string]interface{}{
		"telegram": map[string]string{
			"proxy": "",
		},
	}

	encoder := json.NewEncoder(tmpFile)
	if err := encoder.Encode(testConfig); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	tmpFile.Close()

	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.LogLevel != "info" {
		t.Errorf("Expected default log_level 'info', got '%s'", cfg.LogLevel)
	}
}
