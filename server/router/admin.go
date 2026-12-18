package router

import (
	"blog/handler/admin"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterAdmin 注册后台管理路由和账号公共路由：账号接口无需登录，后台管理接口需要登录且为管理员。
func RegisterAdmin(r *gin.Engine) {
	// ===== 账号（公开，前台与后台共用） =====
	// 登录：POST /login，统一使用邮箱 + 密码 + 图形验证码，
	// 请求体 {"email":"...","password":"...","captcha_id":"...","captcha_code":"..."}
	r.POST("/login", admin.LoginManagement.Login)
	// 发送注册邮箱验证码：POST /send_email_code，先通过图形验证码人机校验再发送，
	// 请求体 {"email":"...","captcha_id":"...","captcha_code":"..."}
	r.POST("/send_email_code", admin.EmailManagement.SendEmailCode)
	// 校验邮箱验证码：POST /verify_email_code，
	// 请求体 {"email":"...","email_code":"123456"}
	r.POST("/verify_email_code", admin.EmailManagement.VerifyEmailCode)
	// 注册：POST /register，自动生成十位数字账号 ID，
	// 请求体 {"nickname":"...","password":"...","email":"...","email_code":"..."}
	r.POST("/register", admin.RegisterManagement.Register)
	// 获取图形验证码：GET /captcha
	r.GET("/captcha", admin.CaptchaManagement.GetCaptcha)

	// ===== 后台管理（需要登录且为管理员） =====
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired, middleware.AdminRequired)
	// 后台文章列表：GET /admin/article/list?page=1&pageSize=10&categoryId=4&keyword=go
	adminGroup.GET("/article/list", admin.ArticleManagement.Index)
	adminGroup.POST("/article", admin.ArticleManagement.Create)
	adminGroup.GET("/article/:id", admin.ArticleManagement.Edit)
	adminGroup.PUT("/article/:id", admin.ArticleManagement.Update)
	adminGroup.DELETE("/article/:id", admin.ArticleManagement.Delete)
	// 后台评论列表：GET /admin/comment/list?page=1&pageSize=10&keyword=go
	adminGroup.GET("/comment/list", admin.CommentManagement.Index)
	adminGroup.DELETE("/comment/:id", admin.CommentManagement.Delete)
	// 后台分类管理：GET/POST /admin/category、PUT/DELETE /admin/category/:id
	adminGroup.GET("/category/list", admin.CategoryManagement.List)
	adminGroup.POST("/category", admin.CategoryManagement.Create)
	adminGroup.PUT("/category/:id", admin.CategoryManagement.Update)
	adminGroup.DELETE("/category/:id", admin.CategoryManagement.Delete)
	// 后台标签管理：GET/POST /admin/tag、PUT/DELETE /admin/tag/:id
	adminGroup.GET("/tag/list", admin.TagManagement.List)
	adminGroup.POST("/tag", admin.TagManagement.Create)
	adminGroup.PUT("/tag/:id", admin.TagManagement.Update)
	adminGroup.DELETE("/tag/:id", admin.TagManagement.Delete)
	// 后台个人资料：GET/PUT /admin/profile、POST /admin/profile/avatar、GET /admin/profile/articles
	adminGroup.GET("/profile", admin.ProfileManagement.GetProfile)
	adminGroup.PUT("/profile", admin.ProfileManagement.UpdateProfile)
	adminGroup.POST("/profile/avatar", admin.ProfileManagement.UploadAvatar)
	adminGroup.GET("/profile/articles", admin.ProfileManagement.GetMyArticles)
}
