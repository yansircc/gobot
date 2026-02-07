# gobot

用 Go 写的极简 AI Agent 框架。811 行代码，2 个依赖。

**三条生成规则：**
- 文件在 workspace 里 → 它就是能力
- 每条消息到来 → 重新扫描
- Agent 能写自己的目录 → 自进化

## 安装

```bash
go install gobot@latest
# 或从源码
git clone https://github.com/xxx/gobot && cd gobot
go build -o gobot .
```

## 快速开始

```bash
# 1. 创建 workspace
mkdir -p my-agent/memory my-agent/skills my-agent/data

# 2. 写身份文件（唯一必需文件）
cat > my-agent/CLAUDE.md << 'EOF'
你是一个有用的 AI 助手。简洁回答，使用用户的语言。
EOF

# 3. 配置 API Key（二选一）
export ANTHROPIC_API_KEY="sk-ant-..."
# 或写入配置文件（见下方「配置」章节）

# 4. 运行
gobot -workspace my-agent
```

进入对话后：
- 输入文本与 Agent 对话
- Agent 可调用 `file_read`、`file_write`、`shell_exec` 工具
- 输入 `/quit` 或 `/exit` 退出
- `Ctrl+D` (EOF) 退出

## 配置

### 环境变量

| 变量 | 说明 |
|------|------|
| `ANTHROPIC_API_KEY` | Anthropic API Key |
| `ANTHROPIC_AUTH_TOKEN` | API Key 备选（兼容代理服务） |
| `ANTHROPIC_BASE_URL` | API 端点（默认 `https://api.anthropic.com`） |
| `GOBOT_MODEL` | 模型名（默认 `claude-sonnet-4-20250514`） |
| `GOBOT_MAX_TOKENS` | 最大输出 token 数（默认 `8192`） |

### config.toml

`{workspace}/data/config.toml`：

```toml
api_key = "sk-ant-..."
base_url = "https://api.anthropic.com"
model = "claude-sonnet-4-20250514"
max_tokens = 8192
```

优先级：**环境变量 > config.toml > 默认值**。

### 使用代理

```bash
# 支持兼容 Anthropic API 的代理服务
export ANTHROPIC_BASE_URL="https://your-proxy.com/api"
export ANTHROPIC_AUTH_TOKEN="your-token"
gobot -workspace my-agent
```

## Workspace 结构

```
my-agent/                    ← 这个目录就是一个 Agent
├── CLAUDE.md                ← 身份（唯一必需文件）
├── skills/                  ← 能力
│   └── {name}/
│       ├── SKILL.md         ← 描述 + 指令
│       └── scripts/         ← 可选。有就是可执行工具
├── memory/
│   ├── MEMORY.md            ← 长期记忆
│   └── 2025-01-01.md        ← 日记
└── data/
    ├── config.toml          ← 配置
    └── store.db             ← 对话历史（自动创建）
```

- **新能力？** 往 `skills/` 放一个目录
- **改人格？** 编辑 `CLAUDE.md`
- **克隆 Agent？** `cp -r my-agent another-agent`
- **版本控制？** `cd my-agent && git init`

## Skills

Skill 是 Agent 的能力单元。有 `scripts/` 目录的 skill 自动成为可调用工具。

### 纯知识 Skill

```
skills/coding-style/
└── SKILL.md          ← 内容注入到 system prompt
```

SKILL.md 的内容每次对话都会被扫描并加入 Agent 的提示词。

### 可执行 Skill

```
skills/search/
├── SKILL.md          ← 描述（成为 tool description）
└── scripts/
    └── search.sh     ← 可执行文件 → 自动注册为工具
```

`scripts/` 下的可执行文件会被自动发现并注册为 LLM 可调用的工具。Agent 调用时传入 `args` 参数。

### 示例：创建一个天气 Skill

```bash
mkdir -p my-agent/skills/weather/scripts

cat > my-agent/skills/weather/SKILL.md << 'EOF'
# Weather

查询指定城市的天气信息。
EOF

cat > my-agent/skills/weather/scripts/weather.sh << 'EOF'
#!/bin/bash
curl -s "wttr.in/${1:-Beijing}?format=3"
EOF
chmod +x my-agent/skills/weather/scripts/weather.sh
```

下次对话时 Agent 就能调用 `weather` 工具了。

## 记忆

Agent 通过文件系统记忆。Runtime 每次对话自动读取：

```
system_prompt = CLAUDE.md
              + memory/MEMORY.md
              + memory/{today}.md
              + skills/*/SKILL.md
```

Agent 用 `file_write` 写入 `memory/` 目录 = 记住。下次对话自动可见 = 回忆。

对话历史存储在 `data/store.db`（SQLite）。用 `-session` 参数可恢复之前的会话：

```bash
gobot -workspace my-agent -session 20250101-120000
```

## Telegram Bot

### 前置条件

1. 找 [@BotFather](https://t.me/BotFather) 创建 Bot，获取 Token
2. 设置 Bot Commands（可选）：
   ```
   start - 开始对话
   reset - 重置会话
   ```

### 配置

在 `data/config.toml` 中添加 Telegram 配置：

```toml
api_key = "sk-ant-..."

[telegram]
token = "123456:ABC-DEF..."       # BotFather 给的 Token
allowed_users = [123456789]       # 可选：限制用户 ID（空 = 允许所有人）
```

### 运行

```bash
# CLI 和 Telegram 同时运行
gobot -workspace my-agent -channel telegram

# 或通过环境变量
TELEGRAM_BOT_TOKEN="123456:ABC-DEF..." gobot -workspace my-agent -channel telegram
```

### 部署建议

Telegram Bot 需要常驻运行。推荐用 systemd 或 Docker：

```bash
# systemd 示例
cat > /etc/systemd/system/gobot.service << EOF
[Unit]
Description=gobot telegram agent
After=network.target

[Service]
ExecStart=/usr/local/bin/gobot -workspace /opt/my-agent -channel telegram
Environment=ANTHROPIC_API_KEY=sk-ant-...
Environment=TELEGRAM_BOT_TOKEN=123456:ABC-DEF...
Restart=always
User=gobot

[Install]
WantedBy=multi-user.target
EOF

systemctl enable --now gobot
```

```dockerfile
# Docker 示例
FROM golang:1.24 AS build
WORKDIR /src
COPY . .
RUN go build -o /gobot .

FROM debian:bookworm-slim
COPY --from=build /gobot /usr/local/bin/gobot
COPY my-agent /workspace
CMD ["gobot", "-workspace", "/workspace", "-channel", "telegram"]
```

### 多用户隔离

每个 Telegram 用户自动获得独立的 session ID（基于 chat ID），对话历史互不干扰。

## 命令行参数

```
gobot [options]

  -workspace string    Agent workspace 路径（默认 "."）
  -session string      会话 ID（默认自动生成：YYYYMMDD-HHMMSS）
  -channel string      消息渠道：cli | telegram（默认 "cli"）
```

## 内置工具

| 工具 | 说明 |
|------|------|
| `file_read` | 读取文件内容（>100KB 自动截断） |
| `file_write` | 写入文件（自动创建父目录） |
| `shell_exec` | 执行 shell 命令（60s 超时，>100KB 截断） |

宿主机全权限，无沙箱。安全边界交给部署层。

## 架构

```
gobot/
├── main.go         # 入口 + 参数解析
├── agent.go        # Agent.Run() 核心循环：scan → prompt → loop → store
├── workspace.go    # 扫描 CLAUDE.md + skills/ + memory/ → system prompt
├── provider.go     # Anthropic Messages API 客户端
├── channel.go      # Channel 接口 + CLI 实现
├── tools.go        # file_read / file_write / shell_exec
├── store.go        # SQLite 对话历史（WAL 模式）
├── types.go        # Message, ContentBlock, Tool, Config
└── go.mod          # 2 个依赖：modernc.org/sqlite + BurntSushi/toml
```

## License

MIT
