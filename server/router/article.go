package router

import (
	"blog/handler/article"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerArticle 注册文章相关路由：前台文章浏览/点赞/排行/置顶与后台文章管理。
func registerArticle(r *gin.Engine, admin *gin.RouterGroup) {
	// 首页文章列表：GET /
	r.GET("/", article.Front.Index)
	// 文章详情：GET /get_details?articleId=1，携带 token 时返回点赞状态。
	r.GET("/get_details", middleware.OptionalAuth, article.Front.GetDetails)
	// 文章点赞/取消点赞：POST /article/:id/like，需要登录。
	r.POST("/article/:id/like", middleware.AuthRequired, article.Front.ToggleLike)
	// 浏览量排行榜：GET /get_viewsranking_list。
	r.GET("/get_viewsranking_list", article.Front.GetRankings)
	// 首页个人置顶列表：GET /get_pinned_articles。
	r.GET("/get_pinned_articles", article.Front.GetPinnedArticles)

	// 后台文章管理。
	admin.GET("/article/list", article.Admin.Index)
	admin.GET("/article/stats", article.Admin.Stats)
	admin.POST("/article", article.Admin.Create)
	admin.POST("/article/image", article.Admin.UploadImage)
	admin.POST("/article/ai-assist", article.Admin.AIAssist)
	admin.GET("/article/:id", article.Admin.Edit)
	admin.PUT("/article/:id", article.Admin.Update)
	admin.DELETE("/article/:id", article.Admin.Delete)
}
