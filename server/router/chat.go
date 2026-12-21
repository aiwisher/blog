package router

import (
	chatHandler "blog/handler/chat"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterChat 注册公共聊天室相关路由。
// 外部通过 /api 前缀访问（Vite 代理/反向代理去掉 /api 后转发到这些路径）。
func RegisterChat(r *gin.Engine) {
	// 健康检查：GET /healthz
	r.GET("/healthz", chatHandler.Healthz)

	// 公共聊天室：历史消息（公开只读）与 WebSocket 升级
	r.GET("/messages", chatHandler.GetMessages)
	r.GET("/ws", chatHandler.WS)

	// 需要聊天室登录态（校验 JWT、封禁状态与 token_version）的接口
	authed := r.Group("")
	authed.Use(middleware.ChatAuthRequired)
	authed.GET("/chat/me", chatHandler.GetMe)
	authed.POST("/messages/:id/recall", chatHandler.RecallMessage)
	authed.POST("/reports", chatHandler.CreateReport)
	authed.POST("/logout", chatHandler.Logout)

	// 管理端聊天室治理接口：需要管理员角色，越权返回真实 HTTP 403
	admin := r.Group("/admin")
	admin.Use(middleware.ChatAdminRequired)
	admin.POST("/mute", chatHandler.AdminMute)
	admin.POST("/kick", chatHandler.AdminKick)
	admin.POST("/ban", chatHandler.AdminBan)
	admin.GET("/chat/banlist", chatHandler.AdminBanList)
	admin.POST("/chat/unban", chatHandler.AdminUnban)
	admin.GET("/chat/muted", chatHandler.AdminMutedList)
	admin.POST("/chat/unmute", chatHandler.AdminUnmute)
	admin.GET("/chat/online", chatHandler.AdminOnlineUsers)
	admin.GET("/chat/users", chatHandler.AdminListUsers)
	admin.GET("/chat/user-comments", chatHandler.AdminUserComments)
	admin.GET("/chat/settings", chatHandler.AdminChatSettings)
	admin.POST("/chat/mute-all", chatHandler.AdminSetGlobalMute)
	admin.GET("/messages", chatHandler.AdminListMessages)
	admin.DELETE("/messages/:id", chatHandler.AdminDeleteMessage)
	admin.GET("/reports", chatHandler.AdminListReports)
	admin.POST("/reports/:id/handle", chatHandler.AdminHandleReport)
	admin.GET("/chat/stats", chatHandler.AdminChatStats)
}
