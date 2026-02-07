package main

import "encoding/json"

// Message — Anthropic Messages API 的消息结构
type Message struct {
	Role    string         `json:"role"` // "user" | "assistant"
	Content []ContentBlock `json:"content"`
}

// ContentBlock — 消息内容块，支持 text / tool_use / tool_result / thinking
type ContentBlock struct {
	Type string `json:"type"` // "text" | "tool_use" | "tool_result" | "thinking"

	// text
	Text string `json:"text,omitempty"`

	// tool_use
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	// tool_result
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"` // tool_result 的文本内容
	IsError   bool   `json:"is_error,omitempty"`

	// thinking
	Thinking  string `json:"thinking,omitempty"`
	Signature string `json:"signature,omitempty"`
}

// ToolDef — 发送给 Anthropic API 的工具定义
type ToolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// Tool — 运行时工具实例（定义 + 执行函数）
type Tool struct {
	Def     ToolDef
	Execute func(input json.RawMessage) (string, error)
}

// Channel — 消息渠道接口
type Channel interface {
	// Read 阻塞等待用户输入，返回用户消息文本
	Read() (string, error)
	// Write 输出 assistant 响应给用户
	Write(text string) error
}

// Config — 应用配置
type Config struct {
	APIKey    string `toml:"api_key"`
	BaseURL   string `toml:"base_url"`
	Model     string `toml:"model"`
	MaxTokens int    `toml:"max_tokens"`
	Workspace string `toml:"workspace"` // workspace 根目录

	Telegram TelegramConfig `toml:"telegram"`
}

// TelegramConfig — Telegram Bot 配置
type TelegramConfig struct {
	Token string `toml:"token"` // Bot API Token
}
