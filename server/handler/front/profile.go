package front

import (
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProfileSocialAccount 是个人资料中的社交账号展示项。
type ProfileSocialAccount struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ProfileStats 是个人卡片上的站点统计信息。
type ProfileStats struct {
	ArticleCount int64 `json:"article_count"`
	TagCount     int64 `json:"tag_count"`
}

// ProfileResp 是首页个人资料接口的响应数据。
type ProfileResp struct {
	UserID         int64                  `json:"user_id"`
	Nickname       string                 `json:"nickname"`
	Email          string                 `json:"email"`
	Avatar         string                 `json:"avatar"`
	Signature      string                 `json:"signature"`
	Address        string                 `json:"address"`
	Github         string                 `json:"github"`
	Education      string                 `json:"education"`
	WorkExperience string                 `json:"work_experience"`
	SocialAccounts []ProfileSocialAccount `json:"social_accounts"`
	TechFields     []string               `json:"tech_fields"`
	Hobbies        []string               `json:"hobbies"`
	Stats          ProfileStats           `json:"stats"`
}

// profileManagement 是前台个人资料接口的处理器集合。
type profileManagement struct{}

// ProfileManagement 是导出的单例，供 router 注册路由时引用。
var ProfileManagement profileManagement

func init() {
	ProfileManagement = profileManagement{}
}

// GetProfile 返回站点管理员（role=1）的完整个人资料和站点统计，供首页个人卡片展示。
// 请求示例：GET /get_profile（无需登录）
func (r profileManagement) GetProfile(c *gin.Context) {
	resp := &ProfileResp{
		SocialAccounts: make([]ProfileSocialAccount, 0),
		TechFields:     make([]string, 0),
		Hobbies:        make([]string, 0),
	}

	if err := dao.Db.Model(&model.Article{}).
		Where("status = ?", model.ArticleStatusPublished).
		Count(&resp.Stats.ArticleCount).Error; err != nil {
		helper.Error(c, 1, "获取站点统计失败")
		return
	}
	if err := dao.Db.Model(&model.Tag{}).Count(&resp.Stats.TagCount).Error; err != nil {
		helper.Error(c, 1, "获取站点统计失败")
		return
	}

	var user model.User
	err := dao.Db.Select("id, nickname, email").
		Where("role = ?", 1).
		Order("id asc").
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		helper.Success(c, resp, "获取个人信息成功")
		return
	}
	if err != nil {
		helper.Error(c, 1, "获取个人信息失败")
		return
	}

	var profile model.UserProfile
	err = dao.Db.Where("user_id = ?", user.ID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = model.UserProfile{UserID: user.ID}
	} else if err != nil {
		helper.Error(c, 1, "获取个人信息失败")
		return
	}

	resp.UserID = user.ID
	resp.Nickname = user.Nickname
	resp.Email = user.Email
	resp.Avatar = profile.Avatar
	resp.Signature = profile.Signature
	resp.Address = profile.Address
	resp.Github = profile.Github
	resp.Education = profile.Education
	resp.WorkExperience = profile.WorkExperience
	resp.SocialAccounts = decodeProfileSocialAccounts(profile.SocialAccounts)
	resp.TechFields = decodeProfileStringList(profile.TechFields)
	resp.Hobbies = decodeProfileStringList(profile.Hobbies)

	helper.Success(c, resp, "获取个人信息成功")
}

// MyProfileResp 是当前登录用户自己的简要资料。
type MyProfileResp struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Avatar   string `json:"avatar"`
}

// GetMyProfile 返回当前登录用户自己的昵称、邮箱和头像，供前台顶栏展示。
// 请求示例：GET /get_my_profile（需要登录）
func (r profileManagement) GetMyProfile(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, nickname, email").First(&user, info.UID).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}

	avatar := ""
	var profile model.UserProfile
	err := dao.Db.Select("avatar").Where("user_id = ?", user.ID).First(&profile).Error
	if err == nil {
		avatar = profile.Avatar
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		helper.Error(c, 1, "获取个人信息失败")
		return
	}

	helper.Success(c, MyProfileResp{
		UserID:   user.ID,
		Nickname: user.Nickname,
		Email:    user.Email,
		Avatar:   avatar,
	}, "获取个人信息成功")
}

func decodeProfileStringList(raw string) []string {
	list := make([]string, 0)
	if raw == "" {
		return list
	}
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

func decodeProfileSocialAccounts(raw string) []ProfileSocialAccount {
	list := make([]ProfileSocialAccount, 0)
	if raw == "" {
		return list
	}
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}
