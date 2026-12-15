package front

import (
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxCommentLength = 500

// GetCommentsReq 是评论列表接口的查询参数。
type GetCommentsReq struct {
	ArticleId int `form:"articleId"` // 文章 ID
}

// CommentItem 是评论列表中的单条评论，用户昵称和头像从用户相关表关联补全。
type CommentItem struct {
	ID        int64     `json:"id"`
	ArticleID int64     `json:"article_id"`
	UserID    int64     `json:"user_id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentListResp 是评论列表接口的响应数据，最新的评论排在最前面。
type CommentListResp struct {
	List  []CommentItem `json:"list"`
	Total int           `json:"total"`
}

// CreateCommentReq 是发表评论的请求体。
type CreateCommentReq struct {
	ArticleId int64  `json:"article_id"`
	Content   string `json:"content"`
}

// GetComments 查询指定文章的评论列表，游客也可以访问。
// 请求示例：GET /get_comments?articleId=1
func GetComments(c *gin.Context) {
	var req GetCommentsReq
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, err.Error())
		return
	}
	if req.ArticleId <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	// 评论本身只存 user_id，展示需要的昵称和头像通过关联查询补全。
	// user_profile 可能还没有记录，所以用 LEFT JOIN，头像缺省返回空串。
	list := make([]CommentItem, 0)
	if err := dao.Db.Table(model.TableNameComment+" AS c").
		Select("c.id, c.article_id, c.user_id, c.content, c.created_at, u.nickname, COALESCE(p.avatar, '') AS avatar").
		Joins("JOIN `user` AS u ON u.id = c.user_id").
		Joins("LEFT JOIN user_profile AS p ON p.user_id = c.user_id").
		Where("c.article_id = ?", req.ArticleId).
		Order("c.id DESC").
		Scan(&list).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	helper.Success(c, CommentListResp{List: list, Total: len(list)}, "获取评论列表成功")
}

// CreateComment 发表一条评论，需要登录。
// 请求示例：POST /comment {"article_id":1,"content":"写得很清楚"}
func CreateComment(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req CreateCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "评论参数格式不正确")
		return
	}
	if req.ArticleId <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		helper.Error(c, 1, "评论内容不能为空")
		return
	}
	if utf8.RuneCountInString(content) > maxCommentLength {
		helper.Error(c, 1, "评论内容不能超过 500 个字")
		return
	}

	// 先确认文章存在，避免给不存在的文章写入孤立评论。
	var article model.Article
	if err := dao.Db.Select("id").First(&article, req.ArticleId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, "发表评论失败，请稍后重试")
		return
	}

	comment := model.Comment{
		ArticleID: req.ArticleId,
		UserID:    info.UID,
		Content:   content,
	}
	if err := dao.Db.Create(&comment).Error; err != nil {
		helper.Error(c, 1, "发表评论失败，请稍后重试")
		return
	}

	helper.Success(c, gin.H{"id": comment.ID}, "评论成功")
}

// DeleteComment 删除一条评论：本人可以删自己的，管理员可以删任意评论。
// 请求示例：DELETE /comment/1
func DeleteComment(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	var comment model.Comment
	if err := dao.Db.First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Error(c, 1, "删除评论失败，请稍后重试")
		return
	}
	if comment.UserID != info.UID && info.Role != 1 {
		helper.Error(c, 1, "只能删除自己的评论")
		return
	}

	if err := dao.Db.Delete(&model.Comment{}, id).Error; err != nil {
		helper.Error(c, 1, "删除评论失败，请稍后重试")
		return
	}

	helper.Success(c, nil, "删除评论成功")
}
