package model

import "time"

const TableNameArticleLike = "article_like"

// ArticleLike 文章点赞表，一条记录表示某位用户对某篇文章点过赞。
// (article_id, user_id) 是联合主键，保证同一用户对同一篇文章只能点赞一次。
type ArticleLike struct {
	ArticleID int64     `gorm:"column:article_id;type:bigint unsigned;primaryKey;comment:文章ID" json:"article_id"`
	UserID    int64     `gorm:"column:user_id;type:bigint unsigned;primaryKey;index:idx_user_id;comment:点赞用户ID" json:"user_id"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:点赞时间" json:"created_at"`
}

// TableName ArticleLike's table name
func (*ArticleLike) TableName() string {
	return TableNameArticleLike
}
