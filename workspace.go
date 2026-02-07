package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ScanResult 包含扫描 workspace 的结果
type ScanResult struct {
	SystemPrompt string // 组装好的 system prompt
	Tools        []Tool // 从 skills 发现的可执行工具
}

// ScanWorkspace 扫描 workspace 目录，构建 system prompt 和工具列表
// 每条消息到来时调用（R2: 每条消息重新扫描）
func ScanWorkspace(workspace string) (*ScanResult, error) {
	// 1. CLAUDE.md（必需）
	claudeMD, err := os.ReadFile(filepath.Join(workspace, "CLAUDE.md"))
	if err != nil {
		return nil, fmt.Errorf("read CLAUDE.md: %w", err)
	}

	var sections []string
	sections = append(sections, string(claudeMD))

	// 2. memory/MEMORY.md（可选）
	if s := readFileOr(filepath.Join(workspace, "memory", "MEMORY.md")); s != "" {
		sections = append(sections, "## Memory\n\n"+s)
	}

	// 3. memory/{today}.md（可选）
	today := time.Now().Format("2006-01-02")
	if s := readFileOr(filepath.Join(workspace, "memory", today+".md")); s != "" {
		sections = append(sections, fmt.Sprintf("## Today's Notes (%s)\n\n%s", today, s))
	}

	// 4. Skill 扫描
	var tools []Tool
	skillsDir := filepath.Join(workspace, "skills")
	entries, _ := os.ReadDir(skillsDir)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skillName := e.Name()
		skillDir := filepath.Join(skillsDir, skillName)

		// 读取 SKILL.md
		skillMD := readFileOr(filepath.Join(skillDir, "SKILL.md"))
		if skillMD != "" {
			sections = append(sections, fmt.Sprintf("## Skill: %s\n\n%s", skillName, skillMD))
		}

		// 检查 scripts/ 子目录
		scriptsDir := filepath.Join(skillDir, "scripts")
		scripts, _ := os.ReadDir(scriptsDir)
		var execScripts []os.DirEntry
		for _, s := range scripts {
			if s.IsDir() {
				continue
			}
			info, err := s.Info()
			if err != nil {
				continue
			}
			if info.Mode()&0111 != 0 {
				execScripts = append(execScripts, s)
			}
		}

		for _, s := range execScripts {
			scriptPath := filepath.Join(scriptsDir, s.Name())
			name := skillName
			if len(execScripts) > 1 {
				base := strings.TrimSuffix(s.Name(), filepath.Ext(s.Name()))
				name = skillName + "_" + base
			}
			tools = append(tools, skillToTool(name, scriptPath, skillMD))
		}
	}

	result := &ScanResult{
		SystemPrompt: strings.Join(sections, "\n\n---\n\n"),
		Tools:        tools,
	}
	return result, nil
}

// skillToTool 将 skill 的可执行脚本转为 Tool
func skillToTool(name string, scriptPath string, skillDesc string) Tool {
	desc := extractDescription(skillDesc)
	if desc == "" {
		desc = name
	}

	schema := json.RawMessage(`{"type":"object","properties":{"args":{"type":"string","description":"Arguments to pass to the script"}},"required":[]}`)

	return Tool{
		Def: ToolDef{
			Name:        name,
			Description: desc,
			InputSchema: schema,
		},
		Execute: func(input json.RawMessage) (string, error) {
			var params struct {
				Args string `json:"args"`
			}
			if len(input) > 0 {
				_ = json.Unmarshal(input, &params)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			cmd := exec.CommandContext(ctx, "sh", "-c", scriptPath+" "+params.Args)
			out, err := cmd.CombinedOutput()

			// 截断至 100KB
			const maxLen = 100 * 1024
			result := string(out)
			if len(result) > maxLen {
				result = result[:maxLen] + "\n... (truncated)"
			}

			if err != nil {
				return result, fmt.Errorf("script %s: %w", name, err)
			}
			return result, nil
		},
	}
}

// readFileOr 读取文件内容，如果文件不存在返回空字符串（不报错）
func readFileOr(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// extractDescription 从 markdown 内容提取第一段描述
// 跳过以 # 开头的行，取第一个非空行
func extractDescription(markdown string) string {
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return line
	}
	return ""
}
