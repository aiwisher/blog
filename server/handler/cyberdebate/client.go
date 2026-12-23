package cyberdebate

import (
	"context"
	"time"

	"blog/helper"
)

type chatMessage = helper.DeepSeekMessage

func newDeepSeekClient(cfg helper.DeepSeekConfig, timeout time.Duration) *helper.DeepSeekClient {
	cfg.Timeout = timeout
	return helper.NewDeepSeekClient(cfg)
}

// generateStream 直接调用 DeepSeek 流式接口，把增量内容实时交给上层。
func generateStream(ctx context.Context, client *helper.DeepSeekClient, messages []chatMessage, temperature float64, maxTokens int, onDelta func(string) error) (string, error) {
	return client.ChatStream(ctx, messages, temperature, maxTokens, onDelta)
}
