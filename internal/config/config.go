package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ProviderConfig 定义单个 LLM 供应商的配置
type ProviderConfig struct {
	Name     string `yaml:"name"`     // 状态栏左侧显示
	Protocol string `yaml:"protocol"` // "anthropic" | "openai"
	BaseURL  string `yaml:"base_url"` // 空则用 SDK 默认端点
	APIKey   string `yaml:"api_key"`
	Model    string `yaml:"model"`    // 状态栏右侧显示
	Thinking bool   `yaml:"thinking"` // 仅 anthropic 生效
}

// Config 是顶层配置结构体
type Config struct {
	Providers []ProviderConfig `yaml:"providers"`
}

// Load 加载并校验配置文件
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件 %s 失败: %w", path, err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("providers 列表不能为空，请至少配置一个 LLM 供应商")
	}
	for i, p := range c.Providers {
		if p.Name == "" {
			return fmt.Errorf("providers[%d].name 不能为空", i)
		}
		if p.Protocol != "anthropic" && p.Protocol != "openai" {
			return fmt.Errorf("providers[%d].protocol 必须是 \"anthropic\" 或 \"openai\"，当前值: %q", i, p.Protocol)
		}
		if p.APIKey == "" {
			return fmt.Errorf("providers[%d].api_key 不能为空", i)
		}
		if p.Model == "" {
			return fmt.Errorf("providers[%d].model 不能为空", i)
		}
	}
	return nil
}
