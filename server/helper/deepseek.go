package helper

import (
	"blog/config"
	"blog/dao"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	deepSeekConfigModelKey   = "ai.model"
	deepSeekConfigBaseURLKey = "ai.base_url"
	deepSeekConfigTimeoutKey = "ai.timeout_seconds"

	defaultDeepSeekModel   = "deepseek-chat"
	defaultDeepSeekBaseURL = "https://api.deepseek.com"
	defaultDeepSeekTimeout = 15 * time.Second
)

// DeepSeekConfig 是调用 DeepSeek 接口所需的通用配置。
type DeepSeekConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

// LoadDeepSeekConfig 从环境变量和 config 表读取通用的 DeepSeek 连接配置。
// API Key 只从环境变量 DEEPSEEK_API_KEY 读取，不允许存入 config 表。
func LoadDeepSeekConfig() DeepSeekConfig {
	return DeepSeekConfig{
		APIKey:  config.GetDeepSeekAPIKey(),
		BaseURL: strings.TrimRight(dao.ConfigString(deepSeekConfigBaseURLKey, defaultDeepSeekBaseURL), "/"),
		Model:   dao.ConfigString(deepSeekConfigModelKey, defaultDeepSeekModel),
		Timeout: time.Duration(dao.ConfigInt(deepSeekConfigTimeoutKey, int(defaultDeepSeekTimeout/time.Second), 1, 600)) * time.Second,
	}
}

// DeepSeekMessage 是发送给 DeepSeek 的对话消息。
type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// DeepSeekResult 是一次非流式对话的返回结果。
type DeepSeekResult struct {
	Content          string
	FinishReason     string
	PromptTokens     int32
	CompletionTokens int32
}

type deepSeekRequest struct {
	Model          string                `json:"model"`
	Messages       []DeepSeekMessage     `json:"messages"`
	Stream         bool                  `json:"stream,omitempty"`
	Temperature    float64               `json:"temperature"`
	MaxTokens      int                   `json:"max_tokens,omitempty"`
	ResponseFormat *deepSeekResponseType `json:"response_format,omitempty"`
}

type deepSeekResponseType struct {
	Type string `json:"type"`
}

type deepSeekChatResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type deepSeekStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error json.RawMessage `json:"error"`
}

// DeepSeekClient 封装 DeepSeek 的普通调用与流式调用。
type DeepSeekClient struct {
	cfg  DeepSeekConfig
	http *http.Client
}

// NewDeepSeekClient 根据配置创建客户端；Timeout 未设置时使用默认值。
func NewDeepSeekClient(cfg DeepSeekConfig) *DeepSeekClient {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultDeepSeekTimeout
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	return &DeepSeekClient{
		cfg:  cfg,
		http: &http.Client{Timeout: timeout},
	}
}

// Chat 调用 DeepSeek Chat Completions 接口，jsonMode 为 true 时要求返回 JSON 对象。
func (c *DeepSeekClient) Chat(ctx context.Context, messages []DeepSeekMessage, temperature float64, maxTokens int, jsonMode bool) (DeepSeekResult, error) {
	reqBody := deepSeekRequest{
		Model:       c.cfg.Model,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}
	if jsonMode {
		reqBody.ResponseFormat = &deepSeekResponseType{Type: "json_object"}
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return DeepSeekResult{}, err
	}
	if strings.TrimSpace(c.cfg.APIKey) == "" {
		return DeepSeekResult{}, errors.New("DEEPSEEK_API_KEY 未配置")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return DeepSeekResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return DeepSeekResult{}, fmt.Errorf("调用 DeepSeek 失败：%w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return DeepSeekResult{}, fmt.Errorf("读取 DeepSeek 响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return DeepSeekResult{}, fmt.Errorf("DeepSeek 返回状态码 %d：%s", resp.StatusCode, truncateRunes(strings.TrimSpace(string(body)), 200))
	}

	var chatResp deepSeekChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return DeepSeekResult{}, fmt.Errorf("解析 DeepSeek 响应失败：%w", err)
	}
	if chatResp.Error != nil && chatResp.Error.Message != "" {
		return DeepSeekResult{}, fmt.Errorf("DeepSeek 错误：%s", truncateRunes(chatResp.Error.Message, 200))
	}
	if len(chatResp.Choices) == 0 {
		return DeepSeekResult{}, errors.New("DeepSeek 未返回内容")
	}
	return DeepSeekResult{
		Content:          chatResp.Choices[0].Message.Content,
		FinishReason:     chatResp.Choices[0].FinishReason,
		PromptTokens:     int32(chatResp.Usage.PromptTokens),
		CompletionTokens: int32(chatResp.Usage.CompletionTokens),
	}, nil
}

// ChatStream 调用 DeepSeek 流式接口，把每段增量通过 onDelta 实时交给上层。
func (c *DeepSeekClient) ChatStream(ctx context.Context, messages []DeepSeekMessage, temperature float64, maxTokens int, onDelta func(string) error) (string, error) {
	payload, err := json.Marshal(deepSeekRequest{
		Model:       c.cfg.Model,
		Messages:    messages,
		Stream:      true,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(c.cfg.APIKey) == "" {
		return "", errors.New("DEEPSEEK_API_KEY 未配置")
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("DeepSeek API %d: %s", resp.StatusCode, truncateRunes(strings.TrimSpace(string(errBody)), 200))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 4096), 1024*1024)
	var full strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return full.String(), nil
		}
		var chunk deepSeekStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			return "", fmt.Errorf("DeepSeek stream error: %s", string(chunk.Error))
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta.Content
		if delta == "" {
			continue
		}
		full.WriteString(delta)
		if onDelta != nil {
			if err := onDelta(delta); err != nil {
				return "", err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return full.String(), nil
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
