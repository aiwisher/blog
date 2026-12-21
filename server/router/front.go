package router

import (
	"blog/handler/admin"
	"blog/handler/front"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterFront 注册前台门户的全部路由：公开接口、需登录的评论与个人中心。
func RegisterFront(r *gin.Engine) {
	// ===== 前台 · 文章、分类、标签与排行榜（公开） =====
	// 首页文章列表，支持分页和按分类筛选：GET /?page=1&pageSize=10&categoryId=4
	r.GET("/", front.Index)
	// 标签列表：GET /get_tag_list
	r.GET("/get_tag_list", front.GetTagList)
	// 分类列表（扁平结构，前端按 parent_id 组装成树）：GET /get_category_list
	r.GET("/get_category_list", front.GetCategoryList)
	// 文章详情，同时把浏览次数 +1：GET /get_details?articleId=1
	// 使用可选鉴权：携带 token 时返回当前用户是否已点赞，未携带也能正常访问。
	r.GET("/get_details", middleware.OptionalAuth, front.GetDetails)
	// 文章点赞 / 取消点赞：POST /article/:id/like，需要登录
	r.POST("/article/:id/like", middleware.AuthRequired, front.ToggleLike)
	// 浏览量排行榜：GET /get_viewsranking_list
	r.GET("/get_viewsranking_list", front.GetRankings)
	// 首页个人资料卡片：GET /get_profile，公开站点管理员资料与站点统计
	r.GET("/get_profile", front.ProfileManagement.GetProfile)
	// 当前登录用户自己的简要资料（顶栏昵称、头像）：GET /get_my_profile，需要登录
	r.GET("/get_my_profile", middleware.AuthRequired, front.ProfileManagement.GetMyProfile)
	// 首页个人置顶列表：GET /get_pinned_articles，按资料中保存的顺序返回置顶文章
	r.GET("/get_pinned_articles", front.PinnedArticleManagement.GetPinnedArticles)
	// 站点基础配置（标题、副标题、举报邮箱）：GET /get_site_config
	r.GET("/get_site_config", front.GetSiteConfig)

	// ===== 前台 · 评论 =====
	// 文章评论列表：GET /get_comments?articleId=1
	r.GET("/get_comments", front.GetComments)
	// 发表、删除评论：POST /comment、DELETE /comment/:id，需要登录。
	commentGroup := r.Group("/comment")
	commentGroup.Use(middleware.AuthRequired)
	commentGroup.POST("", front.CreateComment)
	commentGroup.DELETE("/:id", front.DeleteComment)

	// ===== 前台 · 用户自己的账号设置（需要登录） =====
	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthRequired)
	// 修改自己的昵称：PUT /user/profile
	userGroup.PUT("/profile", front.ProfileManagement.UpdateMyProfile)
	// 上传自己的头像：POST /user/avatar（multipart/form-data，字段名 avatar）
	userGroup.POST("/avatar", front.ProfileManagement.UploadMyAvatar)
	// 修改自己的登录密码：PUT /user/password {"old_password":"...","new_password":"..."}
	userGroup.PUT("/password", front.ProfileManagement.ChangePassword)
	// 换绑登录邮箱：POST /user/email/code 发送新邮箱验证码，PUT /user/email 提交换绑
	userGroup.POST("/email/code", admin.UserAccountManagement.SendChangeEmailCode)
	userGroup.PUT("/email", admin.UserAccountManagement.ChangeEmail)
	// 注销账号：POST /user/account/delete {"password":"..."}
	userGroup.POST("/account/delete", admin.UserAccountManagement.DeleteMyAccount)
}
