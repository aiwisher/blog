package router

import (
	"blog/handler/profile"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerProfile 注册个人资料相关路由：前台资料展示/编辑与后台资料管理。
func registerProfile(r *gin.Engine, admin *gin.RouterGroup) {
	// 首页个人资料卡片：GET /get_profile，公开访问。
	r.GET("/get_profile", profile.Front.GetProfile)
	// 当前登录用户自己的简要资料：GET /get_my_profile，需要登录。
	r.GET("/get_my_profile", middleware.AuthRequired, profile.Front.GetMyProfile)

	// 前台用户自己的资料设置。
	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthRequired)
	userGroup.PUT("/profile", profile.Front.UpdateMyProfile)
	userGroup.POST("/avatar", profile.Front.UploadMyAvatar)
	userGroup.POST("/password/code", profile.Front.SendChangePasswordCode)
	userGroup.PUT("/password", profile.Front.ChangePassword)

	// 后台个人资料管理。
	admin.GET("/profile", profile.Admin.GetProfile)
	admin.PUT("/profile", profile.Admin.UpdateProfile)
	admin.POST("/profile/avatar", profile.Admin.UploadAvatar)
	admin.GET("/profile/articles", profile.Admin.GetMyArticles)
}
