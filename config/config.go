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
}

// HookConfig 消息钩子配置
type HookConfig struct {
	Enabled    bool   `yaml:"enabled"`     // 是否启用 JS Hook
	ScriptPath string `yaml:"script_path"` // 脚本文件路径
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
		},
		Hook: HookConfig{
			Enabled:    false,
			ScriptPath: "scripts/hook.js",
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
