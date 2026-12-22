package router

import (
	"blog/handler/front"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterCyberDebate 注册赛博斗蛐蛐相关路由。
// 观看类接口公开但有限流；创建、开始、停止、删除需要登录并叠加频率与配额限制。
func RegisterCyberDebate(r *gin.Engine) {
	r.GET("/cyber-debates",
		middleware.OptionalAuth,
		middleware.RateLimitIP("cyber_list", 2, 20),
		front.ListCyberDebates,
	)
	r.GET("/cyber-debates/:id",
		middleware.OptionalAuth,
		middleware.RateLimitIP("cyber_detail", 2, 30),
		front.GetCyberDebate,
	)
	r.GET("/cyber-debates/:id/events",
		middleware.OptionalAuth,
		middleware.RateLimitIP("cyber_sse", 0.5, 10),
		front.CyberDebateEvents,
	)

	authed := r.Group("/cyber-debates")
	authed.Use(middleware.AuthRequired)
	authed.POST("", middleware.RateLimitUser("cyber_create", 0.1, 3), front.CreateCyberDebate)
	authed.POST("/:id/start", middleware.RateLimitUser("cyber_start", 0.05, 2), front.StartCyberDebate)
	authed.POST("/:id/stop", middleware.RateLimitUser("cyber_stop", 0.2, 5), front.StopCyberDebate)
	authed.DELETE("/:id", middleware.RateLimitUser("cyber_delete", 0.2, 5), front.DeleteCyberDebate)
}
