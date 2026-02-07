# Task: init

> 初始化 gobot 项目基础：go.mod、核心类型、配置加载。

## 依赖

无（首个任务）

## 产出文件

- `go.mod` — Go 模块定义
- `types.go` — 核心类型定义
- `config.go` — 配置加载

## 预估行数

~110 行

---

## 需求

### go.mod

```
module gobot

go 1.23

require (
    modernc.org/sqlite v1.37.1
    github.com/BurntSushi/toml v1.5.0
)
```

运行 `go mod tidy` 确保依赖可用。

### types.go

定义以下类型（package main）：

```go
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
    Thinking string `json:"thinking,omitempty"`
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
    Model     string `toml:"model"`
    MaxTokens int    `toml:"max_tokens"`
    Workspace string `toml:"workspace"` // workspace 根目录
}
```

要点：
- `ContentBlock` 用同一个 struct 承载多种类型（text/tool_use/tool_result/thinking），通过 `Type` 字段区分
- `json.RawMessage` 用于延迟解析 tool input 和 input_schema
- `Channel` 是接口，Phase 0 只实现 CLI
- 所有类型在 `package main`

### config.go

```go
// LoadConfig 从 workspace 的 data/config.toml 加载配置
// 优先级：环境变量 > TOML 文件 > 默认值
func LoadConfig(workspace string) (*Config, error)
```

逻辑：
1. 默认值：`model = "claude-sonnet-4-20250514"`, `max_tokens = 8192`
2. 尝试读取 `{workspace}/data/config.toml`，用 `github.com/BurntSushi/toml` 解析
3. 环境变量覆盖：
   - `ANTHROPIC_API_KEY` → `APIKey`
   - `GOBOT_MODEL` → `Model`
   - `GOBOT_MAX_TOKENS` → `MaxTokens`（需要 strconv.Atoi）
4. 设置 `config.Workspace = workspace`
5. 如果 `APIKey` 为空，返回错误

## 验证

```bash
go build ./...
go vet ./...
```

## 参考

- PLAN.md §四（Workspace 结构）
- PLAN.md §五（关键约束）
- PLAN.md §六（代码结构）
