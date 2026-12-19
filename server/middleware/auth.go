package middleware

import (
	"blog/config"
	"blog/dao/auth"
	"blog/helper"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired 校验请求头 Authorization: Bearer <token>，通过后把 uid / role 写入上下文，
// 后续 handler 可以用 auth.Get(c) 读取登录信息。
func AuthRequired(c *gin.Context) {
	const prefix = "Bearer "
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, prefix) {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		c.Abort()
		return
	}
	parsed, err := jwt.ParseWithClaims(header[len(prefix):], &auth.Claims{}, func(t *jwt.Token) (any, error) {
		// 只接受 HMAC 签名，防止 alg=none 之类的伪造令牌。
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTConfig().Secret), nil
	})
	if err != nil || !parsed.Valid {
		helper.Error(c, http.StatusUnauthorized, "登录已过期，请重新登录")
		c.Abort()
		return
	}

	claims, ok := parsed.Claims.(*auth.Claims)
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

// OptionalAuth 尝试解析 Authorization 里的 JWT：解析成功就把登录信息写入上下文，
// 未携带或令牌无效也继续放行，供公开接口判断当前登录用户的状态（例如是否已点赞）。
func OptionalAuth(c *gin.Context) {
	const prefix = "Bearer "
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, prefix) {
		c.Next()
		return
	}
	parsed, err := jwt.ParseWithClaims(header[len(prefix):], &auth.Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTConfig().Secret), nil
	})
	if err == nil && parsed.Valid {
		if claims, ok := parsed.Claims.(*auth.Claims); ok {
			auth.Set(c, auth.LoginInfo{
				UID:  claims.UID,
				Role: claims.Role,
			})
		}
	}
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
