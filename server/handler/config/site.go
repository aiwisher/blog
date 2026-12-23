package config

import (
	api "blog/api/config"
	"blog/handler/account"
	"blog/handler/chat"
	"blog/handler/comment"
	"blog/helper"
	"encoding/json"

	"github.com/gin-gonic/gin"
)

// GetSiteConfig 返回可公开的站点基础配置，以及前端需要的上传、评论、聊天和邮箱验证码限制。
// 请求示例：GET /get_site_config
func (frontHandler) GetSiteConfig(c *gin.Context) {
	cfg := Get()
	uploadCfg := LoadUploadSettings()
	commentCfg := comment.LoadSettings()
	chatCfg := chat.LoadSettings()
	accountCfg := account.LoadSettings()
	articleCfg := LoadArticleSettings()
	helper.Success(c, api.SiteConfigResp{
		Title:                     cfg.Title,
		Subtitle:                  cfg.Subtitle,
		ReportEmail:               cfg.ReportEmail,
		AvatarMaxSizeMB:           uploadCfg.AvatarMaxSizeMB,
		ArticleImageMaxSizeMB:     uploadCfg.ArticleImageMaxSizeMB,
		AllowedExtensions:         uploadCfg.AllowedExtensions,
		CommentMaxLength:          commentCfg.MaxLength,
		ChatMaxMessageLength:      chatCfg.MaxContentRunes,
		ChatRecallWindowMinutes:   int(chatCfg.RecallWindow.Minutes()),
		ChatReportReasonMinLength: chatCfg.ReportReasonMinLength,
		ChatReportReasonMaxLength: chatCfg.ReportReasonMaxLength,
		ChatMaxMuteMinutes:        chatCfg.MaxMuteMinutes,
		ChatMaxBanHours:           chatCfg.MaxBanHours,
		ChatBanReasonMaxLength:    chatCfg.BanReasonMaxLength,
		ChatMaxClientMsgIDLength:  chatCfg.MaxClientMsgIDLen,
		ArticleAIMaxContentRunes:  articleCfg.AIMaxContentRunes,
		ArticleAIPromptMaxRunes:   articleCfg.AIPromptMaxRunes,
		EmailCodeTTLSeconds:       int(accountCfg.EmailCodeTTL.Seconds()),
		EmailCodeCooldownSeconds:  int(accountCfg.EmailCodeCooldown.Seconds()),
	}, "获取站点配置成功")
}

// GetLegalDocs 返回用户协议、隐私政策等协议页面内容，内容存储在 config 表 legal 分组。
// 请求示例：GET /get_legal_docs
func (frontHandler) GetLegalDocs(c *gin.Context) {
	rawDocs := LoadLegalDocs()
	docs := make(map[string]api.LegalDoc, len(rawDocs))
	for slug, raw := range rawDocs {
		var doc api.LegalDoc
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			continue
		}
		docs[slug] = doc
	}
	helper.Success(c, api.LegalDocsResp{Docs: docs}, "获取协议内容成功")
}
