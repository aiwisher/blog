package config

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"time"
)

const (
	ArticleConfigGroup       = "article"
	KeyAIMaxContentRunes     = "article.ai_max_content_runes"
	KeyAIPromptMaxRunes      = "article.ai_prompt_max_runes"
	KeyAITimeoutSeconds      = "article.ai_timeout_seconds"
	KeyViewDedupeMinutes     = "article.view_dedupe_minutes"
	defaultAIMaxContentRunes = 6000
	defaultAIPromptMaxRunes  = 4000
	defaultAITimeoutSeconds  = 60
	defaultViewDedupeMinutes = 30
)

// ArticleSettings 是文章 AI 写作与浏览量去重的时间/长度配置。
type ArticleSettings struct {
	AIMaxContentRunes int
	AIPromptMaxRunes  int
	AITimeout         time.Duration
	ViewDedupeWindow  time.Duration
}

func defaultArticleSettings() ArticleSettings {
	return ArticleSettings{
		AIMaxContentRunes: defaultAIMaxContentRunes,
		AIPromptMaxRunes:  defaultAIPromptMaxRunes,
		AITimeout:         defaultAITimeoutSeconds * time.Second,
		ViewDedupeWindow:  defaultViewDedupeMinutes * time.Minute,
	}
}

// LoadArticleSettings 读取 config 表 article 分组配置，缺失或非法时回退默认值。
func LoadArticleSettings() ArticleSettings {
	s := defaultArticleSettings()
	s.AIMaxContentRunes = dao.ConfigInt(KeyAIMaxContentRunes, s.AIMaxContentRunes, 100, 1000000)
	s.AIPromptMaxRunes = dao.ConfigInt(KeyAIPromptMaxRunes, s.AIPromptMaxRunes, 100, 1000000)
	s.AITimeout = time.Duration(dao.ConfigInt(KeyAITimeoutSeconds, int(s.AITimeout/time.Second), 5, 600)) * time.Second
	s.ViewDedupeWindow = time.Duration(dao.ConfigInt(KeyViewDedupeMinutes, int(s.ViewDedupeWindow/time.Minute), 1, 1440)) * time.Minute
	return s
}

// EnsureArticleDefaults 确保 config 表存在文章默认配置项。
func EnsureArticleDefaults() error {
	s := defaultArticleSettings()
	return dao.EnsureConfigDefaults([]model.Config{
		{Name: KeyAIMaxContentRunes, Value: strconv.Itoa(s.AIMaxContentRunes), GroupName: ArticleConfigGroup},
		{Name: KeyAIPromptMaxRunes, Value: strconv.Itoa(s.AIPromptMaxRunes), GroupName: ArticleConfigGroup},
		{Name: KeyAITimeoutSeconds, Value: strconv.Itoa(int(s.AITimeout / time.Second)), GroupName: ArticleConfigGroup},
		{Name: KeyViewDedupeMinutes, Value: strconv.Itoa(int(s.ViewDedupeWindow / time.Minute)), GroupName: ArticleConfigGroup},
	})
}
