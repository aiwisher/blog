package front

import (
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// LoginReq 是登录请求体，binding:"required" 保证字段不传或为空串时直接报参数错误。
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResp 是登录成功后返回的数据。
// 只暴露前端需要的字段，绝不能把 password_hash 返回给客户端。
type LoginResp struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     int32  `json:"role"`
}

// LoginClaims 是写进 JWT 负载的自定义字段，鉴权中间件验签后再解析出来。
type LoginClaims struct {
	auth.LoginInfo
	jwt.RegisteredClaims
}

// Login 校验用户名和密码，成功后签发 JWT。
func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户名和密码不能为空")
		return
	}

	var u model.User
	err := dao.Db.WithContext(c.Request.Context()).
		Where("username = ?", req.Username).
		First(&u).Error
	// 用户不存在和密码错误必须返回同一条提示，避免攻击者批量枚举用户名。
	// bcrypt.CompareHashAndPassword 返回 nil 才表示密码匹配。
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		helper.Error(c, 1, "用户名或密码错误")
		return
	}

	jc := config.GetJWTConfig()
	now := time.Now()
	claims := LoginClaims{
		UID:       u.ID,
		Role:      u.Role,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(jc.ExpireHours) * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jc.Secret))
	if err != nil {
		helper.Error(c, 1, "登录失败，请稍后重试")
		return
	}

	helper.Success(c, LoginResp{Token: token, Username: u.Username, Role: u.Role}, "登录成功")
}
