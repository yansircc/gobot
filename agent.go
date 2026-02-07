package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const maxIterations = 20

// Agent 是 gobot 的核心运行时
type Agent struct {
	Config    *Config
	Store     *Store
	Channel   Channel
	SessionID string
}

// Run 启动 Agent 主循环
func (a *Agent) Run() error {
	// 加载历史消息
	messages, err := a.Store.LoadMessages(a.SessionID)
	if err != nil {
		return fmt.Errorf("load messages: %w", err)
	}

	// 欢迎信息
	fmt.Fprintf(os.Stderr, "gobot session=%s workspace=%s\n", a.SessionID, a.Config.Workspace)
	fmt.Fprintf(os.Stderr, "Type /quit to exit\n")

	for {
		// 等待用户输入
		input, err := a.Channel.Read()
		if err != nil {
			return err
		}
		if input == "/quit" || input == "/exit" {
			return nil
		}

		// 构造 user 消息
		userMsg := Message{
			Role:    "user",
			Content: []ContentBlock{{Type: "text", Text: input}},
		}
		messages = append(messages, userMsg)
		if err := a.Store.SaveMessage(a.SessionID, userMsg); err != nil {
			return fmt.Errorf("save user message: %w", err)
		}

		// 扫描 workspace
		scan, err := ScanWorkspace(a.Config.Workspace)
		if err != nil {
			return fmt.Errorf("scan workspace: %w", err)
		}

		// 合并工具
		allTools := append(BuiltinTools(), scan.Tools...)
		var toolDefs []ToolDef
		for _, t := range allTools {
			toolDefs = append(toolDefs, t.Def)
		}

		// 工具循环
		for range maxIterations {
			blocks, err := CallLLM(a.Config, scan.SystemPrompt, messages, toolDefs)
			if err != nil {
				return fmt.Errorf("call llm: %w", err)
			}

			// 构造 assistant 消息并保存
			assistantMsg := Message{Role: "assistant", Content: blocks}
			messages = append(messages, assistantMsg)
			if err := a.Store.SaveMessage(a.SessionID, assistantMsg); err != nil {
				return fmt.Errorf("save assistant message: %w", err)
			}

			// 处理 blocks
			var toolResults []ContentBlock
			for _, b := range blocks {
				switch b.Type {
				case "text":
					a.Channel.Write(b.Text)
				case "thinking":
					// 可选：显示思考过程
				case "tool_use":
					result, _ := executeTool(allTools, b.Name, b.Input)
					toolResults = append(toolResults, ContentBlock{
						Type:      "tool_result",
						ToolUseID: b.ID,
						Content:   result,
					})
				}
			}

			// 没有工具调用，结束循环
			if len(toolResults) == 0 {
				break
			}

			// 构造 tool_result 消息并保存
			toolResultMsg := Message{Role: "user", Content: toolResults}
			messages = append(messages, toolResultMsg)
			if err := a.Store.SaveMessage(a.SessionID, toolResultMsg); err != nil {
				return fmt.Errorf("save tool result message: %w", err)
			}
		}
	}
}

// executeTool 在工具列表中找到对应工具并执行
func executeTool(tools []Tool, name string, input json.RawMessage) (string, bool) {
	for _, t := range tools {
		if t.Def.Name == name {
			result, err := t.Execute(input)
			if err != nil {
				return fmt.Sprintf("error: %s", err), true
			}
			return result, true
		}
	}
	return fmt.Sprintf("unknown tool: %s", name), false
}
