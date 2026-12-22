package cyberdebate

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"blog/handler/ai"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type deepseekRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Stream      bool          `json:"stream"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error json.RawMessage `json:"error"`
}

type deepseekClient struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

func newDeepSeekClient(settings ai.Settings) *deepseekClient {
	return &deepseekClient{
		apiKey:  strings.TrimSpace(settings.APIKey),
		baseURL: strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/"),
		model:   settings.Model,
		http:    &http.Client{Timeout: 3 * time.Minute},
	}
}

// ChatStream 调用 DeepSeek 流式接口，把每段增量通过 onDelta 实时交给上层。
func (c *deepseekClient) ChatStream(ctx context.Context, messages []chatMessage, temperature float64, maxTokens int, onDelta func(string) error) (string, error) {
	payload, err := json.Marshal(deepseekRequest{
		Model:       c.model,
		Messages:    messages,
		Stream:      true,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	})
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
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
		var chunk streamChunk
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

// generateStream 根据配置选择真实 DeepSeek 流式调用或 Mock 生成。
// kind 取值为 speech-pro / speech-con / verdict，仅 Mock 模式用于区分文案。
func generateStream(ctx context.Context, settings ai.Settings, client *deepseekClient, kind string, messages []chatMessage, temperature float64, maxTokens int, onDelta func(string) error) (string, error) {
	if settings.UseMock() || client == nil {
		return mockStream(ctx, kind, onDelta)
	}
	return client.ChatStream(ctx, messages, temperature, maxTokens, onDelta)
}

func mockStream(ctx context.Context, kind string, onDelta func(string) error) (string, error) {
	text := mockText(kind)
	if onDelta != nil {
		runes := []rune(text)
		for i := 0; i < len(runes); i += 8 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			end := i + 8
			if end > len(runes) {
				end = len(runes)
			}
			if err := onDelta(string(runes[i:end])); err != nil {
				return "", err
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(18 * time.Millisecond):
			}
		}
	}
	return text, nil
}

func mockText(kind string) string {
	switch kind {
	case "verdict":
		return `{"winner":"平局","pro_score":82,"con_score":82,"best_debater":"正方一辩","reason":"Mock 模式：双方立论完整、攻防有来有回，难分高下。","summary":"这是一场由本地 Mock 生成的演示辩论，配置 DEEPSEEK_API_KEY 后可体验真实 AI 交锋。"}`
	case "speech-con":
		return "（Mock 反方发言）我方认为，看待这个辩题不能只看表面的好处，更要追问它背后的代价与适用边界。对方辩友的论证建立在理想化的前提之上，忽略了现实中的复杂约束。我方将从反例、成本与长期影响三个层面说明，为什么需要谨慎对待这一立场。"
	default:
		return "（Mock 正方发言）我方坚定支持本场辩题所表达的立场。判断一个观点是否成立，应当回到事实、逻辑与长远价值三个维度：第一，它回应了现实中的真实需求；第二，它具备可验证的实践基础；第三，它带来的收益大于需要承担的代价。基于以上理由，我方认为正方立场更值得支持。"
	}
}
