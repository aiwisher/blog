package config

// GetSiteConfigReq 无请求参数。
type GetSiteConfigReq struct{}

// ConfigSaveReq 是新增和修改配置共用的请求体。
type ConfigSaveReq struct {
	ID        int64  `json:"-" description:"配置 ID（修改时来自路径参数）"`
	Name      string `json:"name" binding:"required" description:"配置项名称"`
	Value     string `json:"value" description:"配置项的值"`
	GroupName string `json:"group_name" description:"配置项所属分组"`
	Remarks   string `json:"remarks" description:"配置备注，说明含义、单位与使用位置"`
}

// ConfigItem 是后台配置列表中的配置项。
type ConfigItem struct {
	ID        int64  `json:"id" description:"配置 ID"`
	Name      string `json:"name" description:"配置项名称"`
	Value     string `json:"value" description:"配置项的值"`
	GroupName string `json:"group_name" description:"配置项所属分组"`
	Remarks   string `json:"remarks" description:"配置备注，说明含义、单位与使用位置"`
}

// AdminConfigListReq 是后台配置列表查询参数。
type AdminConfigListReq struct {
	Keyword   string `form:"keyword" description:"配置名模糊搜索关键字"`
	GroupName string `form:"group_name" description:"配置分组精确筛选"`
}

// ConfigListResp 是后台配置列表接口的响应数据。
type ConfigListResp struct {
	List   []ConfigItem `json:"list" description:"配置项列表"`
	Groups []string     `json:"groups" description:"全部配置分组名列表"`
}

// SiteConfigResp 是可公开的站点基础配置与前台限制参数。
type SiteConfigResp struct {
	Title                     string   `json:"title" description:"站点标题"`
	Subtitle                  string   `json:"subtitle" description:"站点副标题"`
	ReportEmail               string   `json:"report_email" description:"举报与投诉联系邮箱"`
	AvatarMaxSizeMB           int      `json:"avatar_max_size_mb" description:"头像上传大小上限（MB）"`
	ArticleImageMaxSizeMB     int      `json:"article_image_max_size_mb" description:"文章图片上传大小上限（MB）"`
	AllowedExtensions         []string `json:"allowed_extensions" description:"允许上传的图片扩展名列表"`
	CommentMaxLength          int      `json:"comment_max_length" description:"评论最大字数"`
	ChatMaxMessageLength      int      `json:"chat_max_message_length" description:"聊天消息最大字数"`
	ChatRecallWindowMinutes   int      `json:"chat_recall_window_minutes" description:"聊天消息可撤回时间窗口（分钟）"`
	ChatReportReasonMinLength int      `json:"chat_report_reason_min_length" description:"举报理由最少字数"`
	ChatReportReasonMaxLength int      `json:"chat_report_reason_max_length" description:"举报理由最多字数"`
	ChatMaxMuteMinutes        int      `json:"chat_max_mute_minutes" description:"单次禁言最大分钟数"`
	ChatMaxBanHours           int      `json:"chat_max_ban_hours" description:"限时封禁最大小时数"`
	ChatBanReasonMaxLength    int      `json:"chat_ban_reason_max_length" description:"封禁原因最大字数"`
	ChatMaxClientMsgIDLength  int      `json:"chat_max_client_msg_id_length" description:"聊天客户端消息编号最大长度"`
	ArticleAIMaxContentRunes  int      `json:"article_ai_max_content_runes" description:"AI 写作助手正文最大字数"`
	ArticleAIPromptMaxRunes   int      `json:"article_ai_prompt_max_runes" description:"AI 写作助手提示词最大字数"`
	EmailCodeTTLSeconds       int      `json:"email_code_ttl_seconds" description:"邮箱验证码有效期（秒）"`
	EmailCodeCooldownSeconds  int      `json:"email_code_cooldown_seconds" description:"邮箱验证码发送冷却时间（秒）"`
}

// ConfigCreateResp 是新增配置响应。
type ConfigCreateResp struct {
	ID int64 `json:"id" description:"新建配置的 ID"`
}

// ConfigUpdateResp 是修改配置响应。
type ConfigUpdateResp struct {
	ID int64 `json:"id" description:"被修改配置的 ID"`
}

// DeleteConfigReq 是删除配置请求。
type DeleteConfigReq struct {
	ID int64 `json:"-" description:"配置 ID（来自路径参数）"`
}

// DeleteConfigResp 是删除配置响应。
type DeleteConfigResp struct{}

// LegalTable 是协议内容中的表格。
type LegalTable struct {
	Headers []string   `json:"headers" description:"表头"`
	Rows    [][]string `json:"rows" description:"表格行数据"`
}

// LegalSection 是协议内容中的章节。
type LegalSection struct {
	Heading    string      `json:"heading" description:"章节标题"`
	Anchor     string      `json:"anchor,omitempty" description:"章节锚点"`
	Paragraphs []string    `json:"paragraphs,omitempty" description:"段落列表"`
	Bullets    []string    `json:"bullets,omitempty" description:"要点列表"`
	Footnote   string      `json:"footnote,omitempty" description:"脚注说明"`
	Table      *LegalTable `json:"table,omitempty" description:"表格内容"`
}

// LegalDoc 是一个协议页面的完整内容。
type LegalDoc struct {
	Slug        string         `json:"slug" description:"协议标识"`
	Title       string         `json:"title" description:"协议标题"`
	UpdatedAt   string         `json:"updatedAt" description:"更新日期"`
	EffectiveAt string         `json:"effectiveAt" description:"生效日期"`
	Notice      string         `json:"notice" description:"顶部提示文案"`
	Sections    []LegalSection `json:"sections" description:"协议章节列表"`
}

// GetLegalDocsReq 无请求参数。
type GetLegalDocsReq struct{}

// LegalDocsResp 是协议内容响应。
type LegalDocsResp struct {
	Docs map[string]LegalDoc `json:"docs" description:"按协议标识索引的协议内容"`
}
