package profile

import (
	api "blog/api/profile"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/handler/account"
	"blog/handler/chat"
	siteconfig "blog/handler/config"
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
	"gorm.io/gorm"
)

const (
	maxUserNicknameLength = 30
)

// UpdateMyProfile 修改当前登录用户自己的昵称。
// 请求示例：PUT /user/profile {"nickname":"新昵称"}
func (frontHandler) UpdateMyProfile(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req api.UpdateMyProfileReq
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

	helper.Success(c, api.UpdateMyProfileResp{Nickname: nickname}, "个人信息已更新")
}

// UploadMyAvatar 上传当前登录用户自己的头像。
// 请求示例：POST /user/avatar（multipart/form-data，字段名 avatar）
func (frontHandler) UploadMyAvatar(c *gin.Context) {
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
	uploadCfg := siteconfig.LoadUploadSettings()
	if int64(fileHeader.Size) > uploadCfg.AvatarMaxBytes() {
		helper.Error(c, 1, fmt.Sprintf("头像大小不能超过 %dMB", uploadCfg.AvatarMaxSizeMB))
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !uploadCfg.ExtensionAllowed(ext) {
		helper.Error(c, 1, fmt.Sprintf("仅支持 %s 格式的图片", uploadCfg.ExtensionsText()))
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

	helper.Success(c, api.UploadAvatarResp{Avatar: url}, "头像上传成功")
}

// SendChangePasswordCode 向当前登录用户绑定邮箱发送修改密码验证码。
// 请求示例：POST /user/password/code
func (frontHandler) SendChangePasswordCode(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var user model.User
	if err := dao.Db.Select("id, email").First(&user, info.UID).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}
	email, err := helper.DecryptEmail(user.Email)
	if err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	expiresIn, devCode, errMsg := account.SendPasswordChangeEmailCode(email)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, api.SendChangePasswordCodeResp{ExpiresInSeconds: expiresIn, DevCode: devCode}, "验证码已发送")
}

// ChangePassword 修改当前登录用户的密码，需校验原密码和绑定邮箱验证码，修改成功后递增 token_version 使所有旧令牌失效。
// 请求示例：PUT /user/password {"old_password":"old123","new_password":"new123","email_code":"123456"}
func (frontHandler) ChangePassword(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req api.ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入原密码、新密码和邮箱验证码")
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
	if err := dao.Db.Select("id, email, password_hash").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if !helper.VerifyPassword(req.OldPassword, user.PasswordHash) {
		helper.Error(c, 1, "原密码不正确")
		return
	}
	email, err := helper.DecryptEmail(user.Email)
	if err != nil {
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if msg := account.VerifyPasswordChangeEmailCode(email, strings.TrimSpace(req.EmailCode)); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	hash, err := helper.HashPassword(req.NewPassword)
	if err != nil {
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if err := dao.Db.Model(&model.User{}).Where("id = ?", user.ID).Update("password_hash", hash).Error; err != nil {
		log.Printf("更新密码哈希失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "修改密码失败，请稍后重试")
		return
	}
	if err := chat.IncrementTokenVersion(user.ID); err != nil {
		log.Printf("修改密码后递增 token_version 失败 user_id=%d: %v", user.ID, err)
	}

	helper.Success(c, api.ChangePasswordResp{}, "密码修改成功，请使用新密码重新登录")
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
