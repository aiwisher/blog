package admin

import (
	"blog/chat"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// userAccountManagement 是登录用户账号安全相关接口的处理器集合：
// 换绑邮箱、注销账号。它们挂在前台 /user 路由组下，复用 admin 包内的邮箱验证码与图形验证码能力。
type userAccountManagement struct{}

// UserAccountManagement 是导出的单例，供 router 注册路由时引用。
var UserAccountManagement userAccountManagement

func init() {
	UserAccountManagement = userAccountManagement{}
}

// SendChangeEmailCode 向新邮箱发送换绑验证码，要求登录、图形验证码校验且新邮箱未被其他账号使用。
// 请求示例：POST /user/email/code {"email":"new@b.com","captcha_id":"...","captcha_code":"Ab3d"}
func (r userAccountManagement) SendChangeEmailCode(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var req SendEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入新邮箱和图形验证码")
		return
	}
	newEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(newEmail) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	if msg := verifyCaptcha(strings.TrimSpace(req.CaptchaID), strings.TrimSpace(req.CaptchaCode)); msg != "" {
		helper.Error(c, 1, msg)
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
	if strings.EqualFold(strings.TrimSpace(user.Email), newEmail) {
		helper.Error(c, 1, "新邮箱不能与当前邮箱相同")
		return
	}
	var bound int64
	if err := dao.Db.Model(&model.User{}).
		Where("email = ? AND id <> ?", newEmail, user.ID).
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
	resp, errMsg := deliverEmailCode(emailPurposeChange, newEmail, code, true)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, resp, "验证码已发送")
}

// ChangeEmailReq 是换绑邮箱请求体。
type ChangeEmailReq struct {
	NewEmail        string `json:"new_email" binding:"required"`
	EmailCode       string `json:"email_code" binding:"required"`
	CurrentPassword string `json:"current_password" binding:"required"`
}

// ChangeEmail 校验当前密码与新邮箱验证码后换绑登录邮箱。
// 请求示例：PUT /user/email {"new_email":"new@b.com","email_code":"123456","current_password":"..."}
func (r userAccountManagement) ChangeEmail(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var req ChangeEmailReq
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
	if strings.EqualFold(strings.TrimSpace(user.Email), newEmail) {
		helper.Error(c, 1, "新邮箱不能与当前邮箱相同")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		helper.Error(c, 1, "当前密码不正确")
		return
	}
	var bound int64
	if err := dao.Db.Model(&model.User{}).
		Where("email = ? AND id <> ?", newEmail, user.ID).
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

	if err := dao.Db.Model(&model.User{}).Where("id = ?", user.ID).
		Update("email", newEmail).Error; err != nil {
		log.Printf("换绑邮箱失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "换绑邮箱失败，请稍后重试")
		return
	}
	uid := user.ID
	chat.ClearLoginFailures(c.ClientIP(), strings.ToLower(strings.TrimSpace(user.Email)))
	chat.RecordAudit(uid, "change_email", "user", &uid, map[string]any{"email": maskAccount(newEmail)}, c.ClientIP())
	helper.Success(c, gin.H{"email": newEmail}, "邮箱已更新")
}

// DeleteAccountReq 是注销账号请求体。
type DeleteAccountReq struct {
	Password string `json:"password" binding:"required"`
}

// DeleteMyAccount 注销当前登录账号：校验密码后匿名化账号与资料、清理点赞与头像、作废所有令牌并断开聊天连接。
// 评论与聊天记录保留用于内容连续性与合规留存，但统一匿名展示为“已注销用户”。
// 请求示例：POST /user/account/delete {"password":"..."}
func (r userAccountManagement) DeleteMyAccount(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}
	var req DeleteAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入当前密码")
		return
	}

	var user model.User
	if err := dao.Db.Select("id, role, password_hash").First(&user, info.UID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "用户不存在")
			return
		}
		helper.Error(c, 1, "注销账号失败，请稍后重试")
		return
	}
	if user.Role == 1 {
		helper.Error(c, 1, "管理员账号不支持自助注销，请先转移管理员权限")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		helper.Error(c, 1, "密码不正确")
		return
	}

	invalidHash, err := randomInvalidPasswordHash()
	if err != nil {
		helper.Error(c, 1, "注销账号失败，请稍后重试")
		return
	}

	now := time.Now()
	oldAvatar := ""
	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		var profile model.UserProfile
		if err := tx.Select("avatar").Where("user_id = ?", user.ID).First(&profile).Error; err == nil {
			oldAvatar = profile.Avatar
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// 账号信息匿名化：邮箱改为不可登录占位地址，昵称统一为“已注销用户”，密码哈希置为无效值。
		if err := tx.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]any{
			"email":         fmt.Sprintf("deleted_%d@deleted.local", user.ID),
			"nickname":      "已注销用户",
			"password_hash": invalidHash,
		}).Error; err != nil {
			return err
		}

		// 清空个人资料并解除置顶。
		if err := tx.Model(&model.UserProfile{}).Where("user_id = ?", user.ID).Updates(map[string]any{
			"avatar":          "",
			"signature":       "",
			"address":         "",
			"github":          "",
			"education":       "",
			"work_experience": "",
			"social_accounts": "[]",
			"tech_fields":     "[]",
			"hobbies":         "[]",
			"pinned_articles": "[]",
			"updated_at":      now,
		}).Error; err != nil {
			return err
		}

		// 移除点赞记录并同步扣减对应文章点赞数。
		var likedArticleIDs []int64
		if err := tx.Table(model.TableNameArticleLike).
			Where("user_id = ?", user.ID).
			Pluck("article_id", &likedArticleIDs).Error; err != nil {
			return err
		}
		if len(likedArticleIDs) > 0 {
			if err := tx.Model(&model.Article{}).
				Where("id IN ? AND like_count > 0", likedArticleIDs).
				UpdateColumn("like_count", gorm.Expr("like_count - 1")).Error; err != nil {
				return err
			}
			if err := tx.Where("user_id = ?", user.ID).Delete(&model.ArticleLike{}).Error; err != nil {
				return err
			}
		}

		// 标记账号已注销并递增 token_version，使所有旧 JWT 立即失效。
		res := tx.Model(&model.ChatUserState{}).Where("user_id = ?", user.ID).Updates(map[string]any{
			"deleted_at":    now,
			"token_version": gorm.Expr("token_version + 1"),
			"muted_until":   nil,
			"updated_at":    now,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			state := model.ChatUserState{
				UserID:       user.ID,
				TokenVersion: 1,
				DeletedAt:    &now,
				UpdatedAt:    now,
			}
			if err := tx.Create(&state).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("注销账号失败 user_id=%d: %v", user.ID, err)
		helper.Error(c, 1, "注销账号失败，请稍后重试")
		return
	}

	if oldAvatar != "" {
		helper.RemoveUploadFile(oldAvatar)
	}
	chat.InvalidateAuthState(user.ID)
	uid := user.ID
	chat.RecordAudit(uid, "delete_account", "user", &uid, nil, c.ClientIP())
	if service := chat.Default(); service != nil {
		service.KickUser(uid, chat.CloseCodeSessionInvalid, "账号已注销")
	}
	helper.Success(c, nil, "账号已注销")
}

// randomInvalidPasswordHash 生成无法通过 bcrypt 校验的随机字符串。
func randomInvalidPasswordHash() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "deleted_" + hex.EncodeToString(buf), nil
}
