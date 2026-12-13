package middleware

import (
	"blog/config"
	"blog/dao/auth"
	"blog/front"
	"blog/helper"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired 校验请求头 Authorization: Bearer <token>，通过后把 uid / role 写入上下文，
// 后续 handler 可以用 c.GetInt64("uid")、c.GetInt32("role") 读取。
// 用法：router.Group("/admin").Use(service.AuthRequired)
func AuthRequired(c *gin.Context) {
	const prefix = "Bearer "
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, prefix) {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		c.Abort()
		return
	}
	token, err := jwt.ParseWithClaims(header[len(prefix):], &front.LoginClaims{}, func(t *jwt.Token) (any, error) {
		// 只接受 HMAC 签名，防止 alg=none 之类的伪造令牌。
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTConfig().Secret), nil
	})
	if err != nil || !token.Valid {
		helper.Error(c, http.StatusUnauthorized, "登录已过期，请重新登录")
		c.Abort()
		return
	}

	claims, ok := token.Claims.(*front.LoginClaims)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "登录状态无效")
		c.Abort()
		return
	}
	auth.Set(c, auth.LoginInfo{
		UID:  claims.UID,
		Role: claims.Role,
	})
	c.Next()
}

// AdminRequired 在 AuthRequired 之后使用，拦下非管理员角色（role != 1）的请求。
func AdminRequired(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok || info.Role != 1 {
		helper.Error(c, http.StatusForbidden, "需要管理员权限")
		c.Abort()
		return
	}
	c.Next()
}
