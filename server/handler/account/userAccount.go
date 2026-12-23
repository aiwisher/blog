package account

import (
	api "blog/api/account"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/handler/chat"
	"blog/helper"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SendChangeEmailCode 向新邮箱发送换绑验证码，要求登录且新邮箱未被其他账号使用。
// 请求示例：POST /user/email/code {"email":"new@b.com"}
func (handler) SendChangeEmailCode(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var req api.SendChangeEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入新邮箱")
		return
	}
	newEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(newEmail) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, email").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	currentEmail, err := helper.DecryptEmail(user.Email)
	if err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	if strings.EqualFold(strings.TrimSpace(currentEmail), newEmail) {
		helper.Error(c, 1, "新邮箱不能与当前邮箱相同")
		return
	}
	newEmailHash := helper.HashEmail(newEmail)
	var bound int64
	if err := dao.Db.Model(&model.User{}).
		Where("email_hash = ? AND id <> ?", newEmailHash, user.ID).
		Count(&bound).Error; err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	if bound > 0 {
		helper.Error(c, 1, "该邮箱已被其他账号使用")
		return
	}

	code, errMsg := reserveEmailCode(emailPurposeChange, newEmail, time.Now())
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	expiresIn, devCode, errMsg := deliverEmailCode(emailPurposeChange, newEmail, code, true)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, api.SendChangeEmailCodeResp{ExpiresInSeconds: expiresIn, DevCode: devCode}, "验证码已发送")
}

// ChangeEmail 校验当前密码与新邮箱验证码后换绑登录邮箱。
// 请求示例：PUT /user/email {"new_email":"new@b.com","email_code":"123456","current_password":"..."}
func (handler) ChangeEmail(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var req api.ChangeEmailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "新邮箱、邮箱验证码和当前密码不能为空")
		return
	}
	newEmail := strings.ToLower(strings.TrimSpace(req.NewEmail))
	if !isValidEmail(newEmail) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	emailCode := strings.TrimSpace(req.EmailCode)
	if emailCode == "" {
		helper.Error(c, 1, "请输入邮箱验证码")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, email, password_hash").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	if !helper.VerifyPassword(req.CurrentPassword, user.PasswordHash) {
		helper.Error(c, 1, "当前密码不正确")
		return
	}
	currentEmail, err := helper.DecryptEmail(user.Email)
	if err != nil {
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	if strings.EqualFold(strings.TrimSpace(currentEmail), newEmail) {
		helper.Error(c, 1, "新邮箱不能与当前邮箱相同")
		return
	}
	newEmailHash := helper.HashEmail(newEmail)
	var bound int64
	if err := dao.Db.Model(&model.User{}).
		Where("email_hash = ? AND id <> ?", newEmailHash, user.ID).
		Count(&bound).Error; err != nil {
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	if bound > 0 {
		helper.Error(c, 1, "该邮箱已被其他账号使用")
		return
	}
	if msg := checkEmailCode(emailPurposeChange, newEmail, emailCode, true); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	encryptedEmail, err := helper.EncryptEmail(newEmail)
	if err != nil {
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	if err := dao.Db.Model(&model.User{}).Where("id = ?", user.ID).
		Updates(map[string]any{"email": encryptedEmail, "email_hash": newEmailHash}).Error; err != nil {
		log.Printf("换绑邮箱失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	uid := user.ID
	chat.ClearLoginFailures(c.ClientIP(), strings.ToLower(strings.TrimSpace(currentEmail)))
	chat.RecordAudit(uid, "change_email", "user", &uid, map[string]any{"email": maskAccount(newEmail)}, c.ClientIP())
	helper.Success(c, api.ChangeEmailResp{Email: helper.MaskEmail(newEmail)}, "邮箱已更新")
}
