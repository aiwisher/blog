package article

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"blog/helper"
)

// CompleteArticle 根据标题和已有正文生成需要追加到末尾的补全/续写内容；
// prompt 是本次请求的完整补全提示词，为空时依次回退到配置提示词和内置默认提示词。
func CompleteArticle(ctx context.Context, settings ArticleAISettings, title, content, prompt string) (string, error) {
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
	text, err := deepseekArticleText(ctx, settings, systemPrompt, userPrompt, settings.completeTemperature())
	if err != nil {
		return "", err
	}
	return normalizeMarkdownOutput(text), nil
}

// PolishArticle 在保留原意和 Markdown 结构的前提下润色整篇正文；
// prompt 是本次请求的完整润色提示词，为空时依次回退到配置提示词和内置默认提示词。
func PolishArticle(ctx context.Context, settings ArticleAISettings, title, content, prompt string) (string, error) {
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
	text, err := deepseekArticleText(ctx, settings, systemPrompt, userPrompt, settings.polishTemperature())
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

func deepseekArticleText(ctx context.Context, settings ArticleAISettings, systemPrompt, userPrompt string, temperature float64) (string, error) {
	client := helper.NewDeepSeekClient(settings.DeepSeek)
	resp, err := client.Chat(ctx, []helper.DeepSeekMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}, temperature, settings.maxTokens(), false)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(resp.Content) == "" {
		return "", errors.New("AI 未返回内容")
	}
	if resp.FinishReason == "length" {
		return "", errors.New("AI 输出达到长度上限，内容可能不完整，请缩短正文后重试")
	}
	return resp.Content, nil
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
