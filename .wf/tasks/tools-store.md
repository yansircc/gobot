# Task: tools-store

> 实现内置工具（file_read/file_write/shell_exec）和 SQLite 对话存储。

## 依赖

- `init` — 需要 types.go 中的 Tool, ToolDef, ContentBlock

## 产出文件

- `tools.go` — 内置工具实现
- `store.go` — SQLite 对话存储

## 预估行数

~230 行

---

## 需求

### tools.go

实现三个内置工具，返回 `[]Tool`：

```go
// BuiltinTools 返回内置工具列表
func BuiltinTools() []Tool
```

#### file_read

```json
{
  "name": "file_read",
  "description": "Read the contents of a file at the given path. Returns the file content as text. Use this to examine existing files.",
  "input_schema": {
    "type": "object",
    "properties": {
      "path": { "type": "string", "description": "Absolute or relative path to the file to read" }
    },
    "required": ["path"]
  }
}
```

实现：
- `os.ReadFile(path)`
- 如果文件大于 100KB（100*1024 字节），截断并追加 `\n... [truncated, showing first 100KB of {totalSize} bytes]`
- 错误时返回错误信息字符串（不是 Go error，工具结果始终是 string）

#### file_write

```json
{
  "name": "file_write",
  "description": "Write content to a file at the given path. Creates parent directories if needed. Overwrites existing files.",
  "input_schema": {
    "type": "object",
    "properties": {
      "path": { "type": "string", "description": "Absolute or relative path to the file to write" },
      "content": { "type": "string", "description": "Content to write to the file" }
    },
    "required": ["path", "content"]
  }
}
```

实现：
- `os.MkdirAll(filepath.Dir(path), 0o755)` 确保父目录存在
- `os.WriteFile(path, []byte(content), 0o644)`
- 成功返回 `"wrote {len} bytes to {path}"`

#### shell_exec

```json
{
  "name": "shell_exec",
  "description": "Execute a shell command and return its output (stdout + stderr combined). Use this for running programs, installing packages, or any system operation.",
  "input_schema": {
    "type": "object",
    "properties": {
      "command": { "type": "string", "description": "Shell command to execute" }
    },
    "required": ["command"]
  }
}
```

实现：
- `exec.Command("sh", "-c", command)`
- `cmd.CombinedOutput()` 获取 stdout+stderr
- 输出截断：超过 100KB 时截断
- 超时：60 秒（用 `context.WithTimeout`）
- 如果命令失败（exit code != 0），返回输出 + `\n[exit code: {code}]`
- 工具结果始终是 string，不返回 Go error

#### 工具输入解析

每个工具的 Execute 函数接收 `json.RawMessage`，需要解析为对应的结构：

```go
// 示例
type fileReadInput struct {
    Path string `json:"path"`
}
var input fileReadInput
if err := json.Unmarshal(raw, &input); err != nil {
    return "invalid input: " + err.Error(), nil
}
```

### store.go

SQLite 对话存储，WAL 模式：

```go
// Store 管理对话历史的 SQLite 存储
type Store struct {
    db *sql.DB
}

// OpenStore 打开或创建 SQLite 数据库
// 路径通常是 {workspace}/data/store.db
func OpenStore(dbPath string) (*Store, error)

// SaveMessage 保存一条消息到指定 session
func (s *Store) SaveMessage(sessionID string, msg Message) error

// LoadMessages 加载指定 session 的所有消息（按时间排序）
func (s *Store) LoadMessages(sessionID string) ([]Message, error)

// Close 关闭数据库连接
func (s *Store) Close() error
```

#### 数据库 Schema

```sql
CREATE TABLE IF NOT EXISTS messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    role TEXT NOT NULL,
    content TEXT NOT NULL,  -- JSON 编码的 []ContentBlock
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id);
```

#### 实现要点

1. **OpenStore**:
   - `os.MkdirAll(filepath.Dir(dbPath), 0o755)` 确保目录存在
   - 打开 SQLite: `sql.Open("sqlite", dbPath)` （使用 `modernc.org/sqlite` 驱动）
   - 设置 WAL 模式: `PRAGMA journal_mode=WAL`
   - 执行建表 SQL
   - import: `_ "modernc.org/sqlite"` （driver 名称是 `"sqlite"`）

2. **SaveMessage**:
   - 将 `msg.Content` JSON 编码为字符串
   - INSERT INTO messages

3. **LoadMessages**:
   - SELECT FROM messages WHERE session_id = ? ORDER BY id
   - 解析 JSON content 回 `[]ContentBlock`
   - 返回 `[]Message`

## 验证

```bash
go build ./...
go vet ./...
```

## 参考

- PLAN.md §五（内置工具 = 最小集）
- PLAN.md §五（宿主机全权限 — 无沙箱）
- PLAN.md §六（依赖 — modernc.org/sqlite）
