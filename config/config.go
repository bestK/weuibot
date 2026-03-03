package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server ServerConfig `yaml:"server"`
	Auth   AuthConfig   `yaml:"auth"`
	AI     AIConfig     `yaml:"ai"`
	Hook   HookConfig   `yaml:"hook"`
	Log    LogConfig    `yaml:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	BearerToken string `yaml:"bearer_token"`
}

// AIConfig AI 配置
type AIConfig struct {
	Provider string `yaml:"provider"` // AI 提供商: openai
	APIKey   string `yaml:"api_key"`  // API Key
	Model    string `yaml:"model"`    // 模型名称
	BaseURL  string `yaml:"base_url"` // API 地址 (可选，默认 OpenAI 官方)
	Mode     string `yaml:"mode"`
}

// HookConfig 消息钩子配置
type HookConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用 JS Hook
	ScriptPath string `yaml:"script_path"` // 脚本文件路径
}

// LogConfig 日志配置
type LogConfig struct {
	Level    string           `yaml:"level"`     // 日志级别: debug, info, warn, error
	FilePath string           `yaml:"file_path"` // 日志文件路径（留空则不输出到文件）
	Console  bool             `yaml:"console"`   // 是否输出到控制台
	Rotation RotationConfig   `yaml:"rotation"`  // 日志轮转配置
	AI       AILogConfig      `yaml:"ai"`
	Request  RequestLogConfig `yaml:"request"`
}

type AILogConfig struct {
	Enabled bool `yaml:"enabled"`
}

type RequestLogConfig struct {
	Enabled bool `yaml:"enabled"`
}

// RotationConfig 日志轮转配置
type RotationConfig struct {
	MaxSize    int  `yaml:"max_size"`    // 单个日志文件最大大小（MB）
	MaxBackups int  `yaml:"max_backups"` // 保留的旧日志文件最大数量
	MaxAge     int  `yaml:"max_age"`     // 保留旧日志文件的最大天数
	Compress   bool `yaml:"compress"`    // 是否压缩旧日志文件
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 3000,
		},
		Auth: AuthConfig{
			BearerToken: "",
		},
		AI: AIConfig{
			Provider: "openai",
			APIKey:   "",
			Model:    "gpt-3.5-turbo",
			BaseURL:  "https://api.openai.com/v1",
			Mode:     "auto",
		},
		Hook: HookConfig{
			Enabled:    false,
			ScriptPath: "scripts/hook.js",
		},
		Log: LogConfig{
			Level:    "info",
			FilePath: "logs/weuibot.log",
			Console:  true,
			AI: AILogConfig{
				Enabled: false,
			},
			Request: RequestLogConfig{
				Enabled: true,
			},
			Rotation: RotationConfig{
				MaxSize:    10,
				MaxBackups: 5,
				MaxAge:     30,
				Compress:   true,
			},
		},
	}
}

// Load 从文件加载配置
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // 文件不存在，使用默认配置
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Save 保存配置到文件
func Save(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
