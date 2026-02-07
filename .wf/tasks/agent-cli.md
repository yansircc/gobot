# Task: agent-cli

> 实现 Agent 核心循环 + CLI 渠道 + 主入口，将所有模块串联成可运行程序。

## 依赖

- `provider` — CallLLM 函数
- `tools-store` — BuiltinTools, Store
- `workspace` — ScanWorkspace

## 产出文件

- `agent.go` — Agent 核心循环
- `channel.go` — CLI 渠道实现
- `main.go` — 程序入口

## 预估行数

~210 行

---

## 需求

### agent.go

Agent 核心循环，实现 `scan → prompt → loop → store`：

```go
// Agent 是 gobot 的核心运行时
type Agent struct {
    Config    *Config
    Store     *Store
    Channel   Channel
    SessionID string
}

// Run 启动 Agent 主循环
func (a *Agent) Run() error
```

#### Run() 逻辑

```
1. 从 Store 加载历史消息（如果 SessionID 存在）
2. 输出欢迎信息到 Channel
3. 主循环：
   a. Channel.Read() 等待用户输入
   b. 如果输入是 "/quit" 或 "/exit" → 退出
   c. 构造 user Message，追加到 messages
   d. Store.SaveMessage(sessionID, userMsg)
   e. ScanWorkspace(config.Workspace) → 获取 system prompt + skill tools
   f. 合并 BuiltinTools() + skill tools → allTools
   g. 工具循环（最多 maxIterations=20 次）：
      i.   CallLLM(cfg, systemPrompt, messages, toolDefs) → blocks
      ii.  构造 assistant Message(blocks)，追加到 messages
      iii. Store.SaveMessage(sessionID, assistantMsg)
      iv.  遍历 blocks：
           - text → Channel.Write(text)
           - thinking → Channel.Write("[thinking] " + thinking)（可选）
           - tool_use → 执行工具，收集结果
      v.   如果没有 tool_use blocks → break（结束工具循环）
      vi.  构造 user Message（包含所有 tool_result blocks），追加到 messages
      vii. Store.SaveMessage(sessionID, toolResultMsg)
4. 返回 nil
```

#### 工具执行

```go
// executeTool 在工具列表中找到对应工具并执行
func executeTool(tools []Tool, name string, input json.RawMessage) (string, bool)
```

- 按 name 查找 Tool
- 调用 `tool.Execute(input)`
- 返回 (result, found)
- 找不到返回 `("unknown tool: {name}", false)`

#### tool_result 消息格式

当 assistant 返回 tool_use blocks 时，构造 tool_result 消息：

```go
// Anthropic API 要求 tool_result 是 user role 的消息
toolResultMsg := Message{
    Role: "user",
    Content: []ContentBlock{
        {
            Type:      "tool_result",
            ToolUseID: toolUseBlock.ID,
            Content:   result,    // 工具执行结果文本
            IsError:   err != nil,
        },
        // ... 可能有多个 tool_result（如果 assistant 一次调用了多个工具）
    },
}
```

### channel.go

CLI 渠道实现：

```go
// CLIChannel 通过 stdin/stdout 与用户交互
type CLIChannel struct {
    scanner *bufio.Scanner
}

// NewCLIChannel 创建 CLI 渠道
func NewCLIChannel() *CLIChannel

// Read 从 stdin 读取一行用户输入
func (c *CLIChannel) Read() (string, error)

// Write 输出文本到 stdout
func (c *CLIChannel) Write(text string) error
```

实现要点：
- `Read()`: 打印提示符 `> `，然后 `scanner.Scan()` 读取一行
- `Write()`: `fmt.Println(text)` 输出到 stdout
- 处理 EOF（Ctrl+D）→ 返回 `io.EOF`

### main.go

程序入口：

```go
func main() {
    // 1. 解析参数
    workspace := flag.String("workspace", ".", "path to agent workspace")
    sessionID := flag.String("session", "", "session ID (default: generate new)")
    flag.Parse()

    // 2. 加载配置
    cfg, err := LoadConfig(*workspace)
    // handle error

    // 3. 生成 session ID（如果未指定）
    if *sessionID == "" {
        *sessionID = generateSessionID() // 格式: "YYYYMMDD-HHMMSS"
    }

    // 4. 打开 Store
    store, err := OpenStore(filepath.Join(*workspace, "data", "store.db"))
    // handle error
    defer store.Close()

    // 5. 创建 Agent
    agent := &Agent{
        Config:    cfg,
        Store:     store,
        Channel:   NewCLIChannel(),
        SessionID: *sessionID,
    }

    // 6. 运行
    if err := agent.Run(); err != nil {
        // 如果是 io.EOF，正常退出
        if errors.Is(err, io.EOF) {
            fmt.Println("\nBye!")
            return
        }
        log.Fatal(err)
    }
}
```

#### Session ID 生成

```go
func generateSessionID() string {
    return time.Now().Format("20060102-150405")
}
```

#### 欢迎信息

```go
fmt.Fprintf(os.Stderr, "gobot session=%s workspace=%s\n", sessionID, workspace)
fmt.Fprintf(os.Stderr, "Type /quit to exit\n")
```

## 验证

```bash
go build ./...
go vet ./...
```

## 参考

- PLAN.md §六（代码结构 — main.go, agent.go, channel.go）
- PLAN.md §七（Phase 0 — CLI 对话 + Claude API + 内置工具 + SQLite + 记忆）
- PLAN.md §五（上下文窗口 — compaction beta header 在 provider 里处理）
