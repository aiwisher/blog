package admin

import (
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"regexp"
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

// LoginReq 是登录请求体，统一使用邮箱 + 密码登录，并必须携带图形验证码完成人机校验。
type LoginReq struct {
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

// Login 校验邮箱、密码和图形验证码，成功后签发 JWT。
// 请求示例：POST /login {"email":"a@b.com","password":"123456","captcha_id":"...","captcha_code":"Ab3d"}
func (r loginManagement) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "邮箱、密码和图形验证码不能为空")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	captchaCode := strings.TrimSpace(req.CaptchaCode)
	if msg := verifyCaptcha(strings.TrimSpace(req.CaptchaID), captchaCode); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var u model.User
	err := dao.Db.WithContext(c.Request.Context()).
		Where("email = ?", email).
		First(&u).Error
	// 邮箱不存在和密码错误必须返回同一条提示，避免攻击者批量枚举账号。
	// bcrypt.CompareHashAndPassword 返回 nil 才表示密码匹配。
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		helper.Error(c, 1, "邮箱或密码错误")
		return
	}

	jc := config.GetJWTConfig()
	now := time.Now()
	claims := auth.Claims{
		UID:       u.ID,
		Role:      u.Role,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(jc.ExpireHours) * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	signedToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jc.Secret))
	if err != nil {
		helper.Error(c, 1, "登录失败，请稍后重试")
		return
	}

	helper.Success(c, LoginResp{
		ID:       u.ID,
		Token:    signedToken,
		Nickname: u.Nickname,
		Email:    u.Email,
		Role:     u.Role,
	}, "登录成功")
}
