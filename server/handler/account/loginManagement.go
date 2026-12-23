package account

import (
	api "blog/api/account"
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/handler/chat"
	"blog/helper"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func isValidEmail(email string) bool {
	return len(email) <= 128 && emailPattern.MatchString(email)
}

// Login 校验邮箱摘要和密码摘要，成功后签发 JWT。
// 请求示例：POST /login {"email_hash":"<邮箱的 SHA-256 十六进制摘要>","password":"<密码的 SHA-256 十六进制摘要>"}
func (handler) Login(c *gin.Context) {
	var req api.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "邮箱和密码不能为空")
		return
	}

	emailHash := strings.ToLower(strings.TrimSpace(req.EmailHash))
	if len(emailHash) != 64 {
		helper.Error(c, 1, "邮箱或密码错误")
		return
	}
	clientIP := c.ClientIP()
	if !chat.LoginAttemptAllowed(clientIP, emailHash) {
		helper.Error(c, 1, "登录失败次数过多，请稍后再试")
		return
	}

	var u model.User
	err := dao.Db.WithContext(c.Request.Context()).Where("email_hash = ?", emailHash).First(&u).Error
	// 邮箱不存在和密码错误必须返回同一条提示，避免攻击者批量枚举账号。
	if err != nil || !helper.VerifyPassword(req.Password, u.PasswordHash) {
		chat.MarkLoginFailure(clientIP, emailHash)
		helper.Error(c, 1, "邮箱或密码错误")
		return
	}
	chat.ClearLoginFailures(clientIP, emailHash)

	currentVer := chat.GetTokenVersion(u.ID)
	if status, msg := chat.CheckAuthState(u.ID, currentVer); status != 0 {
		if status == http.StatusForbidden {
			chat.RecordAudit(u.ID, "login_blocked", "user", &u.ID, map[string]any{"reason": msg}, clientIP)
			helper.Error(c, http.StatusForbidden, msg)
			return
		}
		if status == http.StatusUnauthorized {
			helper.Error(c, http.StatusUnauthorized, msg)
			return
		}
		helper.Error(c, 1, msg)
		return
	}

	jwtSecret := config.GetJWTSecret()
	expireHours := JWTExpireHours()
	now := time.Now()
	claims := auth.Claims{
		LoginInfo: auth.LoginInfo{
			UID:  u.ID,
			Role: u.Role,
		},
		Ver:       currentVer,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireHours) * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	signedToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jwtSecret))
	if err != nil {
		helper.Error(c, 1, "登录失败，请稍后重试")
		return
	}

	uid := u.ID
	chat.RecordAudit(uid, "login", "user", &uid, map[string]any{"account": maskAccount(emailHash)}, clientIP)

	helper.Success(c, api.LoginResp{
		ID:       u.ID,
		Token:    signedToken,
		Nickname: u.Nickname,
		Role:     u.Role,
	}, "登录成功")
}

// maskAccount 对登录账号做脱敏后再写入审计日志，避免日志里保存完整邮箱/账号。
func maskAccount(account string) string {
	if idx := strings.Index(account, "@"); idx > 0 {
		return account[:1] + "***" + account[idx:]
	}
	runes := []rune(account)
	if len(runes) <= 2 {
		return "***"
	}
	return "**" + string(runes[len(runes)-2:])
}
