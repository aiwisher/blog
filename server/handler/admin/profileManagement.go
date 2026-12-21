package admin

import (
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SocialAccount 社交账号展示项。
type SocialAccount struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// PinnedArticle 个人置顶文章，保存时只存 ID，返回时补全展示需要的字段。
type PinnedArticle struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	ViewCount int32     `json:"view_count"`
}

// MyArticleItem 是“我的文章”选择列表中的一项。
type MyArticleItem struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"created_at"`
	ViewCount  int32     `json:"view_count"`
	CategoryID int64     `json:"category_id"`
	TagIDs     []int64   `json:"tag_ids"`
}

// GetMyArticlesResp 是“我的文章”接口的响应数据。
type GetMyArticlesResp struct {
	List []MyArticleItem
}

// ProfileResp 个人信息接口的响应数据。
type ProfileResp struct {
	UserID         int64           `json:"user_id"`
	Nickname       string          `json:"nickname"`
	Email          string          `json:"email"`
	Avatar         string          `json:"avatar"`
	Signature      string          `json:"signature"`
	Address        string          `json:"address"`
	Github         string          `json:"github"`
	Education      string          `json:"education"`
	WorkExperience string          `json:"work_experience"`
	SocialAccounts []SocialAccount `json:"social_accounts"`
	TechFields     []string        `json:"tech_fields"`
	Hobbies        []string        `json:"hobbies"`
	PinnedArticles []PinnedArticle `json:"pinned_articles"`
}

// UpdateProfileReq 是保存个人信息的请求体，所有字段都可选。
type UpdateProfileReq struct {
	Nickname         *string         `json:"nickname"`
	Signature        string          `json:"signature"`
	Address          string          `json:"address"`
	Github           string          `json:"github"`
	Education        string          `json:"education"`
	WorkExperience   string          `json:"work_experience"`
	SocialAccounts   []SocialAccount `json:"social_accounts"`
	TechFields       []string        `json:"tech_fields"`
	Hobbies          []string        `json:"hobbies"`
	PinnedArticleIDs []int64         `json:"pinned_article_ids"`
}

// profileManagement 是后台个人资料管理接口的处理器集合。
type profileManagement struct{}

// ProfileManagement 是导出的单例，供 router 注册路由时引用。
var ProfileManagement profileManagement

func init() {
	ProfileManagement = profileManagement{}
}

// GetProfile 获取当前登录管理员的个人信息，没有记录时自动创建一条空资料。
// 请求示例：GET /admin/profile（需要管理员 Authorization: Bearer <token>）
func (r profileManagement) GetProfile(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, nickname, email").Where("id = ?", info.UID).First(&user).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}

	profile, err := getOrCreateProfile(info.UID)
	if err != nil {
		helper.Error(c, 1, "获取个人信息失败")
		return
	}
	helper.Success(c, buildProfileResp(user, profile), "获取个人信息成功")
}

// GetMyArticles 查询当前登录管理员名下的文章，供“个人置顶”选择使用。
// 请求示例：GET /admin/profile/articles（需要管理员 Authorization: Bearer <token>）
func (r profileManagement) GetMyArticles(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, nickname, email").Where("id = ?", info.UID).First(&user).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}

	list := make([]MyArticleItem, 0)
	if err := dao.Db.Table(model.TableNameArticle).
		Select("id, title, created_at, view_count, category_id").
		Where("user_id = ? AND status = ?", user.ID, model.ArticleStatusPublished).
		Order("id desc").
		Limit(200).
		Scan(&list).Error; err != nil {
		helper.Error(c, 1, "获取我的文章失败")
		return
	}

	// 批量补上每篇文章的标签，前端据此展示和检索。
	if len(list) > 0 {
		ids := make([]int64, 0, len(list))
		for _, item := range list {
			ids = append(ids, item.ID)
		}
		var tagRelations []model.ArticleTag
		if err := dao.Db.Table(model.TableNameArticleTag).
			Select("article_id, tag_id").
			Where("article_id IN ?", ids).
			Find(&tagRelations).Error; err != nil {
			helper.Error(c, 1, "获取文章标签失败")
			return
		}
		tagByArticle := make(map[int64][]int64, len(list))
		for _, relation := range tagRelations {
			tagByArticle[relation.ArticleID] = append(
				tagByArticle[relation.ArticleID], relation.TagID,
			)
		}
		for i := range list {
			list[i].TagIDs = tagByArticle[list[i].ID]
			if list[i].TagIDs == nil {
				list[i].TagIDs = make([]int64, 0)
			}
		}
	}
	helper.Success(c, GetMyArticlesResp{List: list}, "获取我的文章成功")
}

// UpdateProfile 保存当前登录管理员的个人信息。
// 请求示例：PUT /admin/profile（JSON body）
func (r profileManagement) UpdateProfile(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	var req UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "参数格式不正确")
		return
	}

	// 文本字段做长度校验，避免超出数据库列宽或前端渲染过长。
	if utf8.RuneCountInString(req.Signature) > 120 {
		helper.Error(c, 1, "个性签名不能超过 120 个字")
		return
	}
	if utf8.RuneCountInString(req.Address) > 100 {
		helper.Error(c, 1, "现居地址不能超过 100 个字")
		return
	}
	if utf8.RuneCountInString(req.Github) > 120 {
		helper.Error(c, 1, "GitHub 信息不能超过 120 个字")
		return
	}
	if utf8.RuneCountInString(req.Education) > 3000 {
		helper.Error(c, 1, "求学经历不能超过 3000 个字")
		return
	}
	if utf8.RuneCountInString(req.WorkExperience) > 5000 {
		helper.Error(c, 1, "工作经历不能超过 5000 个字")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, nickname, email").Where("id = ?", info.UID).First(&user).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}

	// 昵称允许修改；不传该字段时保持原值。
	newNickname := user.Nickname
	if req.Nickname != nil {
		n := strings.TrimSpace(*req.Nickname)
		if n == "" {
			helper.Error(c, 1, "昵称不能为空")
			return
		}
		if utf8.RuneCountInString(n) > maxNicknameLength {
			helper.Error(c, 1, "昵称不能超过 30 个字")
			return
		}
		newNickname = n
	}

	profile, err := getOrCreateProfile(info.UID)
	if err != nil {
		helper.Error(c, 1, "获取个人信息失败")
		return
	}

	profile.Signature = strings.TrimSpace(req.Signature)
	profile.Address = strings.TrimSpace(req.Address)
	profile.Github = strings.TrimSpace(req.Github)
	profile.Education = strings.TrimSpace(req.Education)
	profile.WorkExperience = strings.TrimSpace(req.WorkExperience)
	profile.SocialAccounts = encodeJSON(cleanSocialAccounts(req.SocialAccounts))
	profile.TechFields = encodeJSON(cleanStringList(req.TechFields, 20, 30))
	profile.Hobbies = encodeJSON(cleanStringList(req.Hobbies, 20, 30))

	// 置顶文章只允许选自己名下的文章，最多 10 篇，顺序按前端提交的顺序保存。
	pinnedIDs, err := filterOwnArticleIDs(user.ID, req.PinnedArticleIDs)
	if err != nil {
		helper.Error(c, 1, "保存置顶文章失败，请稍后重试")
		return
	}
	profile.PinnedArticles = encodeJSON(pinnedIDs)

	// Save 会更新包括空字符串在内的所有字段，清空某项时也能正确落库。
	// 昵称保存在 user 表，文章的展示作者字段也存昵称字符串；改名时只同步
	// 归属当前用户且作者名仍是旧昵称的文章，不改动历史上署名为其他人的文章。
	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		if newNickname != user.Nickname {
			if err := tx.Model(&model.User{}).
				Where("id = ?", user.ID).
				Update("nickname", newNickname).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.Article{}).
				Where("user_id = ? AND author = ?", user.ID, user.Nickname).
				Update("author", newNickname).Error; err != nil {
				return err
			}
		}
		return tx.Save(profile).Error
	})
	if err != nil {
		helper.Error(c, 1, "保存失败，请稍后重试")
		return
	}
	user.Nickname = newNickname
	helper.Success(c, buildProfileResp(user, profile), "个人信息已更新")
}

// UploadAvatar 上传当前登录管理员的头像，保存到 uploads/avatars 并更新资料里的头像地址。
// 请求示例：POST /admin/profile/avatar（multipart/form-data，字段名 avatar）
func (r profileManagement) UploadAvatar(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		helper.Error(c, 1, "请选择要上传的头像图片")
		return
	}
	const maxAvatarSize = 5 << 20 // 5MB
	if fileHeader.Size > maxAvatarSize {
		helper.Error(c, 1, "头像大小不能超过 5MB")
		return
	}

	allowedExt := map[string]struct{}{
		".png": {}, ".jpg": {}, ".jpeg": {}, ".webp": {}, ".gif": {},
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if _, ok := allowedExt[ext]; !ok {
		helper.Error(c, 1, "仅支持 png、jpg、jpeg、webp、gif 格式的图片")
		return
	}

	// 读取文件头判断真实类型，防止把非图片文件改后缀上传。
	file, err := fileHeader.Open()
	if err != nil {
		helper.Error(c, 1, "读取图片失败")
		return
	}
	head := make([]byte, 512)
	n, _ := file.Read(head)
	_ = file.Close()
	if !strings.HasPrefix(detectImageType(head[:n]), "image/") {
		helper.Error(c, 1, "文件不是有效的图片")
		return
	}

	dir := filepath.Join("uploads", "avatars")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		helper.Error(c, 1, "创建头像目录失败")
		return
	}
	dst := filepath.Join(dir, randomFileName(ext))
	if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
		helper.Error(c, 1, "保存头像失败，请稍后重试")
		return
	}

	url := "/uploads/avatars/" + filepath.Base(dst)
	profile, err := getOrCreateProfile(info.UID)
	if err != nil {
		helper.RemoveUploadFile(url)
		helper.Error(c, 1, "获取个人信息失败")
		return
	}
	oldAvatar := profile.Avatar
	profile.Avatar = url
	if err := dao.Db.Save(profile).Error; err != nil {
		helper.RemoveUploadFile(url)
		helper.Error(c, 1, "保存头像失败，请稍后重试")
		return
	}
	if oldAvatar != "" && oldAvatar != url {
		helper.RemoveUploadFile(oldAvatar)
	}
	helper.Success(c, gin.H{"avatar": url}, "头像上传成功")
}

func getOrCreateProfile(userID int64) (*model.UserProfile, error) {
	var profile model.UserProfile
	err := dao.Db.Where("user_id = ?", userID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = model.UserProfile{UserID: userID}
		if err := dao.Db.Create(&profile).Error; err != nil {
			return nil, err
		}
		return &profile, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func buildProfileResp(user model.User, profile *model.UserProfile) ProfileResp {
	return ProfileResp{
		UserID:         user.ID,
		Nickname:       user.Nickname,
		Email:          user.Email,
		Avatar:         profile.Avatar,
		Signature:      profile.Signature,
		Address:        profile.Address,
		Github:         profile.Github,
		Education:      profile.Education,
		WorkExperience: profile.WorkExperience,
		SocialAccounts: decodeSocialAccounts(profile.SocialAccounts),
		TechFields:     decodeStringList(profile.TechFields),
		Hobbies:        decodeStringList(profile.Hobbies),
		PinnedArticles: loadPinnedArticles(profile.PinnedArticles),
	}
}

// filterOwnArticleIDs 去重、截断到 10 篇，并只保留归属当前用户的文章。
func filterOwnArticleIDs(userID int64, ids []int64) ([]int64, error) {
	ordered := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ordered = append(ordered, id)
		if len(ordered) == 10 {
			break
		}
	}
	if len(ordered) == 0 {
		return ordered, nil
	}

	var ownIDs []int64
	if err := dao.Db.Table(model.TableNameArticle).
		Where("user_id = ? AND id IN ? AND status = ?", userID, ordered, model.ArticleStatusPublished).
		Pluck("id", &ownIDs).Error; err != nil {
		return nil, err
	}
	allowed := make(map[int64]struct{}, len(ownIDs))
	for _, id := range ownIDs {
		allowed[id] = struct{}{}
	}

	result := make([]int64, 0, len(ordered))
	for _, id := range ordered {
		if _, ok := allowed[id]; ok {
			result = append(result, id)
		}
	}
	return result, nil
}

// loadPinnedArticles 按保存的顺序补全置顶文章的标题等信息。
func loadPinnedArticles(raw string) []PinnedArticle {
	ids := decodeInt64List(raw)
	result := make([]PinnedArticle, 0, len(ids))
	if len(ids) == 0 {
		return result
	}

	var articles []model.Article
	if err := dao.Db.Select("id, title, created_at, view_count").
		Where("id IN ? AND status = ?", ids, model.ArticleStatusPublished).
		Find(&articles).Error; err != nil {
		return result
	}
	byID := make(map[int64]model.Article, len(articles))
	for _, article := range articles {
		byID[article.ID] = article
	}
	for _, id := range ids {
		article, ok := byID[id]
		if !ok {
			continue
		}
		result = append(result, PinnedArticle{
			ID:        article.ID,
			Title:     article.Title,
			CreatedAt: article.CreatedAt,
			ViewCount: article.ViewCount,
		})
	}
	return result
}

func decodeInt64List(raw string) []int64 {
	list := make([]int64, 0)
	if raw == "" {
		return list
	}
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

func encodeJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func decodeStringList(raw string) []string {
	list := make([]string, 0)
	if raw == "" {
		return list
	}
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

func decodeSocialAccounts(raw string) []SocialAccount {
	list := make([]SocialAccount, 0)
	if raw == "" {
		return list
	}
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

// cleanStringList 去掉空白项和重复项，并限制条数与单项长度。
func cleanStringList(items []string, maxItems, maxLen int) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if utf8.RuneCountInString(item) > maxLen {
			item = string([]rune(item)[:maxLen])
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
		if len(result) == maxItems {
			break
		}
	}
	return result
}

func cleanSocialAccounts(items []SocialAccount) []SocialAccount {
	result := make([]SocialAccount, 0, len(items))
	for _, item := range items {
		url := strings.TrimSpace(item.URL)
		if url == "" {
			continue
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = "主页"
		}
		if utf8.RuneCountInString(name) > 30 {
			name = string([]rune(name)[:30])
		}
		if utf8.RuneCountInString(url) > 255 {
			url = string([]rune(url)[:255])
		}
		result = append(result, SocialAccount{Name: name, URL: url})
		if len(result) == 10 {
			break
		}
	}
	return result
}

// detectImageType 在 http.DetectContentType 的基础上补充 webp 识别。
func detectImageType(head []byte) string {
	contentType := http.DetectContentType(head)
	if contentType == "application/octet-stream" && len(head) >= 12 &&
		string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	return contentType
}

func randomFileName(ext string) string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("avatar_%d%s", time.Now().UnixNano(), ext)
	}
	return hex.EncodeToString(buf) + ext
}
