package ai

import (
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
	articleCompleteMaxTokens = 8192
	articlePolishMaxTokens   = 8192
	articleTextClientTimeout = 65 * time.Second
)

// CompleteArticle 根据标题和已有正文生成需要追加到末尾的补全/续写内容；
// prompt 是本次请求的完整补全提示词，为空时依次回退到配置提示词和内置默认提示词。
func CompleteArticle(ctx context.Context, settings Settings, title, content, prompt string) (string, error) {
	if settings.UseMock() {
		return mockCompleteArticle(title, content), nil
	}
	systemPrompt := strings.TrimSpace(prompt)
	if systemPrompt == "" {
		systemPrompt = settings.ArticleCompletePrompt
	}
	if strings.TrimSpace(systemPrompt) == "" {
		systemPrompt = DefaultArticleCompletePrompt
	}
	userPrompt := fmt.Sprintf(
		"文章标题：%s\n\n已有正文：\n%s\n\n请输出需要补全/续写的新内容。",
		displayArticleTitle(title),
		content,
	)
	text, err := deepseekText(ctx, settings, systemPrompt, userPrompt, articleCompleteMaxTokens, 0.7)
	if err != nil {
		return "", err
	}
	return normalizeMarkdownOutput(text), nil
}

// PolishArticle 在保留原意和 Markdown 结构的前提下润色整篇正文；
// prompt 是本次请求的完整润色提示词，为空时依次回退到配置提示词和内置默认提示词。
func PolishArticle(ctx context.Context, settings Settings, title, content, prompt string) (string, error) {
	if settings.UseMock() {
		return mockPolishArticle(content), nil
	}
	systemPrompt := strings.TrimSpace(prompt)
	if systemPrompt == "" {
		systemPrompt = settings.ArticlePolishPrompt
	}
	if strings.TrimSpace(systemPrompt) == "" {
		systemPrompt = DefaultArticlePolishPrompt
	}
	userPrompt := fmt.Sprintf(
		"文章标题：%s\n\n正文：\n%s",
		displayArticleTitle(title),
		content,
	)
	text, err := deepseekText(ctx, settings, systemPrompt, userPrompt, articlePolishMaxTokens, 0.3)
	if err != nil {
		return "", err
	}
	return normalizeMarkdownOutput(text), nil
}

func displayArticleTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "（未填写，请根据正文内容推断主题）"
	}
	return title
}

// deepseekText 调用 DeepSeek Chat Completions 接口并返回纯文本结果。
func deepseekText(ctx context.Context, settings Settings, systemPrompt, userPrompt string, maxTokens int, temperature float64) (string, error) {
	reqBody := chatRequest{
		Model: settings.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := strings.TrimRight(settings.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)

	client := &http.Client{Timeout: articleTextClientTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用 DeepSeek 失败：%w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", fmt.Errorf("读取 DeepSeek 响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("DeepSeek 返回状态码 %d：%s", resp.StatusCode, truncateRunes(strings.TrimSpace(string(body)), 200))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("解析 DeepSeek 响应失败：%w", err)
	}
	if chatResp.Error != nil && chatResp.Error.Message != "" {
		return "", fmt.Errorf("DeepSeek 错误：%s", truncateRunes(chatResp.Error.Message, 200))
	}
	if len(chatResp.Choices) == 0 || strings.TrimSpace(chatResp.Choices[0].Message.Content) == "" {
		return "", errors.New("AI 未返回内容")
	}
	if chatResp.Choices[0].FinishReason == "length" {
		return "", errors.New("AI 输出达到长度上限，内容可能不完整，请缩短正文后重试")
	}
	return chatResp.Choices[0].Message.Content, nil
}

// normalizeMarkdownOutput 去掉模型偶尔加上的整段 Markdown 代码块包裹。
func normalizeMarkdownOutput(text string) string {
	s := strings.TrimSpace(text)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) < 2 {
		return s
	}
	first := strings.ToLower(strings.TrimSpace(lines[0]))
	last := strings.TrimSpace(lines[len(lines)-1])
	if (first == "```" || first == "```markdown" || first == "```md") && last == "```" {
		return strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	}
	return s
}

func mockCompleteArticle(title, content string) string {
	t := strings.TrimSpace(title)
	if t == "" {
		t = "未命名文章"
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Sprintf(
			"## 概述\n\n本文围绕「%s」展开，介绍核心概念与常见用法。\n\n## 核心内容\n\n- 要点一：基础概念与适用场景\n- 要点二：常见用法与注意事项\n- 要点三：实践中的经验总结\n\n## 小结\n\n（Mock AI 生成的示例内容，配置 DeepSeek API Key 后可获得真实补全。）",
			t,
		)
	}
	return fmt.Sprintf(
		"## 补充内容\n\n围绕「%s」继续补充相关说明与实践建议。\n\n（Mock AI 续写示例，配置 DeepSeek API Key 后可获得真实补全。）",
		t,
	)
}

func mockPolishArticle(content string) string {
	return strings.TrimSpace(content)
}
