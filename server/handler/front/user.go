package front

import (
	"blog/chat"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	maxUserNicknameLength = 30
	maxUserAvatarSize     = 5 << 20 // 5MB
)

// UpdateMyProfileReq 是普通用户修改自己昵称的请求体。
type UpdateMyProfileReq struct {
	Nickname string `json:"nickname" binding:"required"`
}

// UpdateMyProfile 修改当前登录用户自己的昵称。
// 请求示例：PUT /user/profile {"nickname":"新昵称"}
func (r profileManagement) UpdateMyProfile(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req UpdateMyProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "昵称不能为空")
		return
	}
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		helper.Error(c, 1, "昵称不能为空")
		return
	}
	if utf8.RuneCountInString(nickname) > maxUserNicknameLength {
		helper.Error(c, 1, "昵称不能超过 30 个字")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, nickname").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "修改失败，请稍后重试")
		return
	}

	if nickname != user.Nickname {
		err := dao.Db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&model.User{}).
				Where("id = ?", user.ID).
				Update("nickname", nickname).Error; err != nil {
				return err
			}
			// 文章展示作者存的是昵称字符串，改名时只同步自己名下且仍署旧名的文章。
			return tx.Model(&model.Article{}).
				Where("user_id = ? AND author = ?", user.ID, user.Nickname).
				Update("author", nickname).Error
		})
		if err != nil {
			helper.Error(c, 1, "修改失败，请稍后重试")
			return
		}
	}

	helper.Success(c, gin.H{"nickname": nickname}, "个人信息已更新")
}

// UploadMyAvatar 上传当前登录用户自己的头像。
// 请求示例：POST /user/avatar（multipart/form-data，字段名 avatar）
func (r profileManagement) UploadMyAvatar(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		helper.Error(c, 1, "请选择要上传的头像图片")
		return
	}
	if fileHeader.Size > maxUserAvatarSize {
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
	if !strings.HasPrefix(detectUploadImageType(head[:n]), "image/") {
		helper.Error(c, 1, "文件不是有效的图片")
		return
	}

	dir := filepath.Join("uploads", "avatars")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		helper.Error(c, 1, "创建头像目录失败")
		return
	}
	filename := fmt.Sprintf("avatar_%d_%d%s", info.UID, time.Now().UnixNano(), ext)
	dst := filepath.Join(dir, filename)
	if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
		helper.Error(c, 1, "保存头像失败，请稍后重试")
		return
	}
	url := "/uploads/avatars/" + filename

	var profile model.UserProfile
	oldAvatar := ""
	err = dao.Db.Where("user_id = ?", info.UID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = model.UserProfile{UserID: info.UID, Avatar: url}
		if err := dao.Db.Create(&profile).Error; err != nil {
			helper.RemoveUploadFile(url)
			helper.Error(c, 1, "保存头像失败，请稍后重试")
			return
		}
	} else if err != nil {
		helper.RemoveUploadFile(url)
		helper.Error(c, 1, "保存头像失败，请稍后重试")
		return
	} else {
		oldAvatar = profile.Avatar
		if err := dao.Db.Model(&profile).Update("avatar", url).Error; err != nil {
			helper.RemoveUploadFile(url)
			helper.Error(c, 1, "保存头像失败，请稍后重试")
			return
		}
	}
	if oldAvatar != "" && oldAvatar != url {
		helper.RemoveUploadFile(oldAvatar)
	}

	helper.Success(c, gin.H{"avatar": url}, "头像上传成功")
}

// ChangePasswordReq 是修改密码请求体。
type ChangePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ChangePassword 修改当前登录用户的密码，修改成功后递增 token_version 使所有旧令牌失效。
// 请求示例：PUT /user/password {"old_password":"old123","new_password":"new123"}
func (r profileManagement) ChangePassword(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入原密码和新密码")
		return
	}
	if utf8.RuneCountInString(req.NewPassword) < 6 {
		helper.Error(c, 1, "新密码长度不能少于 6 位")
		return
	}
	if len(req.NewPassword) > 72 || utf8.RuneCountInString(req.NewPassword) > 64 {
		helper.Error(c, 1, "新密码长度不能超过 64 个字符")
		return
	}
	if req.NewPassword == req.OldPassword {
		helper.Error(c, 1, "新密码不能与原密码相同")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, password_hash").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)) != nil {
		helper.Error(c, 1, "原密码不正确")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if err := dao.Db.Model(&model.User{}).Where("id = ?", user.ID).Update("password_hash", string(hash)).Error; err != nil {
		log.Printf("更新密码哈希失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if err := chat.IncrementTokenVersion(user.ID); err != nil {
		log.Printf("修改密码后递增 token_version 失败 user_id=%d: %v", user.ID, err)
	}

	helper.Success(c, nil, "密码修改成功，请使用新密码重新登录")
}

// detectUploadImageType 在 http.DetectContentType 的基础上补充 webp 识别。
func detectUploadImageType(head []byte) string {
	contentType := http.DetectContentType(head)
	if contentType == "application/octet-stream" && len(head) >= 12 &&
		string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	return contentType
}
