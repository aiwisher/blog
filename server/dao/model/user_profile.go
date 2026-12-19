package model

import "time"

const TableNameUserProfile = "user_profile"

// UserProfile 用户个人信息，和 user 表一对一。
// 技术领域、兴趣爱好、社交账号这些列表字段以 JSON 文本存储，接口层负责编解码。
type UserProfile struct {
	UserID         int64     `gorm:"column:user_id;type:bigint unsigned;primaryKey;autoIncrement:false;comment:用户ID" json:"user_id"`
	Avatar         string    `gorm:"column:avatar;type:varchar(255);not null;default:'';comment:头像地址" json:"avatar"`
	Signature      string    `gorm:"column:signature;type:varchar(255);not null;default:'';comment:个性签名" json:"signature"`
	Address        string    `gorm:"column:address;type:varchar(128);not null;default:'';comment:现居地址" json:"address"`
	Github         string    `gorm:"column:github;type:varchar(128);not null;default:'';comment:GitHub 账号或主页" json:"github"`
	Education      string    `gorm:"column:education;type:text;comment:毕业院校与求学经历" json:"education"`
	WorkExperience string    `gorm:"column:work_experience;type:text;comment:工作经历与就业情况" json:"work_experience"`
	SocialAccounts string    `gorm:"column:social_accounts;type:text;comment:社交账号列表(JSON)" json:"social_accounts"`
	TechFields     string    `gorm:"column:tech_fields;type:text;comment:技术领域列表(JSON)" json:"tech_fields"`
	Hobbies        string    `gorm:"column:hobbies;type:text;comment:兴趣爱好列表(JSON)" json:"hobbies"`
	PinnedArticles string    `gorm:"column:pinned_articles;type:text;comment:置顶文章ID列表(JSON)" json:"pinned_articles"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName UserProfile's table name
func (*UserProfile) TableName() string {
	return TableNameUserProfile
}
