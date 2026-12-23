package profile

import (
	"mime/multipart"
	"time"
)

// GetProfileReq 无请求参数。
type GetProfileReq struct{}

// GetMyProfileReq 无请求参数。
type GetMyProfileReq struct{}

// ProfileSocialAccount 是个人资料中的社交账号展示项。
type ProfileSocialAccount struct {
	Name string `json:"name" description:"社交平台名称"`
	URL  string `json:"url" description:"社交账号主页链接"`
}

// ProfileStats 是个人卡片上的站点统计信息。
type ProfileStats struct {
	ArticleCount int64 `json:"article_count" description:"站点已发布文章总数"`
	TagCount     int64 `json:"tag_count" description:"站点标签总数"`
}

// FrontProfileResp 是首页个人资料接口的响应数据。
type FrontProfileResp struct {
	UserID         int64                  `json:"user_id" description:"站点管理员用户 ID"`
	Nickname       string                 `json:"nickname" description:"站点管理员昵称"`
	Avatar         string                 `json:"avatar" description:"头像地址"`
	Signature      string                 `json:"signature" description:"个人签名"`
	Address        string                 `json:"address" description:"所在地"`
	Github         string                 `json:"github" description:"GitHub 账号或主页"`
	Education      string                 `json:"education" description:"教育经历"`
	WorkExperience string                 `json:"work_experience" description:"工作经历"`
	SocialAccounts []ProfileSocialAccount `json:"social_accounts" description:"社交账号列表"`
	TechFields     []string               `json:"tech_fields" description:"技术领域标签列表"`
	Hobbies        []string               `json:"hobbies" description:"兴趣爱好列表"`
	Stats          ProfileStats           `json:"stats" description:"站点统计信息"`
}

// MyProfileResp 是当前登录用户自己的简要资料。
type MyProfileResp struct {
	UserID   int64  `json:"user_id" description:"用户 ID"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Email    string `json:"email" description:"脱敏后的绑定邮箱"`
	Avatar   string `json:"avatar" description:"用户头像地址"`
}

// UpdateMyProfileReq 是普通用户修改自己昵称的请求体。
type UpdateMyProfileReq struct {
	Nickname string `json:"nickname" binding:"required" description:"新的用户昵称"`
}

// UpdateMyProfileResp 是修改昵称响应。
type UpdateMyProfileResp struct {
	Nickname string `json:"nickname" description:"修改后的用户昵称"`
}

// UploadAvatarReq 是上传当前用户头像的请求体（multipart/form-data，字段名 avatar）。
type UploadAvatarReq struct {
	Avatar *multipart.FileHeader `form:"avatar" binding:"required" description:"上传的头像图片文件"`
}

// UploadAvatarResp 是上传头像响应。
type UploadAvatarResp struct {
	Avatar string `json:"avatar" description:"上传后可访问的头像地址"`
}

// ChangePasswordReq 是修改密码请求体。
type ChangePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required" description:"当前登录密码的 SHA-256 摘要"`
	NewPassword string `json:"new_password" binding:"required" description:"新密码的 SHA-256 十六进制摘要"`
	EmailCode   string `json:"email_code" binding:"required" description:"发送到绑定邮箱的修改密码验证码"`
}

// ChangePasswordResp 是修改密码响应。
type ChangePasswordResp struct{}

// SendChangePasswordCodeReq 无请求参数。
type SendChangePasswordCodeReq struct{}

// SendChangePasswordCodeResp 是发送修改密码邮箱验证码的响应。
type SendChangePasswordCodeResp struct {
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"验证码有效期，单位秒"`
	DevCode          string `json:"dev_code,omitempty" description:"开发模式下返回的验证码明文，生产环境不返回"`
}

// AdminGetProfileReq 无请求参数。
type AdminGetProfileReq struct{}

// SocialAccount 是后台个人资料中的社交账号。
type SocialAccount struct {
	Name string `json:"name" description:"社交平台名称"`
	URL  string `json:"url" description:"社交账号主页链接"`
}

// PinnedArticle 是个人置顶文章。
type PinnedArticle struct {
	ID        int64     `json:"id" description:"文章 ID"`
	Title     string    `json:"title" description:"文章标题"`
	CreatedAt time.Time `json:"created_at" description:"文章创建时间"`
	ViewCount int32     `json:"view_count" description:"文章浏览次数"`
}

// MyArticleItem 是“我的文章”选择列表中的一项。
type MyArticleItem struct {
	ID         int64     `json:"id" description:"文章 ID"`
	Title      string    `json:"title" description:"文章标题"`
	CreatedAt  time.Time `json:"created_at" description:"文章创建时间"`
	ViewCount  int32     `json:"view_count" description:"文章浏览次数"`
	CategoryID int64     `json:"category_id" description:"所属分类 ID"`
	TagIDs     []int64   `json:"tag_ids" description:"关联的标签 ID 列表"`
}

// GetMyArticlesReq 无请求参数。
type GetMyArticlesReq struct{}

// GetMyArticlesResp 是“我的文章”接口的响应数据。
type GetMyArticlesResp struct {
	List []MyArticleItem `description:"当前管理员名下的文章列表"`
}

// AdminProfileResp 是后台个人信息接口的响应数据。
type AdminProfileResp struct {
	UserID         int64           `json:"user_id" description:"管理员用户 ID"`
	Nickname       string          `json:"nickname" description:"管理员昵称"`
	Email          string          `json:"email" description:"管理员绑定邮箱"`
	Avatar         string          `json:"avatar" description:"头像地址"`
	Signature      string          `json:"signature" description:"个人签名"`
	Address        string          `json:"address" description:"所在地"`
	Github         string          `json:"github" description:"GitHub 账号或主页"`
	Education      string          `json:"education" description:"教育经历"`
	WorkExperience string          `json:"work_experience" description:"工作经历"`
	SocialAccounts []SocialAccount `json:"social_accounts" description:"社交账号列表"`
	TechFields     []string        `json:"tech_fields" description:"技术领域标签列表"`
	Hobbies        []string        `json:"hobbies" description:"兴趣爱好列表"`
	PinnedArticles []PinnedArticle `json:"pinned_articles" description:"个人置顶文章列表"`
}

// UpdateProfileReq 是保存个人信息的请求体，所有字段都可选。
type UpdateProfileReq struct {
	Nickname         *string         `json:"nickname" description:"新的用户昵称，不传表示不修改"`
	Signature        string          `json:"signature" description:"个人签名"`
	Address          string          `json:"address" description:"所在地"`
	Github           string          `json:"github" description:"GitHub 账号或主页"`
	Education        string          `json:"education" description:"教育经历"`
	WorkExperience   string          `json:"work_experience" description:"工作经历"`
	SocialAccounts   []SocialAccount `json:"social_accounts" description:"社交账号列表"`
	TechFields       []string        `json:"tech_fields" description:"技术领域标签列表"`
	Hobbies          []string        `json:"hobbies" description:"兴趣爱好列表"`
	PinnedArticleIDs []int64         `json:"pinned_article_ids" description:"个人置顶文章 ID 顺序列表"`
}

// AdminUploadAvatarReq 是后台上传头像的请求体（multipart/form-data，字段名 avatar）。
type AdminUploadAvatarReq struct {
	Avatar *multipart.FileHeader `form:"avatar" binding:"required" description:"上传的头像图片文件"`
}

// AdminUploadAvatarResp 是后台上传头像响应。
type AdminUploadAvatarResp struct {
	Avatar string `json:"avatar" description:"上传后可访问的头像地址"`
}
