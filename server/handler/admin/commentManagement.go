package admin

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// commentManagement 是后台评论管理接口的处理器集合。
type commentManagement struct{}

// CommentManagement 是导出的单例，供 main.go 注册路由时引用。
var CommentManagement commentManagement

func init() {
	CommentManagement = commentManagement{}
}

// Index 分页查询所有用户的评论，支持按评论内容或评论用户昵称模糊搜索。
//
// 接口契约：
//
//	GET /admin/comment/list?page=1&pageSize=10&keyword=go
//	响应 data：{"list":[{id,article_id,article_title,user_id,nickname,content,created_at}],"total":总条数}
func (r commentManagement) Index(c *gin.Context) {
	type Req struct {
		Page     int    `form:"page"`
		PageSize int    `form:"pageSize"`
		Keyword  string `form:"keyword"`
	}
	type Item struct {
		ID           int64     `json:"id"`
		ArticleID    int64     `json:"article_id"`
		ArticleTitle string    `json:"article_title"`
		UserID       int64     `json:"user_id"`
		Nickname     string    `json:"nickname"`
		Content      string    `json:"content"`
		CreatedAt    time.Time `json:"created_at"`
	}
	type Resp struct {
		List  []Item `json:"list"`
		Total int    `json:"total"`
	}

	var req Req
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, err.Error())
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 10 {
		req.PageSize = 10
	}

	// 评论表只存 user_id 和 article_id，用户昵称与文章标题通过关联查询补全。
	query := dao.Db.Table(model.TableNameComment + " AS c").
		Joins("JOIN `user` AS u ON u.id = c.user_id").
		Joins("LEFT JOIN article AS a ON a.id = c.article_id")

	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("c.content LIKE ? OR u.nickname LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	list := make([]Item, 0)
	offset := (req.Page - 1) * req.PageSize
	if err := query.
		Select("c.id, c.article_id, COALESCE(a.title, '') AS article_title, c.user_id, u.nickname, c.content, c.created_at").
		Order("c.id DESC").
		Limit(req.PageSize).
		Offset(offset).
		Scan(&list).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	helper.Success(c, Resp{List: list, Total: int(total)}, "获取评论列表成功")
}

// Delete 管理员删除任意一条评论。
//
// 接口契约：
//
//	DELETE /admin/comment/:id
func (r commentManagement) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	result := dao.Db.Where("id = ?", id).Delete(&model.Comment{})
	if result.Error != nil {
		helper.Error(c, 1, "删除评论失败："+result.Error.Error())
		return
	}
	if result.RowsAffected == 0 {
		helper.Error(c, 1, "评论不存在")
		return
	}

	helper.Success(c, nil, "删除评论成功")
}
