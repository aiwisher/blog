package router

import (
	"blog/handler/config"

	"github.com/gin-gonic/gin"
)

// registerConfig 注册配置相关路由：前台站点配置与后台配置管理。
func registerConfig(r *gin.Engine, admin *gin.RouterGroup) {
	// 站点基础配置（标题、副标题、举报邮箱、前台限制参数）：GET /get_site_config。
	r.GET("/get_site_config", config.Front.GetSiteConfig)
	r.GET("/get_legal_docs", config.Front.GetLegalDocs)

	// 后台配置管理。
	admin.GET("/config/list", config.Admin.List)
	admin.POST("/config", config.Admin.Create)
	admin.PUT("/config/:id", config.Admin.Update)
	admin.DELETE("/config/:id", config.Admin.Delete)
}
