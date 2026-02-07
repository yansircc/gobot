package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/BurntSushi/toml"
)

// LoadConfig 从 workspace 的 data/config.toml 加载配置
// 优先级：环境变量 > TOML 文件 > 默认值
func LoadConfig(workspace string) (*Config, error) {
	cfg := &Config{
		BaseURL:   "https://api.anthropic.com",
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 8192,
	}

	// 尝试读取 TOML 配置
	path := filepath.Join(workspace, "data", "config.toml")
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, cfg); err != nil {
			return nil, fmt.Errorf("parse config.toml: %w", err)
		}
	}

	// 环境变量覆盖
	if v := os.Getenv("ANTHROPIC_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("ANTHROPIC_AUTH_TOKEN"); v != "" && cfg.APIKey == "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("ANTHROPIC_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv("GOBOT_MODEL"); v != "" {
		cfg.Model = v
	}
	if v := os.Getenv("GOBOT_MAX_TOKENS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid GOBOT_MAX_TOKENS: %w", err)
		}
		cfg.MaxTokens = n
	}

	// Telegram 环境变量覆盖
	if v := os.Getenv("TELEGRAM_BOT_TOKEN"); v != "" {
		cfg.Telegram.Token = v
	}

	cfg.Workspace = workspace

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api_key is required (set ANTHROPIC_API_KEY or config.toml)")
	}

	return cfg, nil
}
