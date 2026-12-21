package admin

import (
	"blog/chat"
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func isValidEmail(email string) bool {
	return len(email) <= 128 && emailPattern.MatchString(email)
}

// LoginReq 是登录请求体，支持使用邮箱或系统生成的数字账号 + 密码登录，并必须携带图形验证码完成人机校验。
type LoginReq struct {
	// Email 兼容旧字段名，实际可传邮箱地址或纯数字账号 ID。
	Email       string `json:"email" binding:"required"`
	Password    string `json:"password" binding:"required"`
	CaptchaID   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// LoginResp 是登录成功后返回的数据。
// 只暴露前端需要的字段，绝不能把 password_hash 返回给客户端。
type LoginResp struct {
	ID       int64  `json:"id"`
	Token    string `json:"token"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Role     int32  `json:"role"`
}

// loginManagement 是登录接口的处理器集合。
type loginManagement struct{}

// LoginManagement 是导出的单例，供 router 注册路由时引用。
var LoginManagement loginManagement

func init() {
	LoginManagement = loginManagement{}
}

// parseAccountID 判断登录标识是否为纯数字账号 ID。
func parseAccountID(account string) (int64, bool) {
	if account == "" {
		return 0, false
	}
	for _, r := range account {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	id, err := strconv.ParseInt(account, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// Login 校验邮箱或账号、密码和图形验证码，成功后签发 JWT。
// 请求示例：POST /login {"email":"a@b.com","password":"123456","captcha_id":"...","captcha_code":"Ab3d"}
// 也可用账号登录：{"email":"6434024228", ...}
func (r loginManagement) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "邮箱（或账号）、密码和图形验证码不能为空")
		return
	}

	account := strings.ToLower(strings.TrimSpace(req.Email))
	isEmail := isValidEmail(account)
	accountID, isAccountID := parseAccountID(account)
	if !isEmail && !isAccountID {
		helper.Error(c, 1, "请输入正确的邮箱或账号")
		return
	}
	clientIP := c.ClientIP()
	if !chat.LoginAttemptAllowed(clientIP, account) {
		helper.Error(c, 1, "登录失败次数过多，请稍后再试")
		return
	}
	captchaCode := strings.TrimSpace(req.CaptchaCode)
	if msg := verifyCaptcha(strings.TrimSpace(req.CaptchaID), captchaCode); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var u model.User
	query := dao.Db.WithContext(c.Request.Context())
	var err error
	if isEmail {
		err = query.Where("email = ?", account).First(&u).Error
	} else {
		err = query.Where("id = ?", accountID).First(&u).Error
	}
	// 账号不存在和密码错误必须返回同一条提示，避免攻击者批量枚举账号。
	// bcrypt.CompareHashAndPassword 返回 nil 才表示密码匹配。
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		chat.MarkLoginFailure(clientIP, account)
		helper.Error(c, 1, "邮箱、账号或密码错误")
		return
	}
	chat.ClearLoginFailures(clientIP, account)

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

	jc := config.GetJWTConfig()
	now := time.Now()
	claims := auth.Claims{
		LoginInfo: auth.LoginInfo{
			UID:  u.ID,
			Role: u.Role,
		},
		Ver:       currentVer,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(jc.ExpireHours) * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	signedToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jc.Secret))
	if err != nil {
		helper.Error(c, 1, "登录失败，请稍后重试")
		return
	}

	uid := u.ID
	chat.RecordAudit(uid, "login", "user", &uid, map[string]any{"account": maskAccount(account)}, clientIP)

	helper.Success(c, LoginResp{
		ID:       u.ID,
		Token:    signedToken,
		Nickname: u.Nickname,
		Email:    u.Email,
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
