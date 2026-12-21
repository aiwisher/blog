package chat

import (
	chatcore "blog/chat"
	"blog/middleware"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	Subprotocols:    []string{"chat"},
	CheckOrigin: func(r *http.Request) bool {
		service := chatcore.Default()
		if service == nil {
			return false
		}
		return service.OriginAllowed(r.Header.Get("Origin"))
	},
}

// extractWSToken 优先从 Sec-WebSocket-Protocol 读取 token（避免进入 URL 访问日志），
// 兼容 ?token= 查询参数（仅用于调试/非浏览器客户端）。
func extractWSToken(r *http.Request) string {
	for _, protocol := range websocket.Subprotocols(r) {
		protocol = strings.TrimSpace(protocol)
		if protocol == "" || protocol == "chat" {
			continue
		}
		return protocol
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

func closeAfterUpgrade(c *gin.Context, code int, reason string) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason))
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, _, _ = conn.ReadMessage()
}

// WS 处理 /ws 升级请求：校验 token、封禁状态、token_version、Origin 白名单与 IP 连接数。
func WS(c *gin.Context) {
	service := chatcore.Default()
	if service == nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "聊天室服务未初始化"})
		return
	}

	token := extractWSToken(c.Request)
	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
		return
	}
	claims, err := middleware.ParseToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
		return
	}
	user, err := chatcore.LoadUserState(claims.UID)
	if err != nil {
		if errors.Is(err, chatcore.ErrUserNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "账号不可用"})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	if user.Deleted {
		closeAfterUpgrade(c, chatcore.CloseCodeSessionInvalid, "账号不可用")
		return
	}
	if user.IsBannedAt(time.Now()) {
		closeAfterUpgrade(c, chatcore.CloseCodeBanned, "账号已被封禁")
		return
	}
	if claims.Ver != user.TokenVersion {
		closeAfterUpgrade(c, chatcore.CloseCodeSessionInvalid, "登录状态已失效")
		return
	}

	ip := c.ClientIP()
	if !service.AllowConnection(ip) {
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "连接数过多，请稍后再试"})
		return
	}

	lastID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("last_id")), 10, 64)
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		service.ReleaseConnection(ip)
		return
	}

	wsUser := &chatcore.User{
		ID:             user.ID,
		Nickname:       user.Nickname,
		Role:           user.Role,
		TokenVersion:   claims.Ver,
		RealNameStatus: user.RealNameStatus,
		MutedUntil:     user.MutedUntil,
		BannedForever:  user.BannedForever,
		BannedUntil:    user.BannedUntil,
		Deleted:        user.Deleted,
	}
	service.Serve(conn, wsUser, ip, lastID)
}
