package router

import (
	chatHandler "blog/handler/chat"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerChat 注册公共聊天室相关路由（外部经 /api 前缀访问）。
func registerChat(r *gin.Engine) {
	// 健康检查：GET /healthz
	r.GET("/healthz", chatHandler.Handler.Healthz)

	// 公共聊天室：历史消息（公开只读）与 WebSocket 升级
	r.GET("/messages", chatHandler.Handler.GetMessages)
	r.GET("/ws", chatHandler.Handler.WS)

	// 需要聊天室登录态（校验 JWT、封禁状态与 token_version）的接口
	authed := r.Group("")
	authed.Use(middleware.ChatAuthRequired)
	authed.GET("/chat/me", chatHandler.Handler.GetMe)
	authed.POST("/messages/:id/recall", chatHandler.Handler.RecallMessage)
	authed.POST("/reports", chatHandler.Handler.CreateReport)
	authed.POST("/logout", chatHandler.Handler.Logout)

	// 管理端聊天室治理接口：需要管理员角色，越权返回真实 HTTP 403
	admin := r.Group("/admin")
	admin.Use(middleware.ChatAdminRequired)
	admin.POST("/mute", chatHandler.Handler.AdminMute)
	admin.POST("/kick", chatHandler.Handler.AdminKick)
	admin.POST("/ban", chatHandler.Handler.AdminBan)
	admin.GET("/chat/banlist", chatHandler.Handler.AdminBanList)
	admin.POST("/chat/unban", chatHandler.Handler.AdminUnban)
	admin.GET("/chat/muted", chatHandler.Handler.AdminMutedList)
	admin.POST("/chat/unmute", chatHandler.Handler.AdminUnmute)
	admin.GET("/chat/online", chatHandler.Handler.AdminOnlineUsers)
	admin.GET("/chat/users", chatHandler.Handler.AdminListUsers)
	admin.GET("/chat/user-comments", chatHandler.Handler.AdminUserComments)
	admin.GET("/chat/settings", chatHandler.Handler.AdminChatSettings)
	admin.POST("/chat/mute-all", chatHandler.Handler.AdminSetGlobalMute)
	admin.GET("/messages", chatHandler.Handler.AdminListMessages)
	admin.DELETE("/messages/:id", chatHandler.Handler.AdminDeleteMessage)
	admin.GET("/reports", chatHandler.Handler.AdminListReports)
	admin.POST("/reports/:id/handle", chatHandler.Handler.AdminHandleReport)
	admin.GET("/chat/stats", chatHandler.Handler.AdminChatStats)
}
