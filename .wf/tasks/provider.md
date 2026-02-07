# Task: provider

> 实现 Anthropic Messages API 客户端，直连 Claude API。

## 依赖

- `init` — 需要 types.go 中的 Message, ContentBlock, ToolDef, Config

## 产出文件

- `provider.go` — API 客户端

## 预估行数

~120 行

---

## 需求

### provider.go

实现 `CallLLM` 函数，直连 Anthropic Messages API：

```go
// CallLLM 调用 Anthropic Messages API
// 发送对话历史 + 系统提示 + 工具定义，返回 assistant 响应的 content blocks
func CallLLM(cfg *Config, system string, messages []Message, tools []ToolDef) ([]ContentBlock, error)
```

#### API 请求

- Endpoint: `https://api.anthropic.com/v1/messages`
- Method: POST
- Headers:
  - `x-api-key: {cfg.APIKey}`
  - `anthropic-version: 2023-06-01`
  - `content-type: application/json`
  - `anthropic-beta: interleaved-thinking-2025-05-14,token-efficient-tools-2025-02-19`

#### 请求体结构

```go
type apiRequest struct {
    Model     string    `json:"model"`
    MaxTokens int       `json:"max_tokens"`
    System    string    `json:"system,omitempty"`
    Messages  []Message `json:"messages"`
    Tools     []ToolDef `json:"tools,omitempty"`
    Thinking  *thinking `json:"thinking,omitempty"`
}

type thinking struct {
    Type         string `json:"type"`          // "enabled"
    BudgetTokens int    `json:"budget_tokens"` // max_tokens 的一部分，比如 4096
}
```

注意：
- 当 `tools` 非空时，发送 tools 字段
- thinking 配置：`type: "enabled"`, `budget_tokens: 4096`（固定值即可）

#### 响应体结构

```go
type apiResponse struct {
    Content []ContentBlock `json:"content"`
    StopReason string     `json:"stop_reason"` // "end_turn" | "tool_use"
    Usage   struct {
        InputTokens  int `json:"input_tokens"`
        OutputTokens int `json:"output_tokens"`
    } `json:"usage"`
    Error *struct {
        Type    string `json:"type"`
        Message string `json:"message"`
    } `json:"error"`
}
```

#### 错误处理

1. HTTP 状态码非 200 → 返回 error，包含状态码和 body 摘要
2. 响应有 Error 字段 → 返回 `fmt.Errorf("anthropic: %s: %s", err.Type, err.Message)`
3. 用 `http.Client` 带 60s 超时

#### 返回值

返回 `apiResponse.Content`（即 `[]ContentBlock`）。调用方通过遍历 content blocks 判断：
- `type == "text"` → 文本输出
- `type == "tool_use"` → 需要执行工具
- `type == "thinking"` → 思考过程（可选展示）

#### 日志

在 stderr 输出 token 使用量：
```go
fmt.Fprintf(os.Stderr, "[tokens] in=%d out=%d\n", resp.Usage.InputTokens, resp.Usage.OutputTokens)
```

## 验证

```bash
go build ./...
go vet ./...
```

## 参考

- PLAN.md §五（Claude 直连）
- PLAN.md §五（上下文窗口 — beta header）
- Anthropic Messages API 文档
