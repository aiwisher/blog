package middleware

import (
	"blog/dao/auth"
	"blog/handler/chat"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const chatUserContextKey = "chatUser"

func abortChat(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{
		"code": status,
		"msg":  msg,
		"data": nil,
	})
}

func loadChatAuth(c *gin.Context) (*auth.Claims, *chat.User, bool) {
	token := bearerToken(c)
	if token == "" {
		abortChat(c, http.StatusUnauthorized, "请先登录")
		return nil, nil, false
	}
	claims, err := auth.ParseToken(token)
	if err != nil {
		abortChat(c, http.StatusUnauthorized, "未登录或登录已过期")
		return nil, nil, false
	}
	user, err := chat.LoadUserState(claims.UID)
	if err != nil {
		if errors.Is(err, chat.ErrUserNotFound) {
			abortChat(c, http.StatusUnauthorized, "账号不可用")
			return nil, nil, false
		}
		abortChat(c, http.StatusInternalServerError, "服务暂时不可用")
		return nil, nil, false
	}
	if user.Deleted {
		abortChat(c, http.StatusUnauthorized, "账号不可用")
		return nil, nil, false
	}
	if user.IsBannedAt(time.Now()) {
		abortChat(c, http.StatusForbidden, "账号已被封禁")
		return nil, nil, false
	}
	if claims.Ver != user.TokenVersion {
		abortChat(c, http.StatusUnauthorized, "登录状态已失效，请重新登录")
		return nil, nil, false
	}
	return claims, user, true
}

// ChatAuthRequired 是聊天室 REST 接口的鉴权中间件：校验 JWT、封禁状态与 token_version，
// 失败时返回真实 HTTP 401/403。
func ChatAuthRequired(c *gin.Context) {
	claims, user, ok := loadChatAuth(c)
	if !ok {
		return
	}
	auth.Set(c, auth.LoginInfo{UID: claims.UID, Role: claims.Role})
	c.Set(chatUserContextKey, user)
	c.Next()
}

// ChatAdminRequired 校验登录态与管理员角色，失败返回真实 HTTP 401/403。
func ChatAdminRequired(c *gin.Context) {
	claims, user, ok := loadChatAuth(c)
	if !ok {
		return
	}
	if claims.Role != 1 {
		abortChat(c, http.StatusForbidden, "需要管理员权限")
		return
	}
	auth.Set(c, auth.LoginInfo{UID: claims.UID, Role: claims.Role})
	c.Set(chatUserContextKey, user)
	c.Next()
}
