package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const maxOutputBytes = 100 * 1024 // 100KB

// BuiltinTools 返回内置工具列表
func BuiltinTools() []Tool {
	return []Tool{fileReadTool(), fileWriteTool(), shellExecTool()}
}

func fileReadTool() Tool {
	return Tool{
		Def: ToolDef{
			Name:        "file_read",
			Description: "Read the contents of a file at the given path. Returns the file content as text. Use this to examine existing files.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"path": {"type": "string", "description": "Absolute or relative path to the file to read"}
				},
				"required": ["path"]
			}`),
		},
		Execute: func(raw json.RawMessage) (string, error) {
			var input struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return "invalid input: " + err.Error(), nil
			}
			data, err := os.ReadFile(input.Path)
			if err != nil {
				return fmt.Sprintf("error reading file: %s", err), nil
			}
			if len(data) > maxOutputBytes {
				return string(data[:maxOutputBytes]) + fmt.Sprintf("\n... [truncated, showing first 100KB of %d bytes]", len(data)), nil
			}
			return string(data), nil
		},
	}
}

func fileWriteTool() Tool {
	return Tool{
		Def: ToolDef{
			Name:        "file_write",
			Description: "Write content to a file at the given path. Creates parent directories if needed. Overwrites existing files.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"path": {"type": "string", "description": "Absolute or relative path to the file to write"},
					"content": {"type": "string", "description": "Content to write to the file"}
				},
				"required": ["path", "content"]
			}`),
		},
		Execute: func(raw json.RawMessage) (string, error) {
			var input struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return "invalid input: " + err.Error(), nil
			}
			if err := os.MkdirAll(filepath.Dir(input.Path), 0o755); err != nil {
				return fmt.Sprintf("error creating directories: %s", err), nil
			}
			if err := os.WriteFile(input.Path, []byte(input.Content), 0o644); err != nil {
				return fmt.Sprintf("error writing file: %s", err), nil
			}
			return fmt.Sprintf("wrote %d bytes to %s", len(input.Content), input.Path), nil
		},
	}
}

func shellExecTool() Tool {
	return Tool{
		Def: ToolDef{
			Name:        "shell_exec",
			Description: "Execute a shell command and return its output (stdout + stderr combined). Use this for running programs, installing packages, or any system operation.",
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"command": {"type": "string", "description": "Shell command to execute"}
				},
				"required": ["command"]
			}`),
		},
		Execute: func(raw json.RawMessage) (string, error) {
			var input struct {
				Command string `json:"command"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return "invalid input: " + err.Error(), nil
			}

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			cmd := exec.CommandContext(ctx, "sh", "-c", input.Command)
			out, err := cmd.CombinedOutput()

			// 截断输出
			output := string(out)
			if len(out) > maxOutputBytes {
				output = string(out[:maxOutputBytes]) + fmt.Sprintf("\n... [truncated, showing first 100KB of %d bytes]", len(out))
			}

			if ctx.Err() == context.DeadlineExceeded {
				return output + "\n[error: command timed out after 60s]", nil
			}
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					return output + fmt.Sprintf("\n[exit code: %d]", exitErr.ExitCode()), nil
				}
				return output + fmt.Sprintf("\n[error: %s]", err), nil
			}
			return output, nil
		},
	}
}
