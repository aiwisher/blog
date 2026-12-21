package middleware

import (
	"blog/chat"
	"blog/config"
	"blog/dao/auth"
	"blog/helper"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const bearerPrefix = "Bearer "

// ParseToken 解析并校验 JWT（仅接受 HMAC 签名，防止 alg=none 伪造）。
func ParseToken(raw string) (*auth.Claims, error) {
	parsed, err := jwt.ParseWithClaims(strings.TrimSpace(raw), &auth.Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTConfig().Secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	claims, ok := parsed.Claims.(*auth.Claims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func bearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, bearerPrefix) {
		return ""
	}
	return strings.TrimSpace(header[len(bearerPrefix):])
}

// AuthRequired 校验请求头 Authorization: Bearer <token>，通过后把 uid / role 写入上下文，
// 后续 handler 可以用 auth.Get(c) 读取登录信息。
func AuthRequired(c *gin.Context) {
	token := bearerToken(c)
	if token == "" {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		c.Abort()
		return
	}
	claims, err := ParseToken(token)
	if err != nil {
		helper.Error(c, http.StatusUnauthorized, "登录已过期，请重新登录")
		c.Abort()
		return
	}
	// 全局校验封禁状态与 token_version：被封禁账号不能评论、点赞、改资料等。
	if status, msg := chat.CheckAuthState(claims.UID, claims.Ver); status != 0 {
		if status == http.StatusInternalServerError {
			helper.Error(c, 1, msg)
		} else {
			helper.Error(c, status, msg)
		}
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
	token := bearerToken(c)
	if token == "" {
		c.Next()
		return
	}
	if claims, err := ParseToken(token); err == nil {
		// 封禁或令牌失效时按游客处理公开接口，不写入登录信息。
		if status, _ := chat.CheckAuthState(claims.UID, claims.Ver); status == 0 {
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
