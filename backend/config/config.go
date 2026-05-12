package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server ServerConfig `yaml:"server" json:"server"`
	Auth   AuthConfig   `yaml:"auth" json:"auth"`
	AI     AIConfig     `yaml:"ai" json:"ai"`
	Hook   HookConfig   `yaml:"hook" json:"hook"`
	Log    LogConfig    `yaml:"log" json:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `yaml:"port" json:"port"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	BearerToken string `yaml:"bearer_token" json:"bearer_token"`
}

// AIConfig AI 配置
type AIConfig struct {
	Provider string `yaml:"provider" json:"provider"`
	APIKey   string `yaml:"api_key" json:"api_key"`
	Model    string `yaml:"model" json:"model"`
	BaseURL  string `yaml:"base_url" json:"base_url"`
	Mode     string `yaml:"mode" json:"mode"`
}

// HookConfig 消息钩子配置
type HookConfig struct {
	Enabled    bool   `yaml:"enabled" json:"enabled"`
	ScriptPath string `yaml:"script_path" json:"script_path"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level    string           `yaml:"level" json:"level"`
	FilePath string           `yaml:"file_path" json:"file_path"`
	Console  bool             `yaml:"console" json:"console"`
	Rotation RotationConfig   `yaml:"rotation" json:"rotation"`
	AI       AILogConfig      `yaml:"ai" json:"ai"`
	Request  RequestLogConfig `yaml:"request" json:"request"`
}

type AILogConfig struct {
	Enabled bool `yaml:"enabled" json:"enabled"`
}

type RequestLogConfig struct {
	Enabled bool `yaml:"enabled" json:"enabled"`
}

// RotationConfig 日志轮转配置
type RotationConfig struct {
	MaxSize    int  `yaml:"max_size" json:"max_size"`
	MaxBackups int  `yaml:"max_backups" json:"max_backups"`
	MaxAge     int  `yaml:"max_age" json:"max_age"`
	Compress   bool `yaml:"compress" json:"compress"`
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
