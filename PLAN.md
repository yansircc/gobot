# gobot 开发计划

> 四轮迭代推翻 → 对比 gobot/nanoclaw/OpenClaw → 压缩至生成规则

---

## 一、生成规则

三条规则，替代整个架构图：

**R1**: 文件在 workspace 里 ⟹ 它就是能力。不需要注册。

**R2**: 每条消息到来 ⟹ 重新扫描。不需要热加载机制。

**R3**: Agent 能写自己的目录 ⟹ 自进化。不需要进化框架。

Runtime 是唯一的"物理定律"：`scan → prompt → loop → store`。其余一切由 R1-R3 涌现。

---

## 二、不变量

1. **Workspace = Identity**。重启、迁移、`cp -r`，身份守恒。
2. **写入 = 记忆**。Agent 往磁盘写的任何东西，下条消息自动可见。对话历史是 SQLite 里的写入，长期记忆是文件系统里的写入。同一个动作的两个投影。

---

## 三、对偶

| A | B | 共同结构 |
|---|---|---------|
| CLAUDE.md | system prompt | 同一身份，文件态 vs 运行态 |
| skill（有 scripts/） | tool definition | 同一能力，人可读 vs 机可读 |
| `memory/` 文件 | SQLite 对话行 | 同一记忆，长期 vs 短期 |
| skill（无 scripts/） | skill（有 scripts/） | 同一概念，知识 vs 可执行知识 |

---

## 四、Workspace 结构

```
my-agent/                           ← 这个目录就是一个 Agent
├── CLAUDE.md                       ← 身份（唯一必需文件）
├── skills/                         ← 能力（知识 + 工具统一）
│   └── {name}/
│       ├── SKILL.md                ← 描述 + 指令
│       └── scripts/                ← 可选。有就是可执行能力
├── memory/
│   ├── MEMORY.md                   ← 长期记忆（Agent 自己写）
│   └── YYYY-MM-DD.md              ← 日记（Agent 自己决定写不写）
└── data/
    ├── config.toml                 ← API key + channels（仅凭证）
    └── store.db                    ← 对话历史（自动创建）
```

**文件系统就是 API：**
- 新能力？往 `skills/` 放一个目录
- 改人格？编辑 `CLAUDE.md`
- 克隆？`cp -r`
- 版本控制？`git init`
- Agent 进化自己？`file_write` 写文件，下条消息自动生效

---

## 五、关键约束

### Claude 直连

只用 Anthropic Messages API。不做多 Provider 抽象，不做 OpenAI 兼容层。一个 Provider，零接口。

### 宿主机全权限

`file_read`、`file_write`、`shell_exec` 不做沙箱。宿主机全部能力对 Agent 可用。这是特性，不是缺陷——部署在 Mac 上就能操作 Mac 的一切。安全边界交给部署层（容器或信任）。

### 内置工具 = 最小集

`file_read`、`file_write`、`shell_exec`。其余一切皆 skill。

### Skill = Tool 的对偶

没有 `tools/` 目录。Skill 有 `scripts/` 子目录就是可执行能力，没有就是纯知识。运行时扫描 `skills/*/SKILL.md`，解析 frontmatter 决定如何注入。

### 记忆

Runtime 构建 prompt 时：

```
system_prompt = read("CLAUDE.md")
              + read("memory/MEMORY.md")
              + read("memory/" + today + ".md")
              + scan("skills/*/SKILL.md")
```

Agent 通过 `file_write` 写 `memory/` = 记住。Runtime 下次读取 = 回忆。没有记忆 API，读写就是记忆。

### 定时任务

一个 `skills/cron/SKILL.md` 教会 Agent 用 `shell_exec` 操作宿主机的 crontab/launchd。不在运行时里建调度器。

### 上下文窗口

Claude API 内置 server-side compaction（beta `compact-2026-01-12`），接近阈值时自动摘要。不在应用层实现滑动窗口、手动摘要、分段压缩。

Runtime 启用 compaction + CLAUDE.md 中告诉 Agent "重要信息写入 memory/"。上下文丢失的只是已经"记住"的东西。**记忆不在上下文窗口里，在磁盘上。**

工具输出加 max length 截断（`shell_exec`、`file_read`），防止单次调用撑爆窗口。

### 自进化 — 涌现，不是功能

```
R1（文件即能力）+ R2（自动重扫）+ R3（Agent 能写文件）= 自进化
```

无需任何额外代码。

---

## 六、代码结构

```
gobot/
├── main.go           # 入口 + 消息分发
├── agent.go          # Agent struct + Run() 核心循环
├── workspace.go      # 扫描 CLAUDE.md + skills/ + memory/
├── provider.go       # Claude Messages API 客户端
├── channel.go        # Channel 接口 + CLI（Phase 1: +Telegram）
├── tools.go          # 内置工具 (file_read, file_write, shell_exec)
├── store.go          # SQLite 对话历史
└── go.mod
```

### 依赖

| 依赖 | 用途 |
|------|------|
| `modernc.org/sqlite` | SQLite（纯 Go，无 CGO） |
| `github.com/BurntSushi/toml` | TOML 解析（仅凭证） |

Phase 1 加 `gopkg.in/telebot.v4`（Telegram）。

---

## 七、分阶段实施

### Phase 0 — 能跑

```
目标：CLI 对话 + Claude API + 内置工具 + SQLite + 记忆
验证：创建 CLAUDE.md → gobot → CLI 对话 → 工具调用 → 记忆持久化
```

### Phase 1 — 日常可用

```
目标：+Telegram + skill 自动发现（含 scripts/ 执行）
验证：Telegram 对话 → Agent 自创 skill → 下次对话自动可用
```

### Phase 2 — 按需扩展（每项独立）

- 更多渠道（Discord、飞书、WhatsApp...）
- 流式响应

---

## 八、设计决策溯源

| 决策 | 选择 | 否决 | 来源 |
|------|------|------|------|
| Claude 直连 | Anthropic Messages API | OpenAI 兼容 / 多 Provider | 只用一个模型，不需要抽象 |
| Skill = Tool | 统一为 skills/ | 分离 tools/ + skills/ | Claude Skills 原生支持 scripts/ |
| 记忆分层 | CLAUDE.md + memory/ | 单文件 AGENT.md | 借鉴 gobot 双层记忆，防止单文件膨胀 |
| 宿主机全权限 | 无沙箱 | workspace 限制 / 容器隔离 | 全权限 = 更强能力，安全交给部署层 |
| 定时调度 | skill（教 Agent 用 crontab） | 内建 CronService | 不在运行时里实现 |
| 热加载 | 每次消息重新扫描 | fsnotify / SIGHUP | 零额外代码 |
| 核心用 struct | Agent struct + Run() | 函数 + 中间件 | 工具循环有内部状态，不是横切关注点 |
| SQLite 存储 | 结构化单文件 | JSONL | nanoclaw 验证 |
| 上下文管理 | Claude API compaction + memory/ | 滑动窗口 / 应用层摘要 | 记忆在磁盘上，compaction 丢的是已记住的 |

---

## 九、与其他项目的定位

| | gobot (Python) | nanoclaw (TS) | OpenClaw (TS) | **本项目 (Go)** |
|---|---|---|---|---|
| 代码量 | ~5,700 | ~3,300 | ~大型 | **<1,000** |
| 依赖 | 12+ | 6 | 大量 | **2 (Phase 0)** |
| 渠道 | 4 | 1 (WhatsApp) | 14+ | **CLI → 渐进加** |
| Provider | 9+ (LiteLLM) | 1 (Claude SDK) | 多 | **1 (Claude)** |
| 自进化 | 无 | 无 | 有（skill 创建） | **原生涌现** |
| 工具扩展 | Python 类 | SDK 内置 | Skill + TS | **任意语言脚本** |
| 部署 | pip install | Node + Docker | Node + pnpm | **单二进制** |
| 核心抽象 | ~10 类 | ~8 模块 | Gateway + Session | **1 struct + 1 目录** |

**OpenClaw 的 145K stars 来自产品打磨和渠道覆盖，不来自架构优势。** 我们的核心体验（Agent 循环 + 自进化 + skill 系统）可以覆盖它的本质，不能覆盖的是工程量（14 渠道、伴侣 App、技能市场）。

**同一只龙虾，我们用 7 个文件画。**

---

## 十、总结

> **三条规则生成整个架构。**
>
> **目录是 Agent 的身体，Runtime 是心跳，写入是记忆，Skill 是能力。**
>
> **宁可优雅不完备，拒绝完备但琐碎。**
