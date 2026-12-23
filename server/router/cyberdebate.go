package router

import (
	"blog/handler/cyberdebate"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerCyberDebate 注册赛博斗蛐蛐相关路由。
// 观看类接口公开但有限流；创建、开始、停止、删除需要登录并叠加频率与配额限制。
func registerCyberDebate(r *gin.Engine) {
	r.GET("/cyber-debates",
		middleware.OptionalAuth,
		middleware.RateLimitIPFromConfig("cyber_list", "rate_limit.cyber_list", 2, 20),
		cyberdebate.Handler.ListCyberDebates,
	)
	r.GET("/cyber-debates/:id",
		middleware.OptionalAuth,
		middleware.RateLimitIPFromConfig("cyber_detail", "rate_limit.cyber_detail", 2, 30),
		cyberdebate.Handler.GetCyberDebate,
	)
	r.GET("/cyber-debates/:id/events",
		middleware.OptionalAuth,
		middleware.RateLimitIPFromConfig("cyber_sse", "rate_limit.cyber_sse", 0.5, 10),
		cyberdebate.Handler.CyberDebateEvents,
	)

	authed := r.Group("/cyber-debates")
	authed.Use(middleware.AuthRequired)
	authed.POST("", middleware.RateLimitUserFromConfig("cyber_create", "rate_limit.cyber_create", 0.1, 3), cyberdebate.Handler.CreateCyberDebate)
	authed.POST("/:id/start", middleware.RateLimitUserFromConfig("cyber_start", "rate_limit.cyber_start", 0.05, 2), cyberdebate.Handler.StartCyberDebate)
	authed.POST("/:id/stop", middleware.RateLimitUserFromConfig("cyber_stop", "rate_limit.cyber_stop", 0.2, 5), cyberdebate.Handler.StopCyberDebate)
	authed.DELETE("/:id", middleware.RateLimitUserFromConfig("cyber_delete", "rate_limit.cyber_delete", 0.2, 5), cyberdebate.Handler.DeleteCyberDebate)
}
