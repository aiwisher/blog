package router

import (
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// Register 按功能域注册全部 HTTP 路由。
func Register(r *gin.Engine) {
	admin := r.Group("/admin")
	admin.Use(middleware.AuthRequired, middleware.AdminRequired)

	registerAccount(r, admin)
	registerArticle(r, admin)
	registerComment(r, admin)
	registerProfile(r, admin)
	registerCategory(r, admin)
	registerTag(r, admin)
	registerConfig(r, admin)
	registerChat(r)
	registerCyberDebate(r)
}
