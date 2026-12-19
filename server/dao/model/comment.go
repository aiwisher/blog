package model

import "time"

const TableNameComment = "comment"

const (
	CommentStatusPending   int8 = 0
	CommentStatusPublished int8 = 1
	CommentStatusRejected  int8 = 2
)

const (
	CommentAIStatusPending  int8 = 0
	CommentAIStatusReviewed int8 = 1
	CommentAIStatusDoubtful int8 = 2
	CommentAIStatusFailed   int8 = 3
)

// Comment 文章评论表，一条记录对应某位用户对某篇文章的一条评论。
type Comment struct {
	ID           int64      `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement:true;comment:主键ID" json:"id"`
	ArticleID    int64      `gorm:"column:article_id;type:bigint unsigned;not null;index:idx_article_id;comment:文章ID" json:"article_id"`
	UserID       int64      `gorm:"column:user_id;type:bigint unsigned;not null;index:idx_user_id;comment:评论用户ID" json:"user_id"`
	Content      string     `gorm:"column:content;type:varchar(500);not null;comment:评论内容" json:"content"`
	Status       int8       `gorm:"column:status;type:tinyint;not null;default:0;index:idx_status;comment:评论状态：0待审 1已发布 2已驳回" json:"status"`
	AIStatus     int8       `gorm:"column:ai_status;type:tinyint;not null;default:0;index:idx_ai_status;comment:AI审阅状态：0待审阅 1已审阅 2审阅存疑 3审阅失败" json:"ai_status"`
	AIReason     string     `gorm:"column:ai_reason;type:varchar(500);not null;default:'';comment:AI审阅驳回理由或者是存疑理由或者失败原因" json:"ai_reason"`
	AIReviewedAt *time.Time `gorm:"column:ai_reviewed_at;type:datetime;comment:AI审阅完成时间" json:"ai_reviewed_at"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

// TableName Comment's table name
func (*Comment) TableName() string {
	return TableNameComment
}
