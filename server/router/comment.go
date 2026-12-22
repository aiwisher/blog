package router

import (
	"blog/handler/comment"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerComment 注册评论相关路由：前台评论与后台评论审核。
func registerComment(r *gin.Engine, admin *gin.RouterGroup) {
	// 前台评论列表：GET /get_comments?articleId=1。
	r.GET("/get_comments", comment.Front.GetComments)
	// 发表、删除评论：需要登录。
	commentGroup := r.Group("/comment")
	commentGroup.Use(middleware.AuthRequired)
	commentGroup.POST("", comment.Front.CreateComment)
	commentGroup.DELETE("/:id", comment.Front.DeleteComment)

	// 后台评论审核。
	admin.GET("/comment/list", comment.Admin.Index)
	admin.GET("/comment/review/stats", comment.Admin.Stats)
	admin.PUT("/comment/:id/status", comment.Admin.UpdateStatus)
	admin.PUT("/comment/:id/reason", comment.Admin.UpdateReason)
	admin.POST("/comment/batch", comment.Admin.Batch)
	admin.POST("/comment/review-pending", comment.Admin.ReReviewPending)
	admin.POST("/comment/:id/review", comment.Admin.ReReview)
	admin.DELETE("/comment/:id", comment.Admin.Delete)
}
