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
	// 找回密码：发送重置密码邮箱验证码、校验验证码并重置密码
	r.POST("/send_reset_password_code", admin.EmailManagement.SendResetPasswordCode)
	r.POST("/reset_password", admin.LoginManagement.ResetPassword)
	// 用一次性票据兑换管理员登录态（前台跳转到后台时使用，避免 JWT 出现在 URL 中）：
	// POST /admin/handoff/exchange {"ticket":"..."}
	r.POST("/admin/handoff/exchange", admin.LoginManagement.ExchangeHandoffTicket)

	// ===== 后台管理（需要登录且为管理员） =====
	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthRequired, middleware.AdminRequired)
	// 后台文章列表：GET /admin/article/list?page=1&pageSize=10&categoryId=4&keyword=go&status=1
	adminGroup.GET("/article/list", admin.ArticleManagement.Index)
	// 后台文章统计：GET /admin/article/stats
	adminGroup.GET("/article/stats", admin.ArticleManagement.Stats)
	adminGroup.POST("/article", admin.ArticleManagement.Create)
	// 后台文章图片上传：POST /admin/article/image（multipart/form-data，字段名 image）
	adminGroup.POST("/article/image", admin.ArticleManagement.UploadImage)
	// 文章 AI 写作助手：POST /admin/article/ai-assist {"title":"...","content":"...","mode":"complete|polish"}
	adminGroup.POST("/article/ai-assist", admin.ArticleManagement.AIAssist)
	adminGroup.GET("/article/:id", admin.ArticleManagement.Edit)
	adminGroup.PUT("/article/:id", admin.ArticleManagement.Update)
	adminGroup.DELETE("/article/:id", admin.ArticleManagement.Delete)
	// 后台评论列表与 AI 审阅：GET /admin/comment/list、GET /admin/comment/review/stats
	adminGroup.GET("/comment/list", admin.CommentManagement.Index)
	adminGroup.GET("/comment/review/stats", admin.CommentManagement.Stats)
	// 人工审核评论：PUT /admin/comment/:id/status {"status":1,"reason":"..."}；修改审阅理由：PUT /admin/comment/:id/reason
	adminGroup.PUT("/comment/:id/status", admin.CommentManagement.UpdateStatus)
	adminGroup.PUT("/comment/:id/reason", admin.CommentManagement.UpdateReason)
	// 批量操作评论：POST /admin/comment/batch {"ids":[1,2],"action":"approve|reject|delete","reason":"可选"}
	adminGroup.POST("/comment/batch", admin.CommentManagement.Batch)
	// AI 一键重新审核全部待审核评论：POST /admin/comment/review-pending
	adminGroup.POST("/comment/review-pending", admin.CommentManagement.ReReviewPending)
	adminGroup.POST("/comment/:id/review", admin.CommentManagement.ReReview)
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
	// 后台配置管理：GET/POST /admin/config、PUT/DELETE /admin/config/:id
	adminGroup.GET("/config/list", admin.ConfigManagement.List)
	adminGroup.POST("/config", admin.ConfigManagement.Create)
	adminGroup.PUT("/config/:id", admin.ConfigManagement.Update)
	adminGroup.DELETE("/config/:id", admin.ConfigManagement.Delete)
	// 后台个人资料：GET/PUT /admin/profile、POST /admin/profile/avatar、GET /admin/profile/articles
	adminGroup.GET("/profile", admin.ProfileManagement.GetProfile)
	adminGroup.PUT("/profile", admin.ProfileManagement.UpdateProfile)
	adminGroup.POST("/profile/avatar", admin.ProfileManagement.UploadAvatar)
	adminGroup.GET("/profile/articles", admin.ProfileManagement.GetMyArticles)
	// 为当前管理员签发一次性后台登录票据：POST /admin/handoff/ticket
	adminGroup.POST("/handoff/ticket", admin.LoginManagement.CreateHandoffTicket)
}
