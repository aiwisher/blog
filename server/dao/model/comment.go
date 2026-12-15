package model

import "time"

const TableNameComment = "comment"

// Comment 文章评论表，一条记录对应某位用户对某篇文章的一条评论。
type Comment struct {
	ID        int64     `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement:true;comment:主键ID" json:"id"`
	ArticleID int64     `gorm:"column:article_id;type:bigint unsigned;not null;index:idx_article_id;comment:文章ID" json:"article_id"`
	UserID    int64     `gorm:"column:user_id;type:bigint unsigned;not null;index:idx_user_id;comment:评论用户ID" json:"user_id"`
	Content   string    `gorm:"column:content;type:varchar(500);not null;comment:评论内容" json:"content"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

// TableName Comment's table name
func (*Comment) TableName() string {
	return TableNameComment
}
