package router

import (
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
	r.GET("/get_details", front.GetDetails)
	// 浏览量排行榜：GET /get_viewsranking_list
	r.GET("/get_viewsranking_list", front.GetRankings)
	// 首页个人资料卡片：GET /get_profile，公开站点管理员资料与站点统计
	r.GET("/get_profile", front.ProfileManagement.GetProfile)
	// 首页个人置顶列表：GET /get_pinned_articles，按资料中保存的顺序返回置顶文章
	r.GET("/get_pinned_articles", front.PinnedArticleManagement.GetPinnedArticles)

	// ===== 前台 · 评论 =====
	// 文章评论列表：GET /get_comments?articleId=1
	r.GET("/get_comments", front.GetComments)
	// 发表、删除评论：POST /comment、DELETE /comment/:id，需要登录。
	commentGroup := r.Group("/comment")
	commentGroup.Use(middleware.AuthRequired)
	commentGroup.POST("", front.CreateComment)
	commentGroup.DELETE("/:id", front.DeleteComment)
}
