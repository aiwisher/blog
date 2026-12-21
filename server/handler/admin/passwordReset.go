package admin

import (
	"blog/chat"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ResetPasswordReq 是找回密码（重置密码）请求体。
type ResetPasswordReq struct {
	Email       string `json:"email" binding:"required"`
	EmailCode   string `json:"email_code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ResetPassword 通过邮箱验证码重置登录密码，重置成功后递增 token_version 使旧令牌全部失效。
// 请求示例：POST /reset_password {"email":"a@b.com","email_code":"123456","new_password":"new1234"}
func (r loginManagement) ResetPassword(c *gin.Context) {
	var req ResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "邮箱、验证码和新密码不能为空")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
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

	if msg := checkEmailCode(emailPurposeReset, email, strings.TrimSpace(req.EmailCode), true); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var user model.User
	err := dao.Db.Select("id").Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 未注册邮箱同样返回验证码错误，避免通过找回密码接口判断邮箱是否存在。
		helper.Error(c, 1, "验证码错误")
		return
	}
	if err != nil {
		log.Printf("查询重置密码用户失败: %v", err)
		helper.Error(c, 1, "重置密码失败，请稍后重试")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, 1, "重置密码失败，请稍后重试")
		return
	}
	if err := dao.Db.Model(&model.User{}).Where("id = ?", user.ID).Update("password_hash", string(hash)).Error; err != nil {
		log.Printf("重置密码更新失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "重置密码失败，请稍后重试")
		return
	}
	if err := chat.IncrementTokenVersion(user.ID); err != nil {
		log.Printf("重置密码后递增 token_version 失败 user_id=%d: %v", user.ID, err)
	}
	uid := user.ID
	chat.ClearLoginFailures(c.ClientIP(), email)
	chat.RecordAudit(uid, "reset_password", "user", &uid, map[string]any{"email": maskAccount(email)}, c.ClientIP())
	helper.Success(c, nil, "密码重置成功，请使用新密码登录")
}
