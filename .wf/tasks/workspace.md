# Task: workspace

> 实现 workspace 扫描：读取 CLAUDE.md + memory/ + skills/，构建 system prompt，skill→Tool 转换。

## 依赖

- `init` — 需要 types.go 中的 Tool, ToolDef

## 产出文件

- `workspace.go` — workspace 扫描与 prompt 构建

## 预估行数

~150 行

---

## 需求

### workspace.go

实现 workspace 扫描逻辑，遵循 PLAN.md 的生成规则：

> R1: 文件在 workspace 里 ⟹ 它就是能力
> R2: 每条消息到来 ⟹ 重新扫描

```go
// ScanResult 包含扫描 workspace 的结果
type ScanResult struct {
    SystemPrompt string   // 组装好的 system prompt
    Tools        []Tool   // 从 skills 发现的可执行工具
}

// ScanWorkspace 扫描 workspace 目录，构建 system prompt 和工具列表
// 每条消息到来时调用（R2: 每条消息重新扫描）
func ScanWorkspace(workspace string) (*ScanResult, error)
```

#### System Prompt 组装

按以下顺序拼接（用 `\n\n---\n\n` 分隔各段）：

```
1. CLAUDE.md 内容（必需，不存在则报错）
2. memory/MEMORY.md 内容（可选）
3. memory/{today}.md 内容（可选，today = time.Now().Format("2006-01-02")）
4. 每个 skill 的 SKILL.md 内容（可选）
```

格式示例：
```
{CLAUDE.md 内容}

---

## Memory

{MEMORY.md 内容}

---

## Today's Notes ({date})

{today.md 内容}

---

## Skill: {skill-name}

{SKILL.md 内容}
```

如果某个可选文件不存在，跳过该段（不输出标题）。

#### Skill 扫描

扫描 `{workspace}/skills/` 目录下的所有子目录：

```
skills/
├── search/
│   ├── SKILL.md        ← 描述
│   └── scripts/
│       └── search.sh   ← 可执行 → 转为 Tool
└── git/
    └── SKILL.md         ← 纯知识，注入到 system prompt
```

对每个 `skills/{name}/` 目录：

1. 读取 `SKILL.md`，将内容追加到 system prompt
2. 检查是否有 `scripts/` 子目录
3. 如果有 `scripts/`，扫描其中的可执行文件，每个文件生成一个 Tool：

```go
// skillToTool 将 skill 的可执行脚本转为 Tool
func skillToTool(skillName string, scriptPath string, skillDesc string) Tool
```

Tool 定义：
- `name`: `{skill_name}` （如果 scripts/ 下只有一个文件）或 `{skill_name}_{script_basename}`（多个文件时）
- `description`: 从 SKILL.md 的第一段文字提取（`#` 标题后的第一个非空行）
- `input_schema`: 固定为 `{"type":"object","properties":{"args":{"type":"string","description":"Arguments to pass to the script"}},"required":[]}`

Tool 执行逻辑：
- 运行 `sh -c "{scriptPath} {args}"`
- 用 `exec.Command`，CombinedOutput
- 截断同 shell_exec（100KB）
- 超时 60 秒

#### 辅助函数

```go
// readFileOr 读取文件内容，如果文件不存在返回空字符串（不报错）
func readFileOr(path string) string

// extractDescription 从 markdown 内容提取第一段描述
// 跳过以 # 开头的行，取第一个非空行
func extractDescription(markdown string) string
```

## 验证

```bash
go build ./...
go vet ./...
```

## 参考

- PLAN.md §一（生成规则 R1, R2）
- PLAN.md §四（Workspace 结构）
- PLAN.md §五（Skill = Tool 的对偶）
- PLAN.md §五（记忆 — system_prompt 组装）
