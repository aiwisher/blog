package model

import "time"

const TableNameAIReviewLog = "ai_review_log"

// AIReviewLog 记录每次 AI 评论审阅调用，用于统计耗时、token 消耗与排障。
type AIReviewLog struct {
	ID               int64     `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement:true;comment:主键ID" json:"id"`
	CommentID        int64     `gorm:"column:comment_id;type:bigint unsigned;not null;index:idx_comment_id;comment:评论ID" json:"comment_id"`
	Model            string    `gorm:"column:model;type:varchar(64);not null;default:'';comment:审阅模型" json:"model"`
	Success          bool      `gorm:"column:success;type:tinyint(1);not null;default:0;comment:是否成功" json:"success"`
	LatencyMs        int32     `gorm:"column:latency_ms;type:int;not null;default:0;comment:调用耗时(毫秒)" json:"latency_ms"`
	PromptTokens     int32     `gorm:"column:prompt_tokens;type:int;not null;default:0;comment:输入token数" json:"prompt_tokens"`
	CompletionTokens int32     `gorm:"column:completion_tokens;type:int;not null;default:0;comment:输出token数" json:"completion_tokens"`
	Error            string    `gorm:"column:error;type:varchar(500);not null;default:'';comment:失败原因" json:"error"`
	CreatedAt        time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

// TableName AIReviewLog's table name
func (*AIReviewLog) TableName() string {
	return TableNameAIReviewLog
}
