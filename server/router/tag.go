package router

import (
	"blog/handler/tag"

	"github.com/gin-gonic/gin"
)

// registerTag 注册标签相关路由：前台标签列表与后台标签管理。
func registerTag(r *gin.Engine, admin *gin.RouterGroup) {
	// 前台标签列表：GET /get_tag_list。
	r.GET("/get_tag_list", tag.Front.GetTagList)

	// 后台标签管理。
	admin.GET("/tag/list", tag.Admin.List)
	admin.POST("/tag", tag.Admin.Create)
	admin.PUT("/tag/:id", tag.Admin.Update)
	admin.DELETE("/tag/:id", tag.Admin.Delete)
}
