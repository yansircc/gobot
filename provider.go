package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type apiRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
	Tools     []ToolDef `json:"tools,omitempty"`
	Thinking  *thinking `json:"thinking,omitempty"`
}

type thinking struct {
	Type         string `json:"type"`
	BudgetTokens int    `json:"budget_tokens"`
}

type apiResponse struct {
	Content    []ContentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

var httpClient = &http.Client{Timeout: 60 * time.Second}

// CallLLM 调用 Anthropic Messages API
// 发送对话历史 + 系统提示 + 工具定义，返回 assistant 响应的 content blocks
func CallLLM(cfg *Config, system string, messages []Message, tools []ToolDef) ([]ContentBlock, error) {
	reqBody := apiRequest{
		Model:     cfg.Model,
		MaxTokens: cfg.MaxTokens,
		System:    system,
		Messages:  messages,
		Thinking:  &thinking{Type: "enabled", BudgetTokens: 4096},
	}
	if len(tools) > 0 {
		reqBody.Tools = tools
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	endpoint := cfg.BaseURL + "/v1/messages"
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("x-api-key", cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("anthropic-beta", "interleaved-thinking-2025-05-14,token-efficient-tools-2025-02-19")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// 截取 body 摘要，最多 200 字节
		summary := string(respBody)
		if len(summary) > 200 {
			summary = summary[:200] + "..."
		}
		return nil, fmt.Errorf("anthropic: status %d: %s", resp.StatusCode, summary)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if apiResp.Error != nil {
		return nil, fmt.Errorf("anthropic: %s: %s", apiResp.Error.Type, apiResp.Error.Message)
	}

	fmt.Fprintf(os.Stderr, "[tokens] in=%d out=%d\n", apiResp.Usage.InputTokens, apiResp.Usage.OutputTokens)

	return apiResp.Content, nil
}
