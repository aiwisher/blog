// Package front 实现前台门户相关接口。
package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// IndexReq 是首页列表接口的查询参数，form tag 对应 URL query 的参数名。
type IndexReq struct {
	Page       int    `form:"page"`       // 页码，从 1 开始
	PageSize   int    `form:"pageSize"`   // 每页条数，最大 10
	CategoryId int    `form:"categoryId"` // 分类 ID，0 表示不按分类筛选
	TagId      int    `form:"tagId"`      // 标签 ID，0 表示不按标签筛选
	Keyword    string `form:"keyword"`    // 标题关键字，空串表示不筛选
}

// IndexListItem 是首页列表中的单篇文章，只暴露列表需要的字段。
type IndexListItem struct {
	ID         int64       `json:"id"`
	CategoryID int64       `json:"category_id"`
	Title      string      `json:"title"`
	Author     string      `json:"author"`
	CreatedAt  time.Time   `json:"created_at"`
	ViewCount  int32       `json:"view_count"`
	Tags       []model.Tag `json:"tags"` // 该文章关联的标签集合
}

// IndexResp 是首页列表的响应数据。
// 这两个字段没有 json tag，序列化后的键名是 "List" 和 "Total"，前端按此解析。
type IndexResp struct {
	List  []IndexListItem
	Total int
}

// Index 处理首页文章列表：支持分页，并可按分类筛选。
// 请求示例：GET /?page=1&pageSize=10&categoryId=4
func Index(c *gin.Context) {
	req := IndexReq{}
	// ShouldBindQuery 会把 URL 上的查询参数按 form tag 绑定到 req。
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}

	// 页码最小为 1；每页条数默认 10，且不允许超过 10。
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 10 {
		req.PageSize = 10
	}

	// 构造基础查询，同一份 query 同时用于统计总数和查询列表。
	// 前台只展示已发布文章，草稿对读者完全不可见。
	query := dao.Db.Model(&model.Article{}).
		Where("article.status = ?", model.ArticleStatusPublished)
	// categoryId > 0 时才追加分类条件。
	// 一篇文章只属于一个分类，分类直接存在 article.category_id 上。
	// 注意：GORM 的链式方法返回新对象，必须重新赋值，否则条件不会生效。
	if req.CategoryId > 0 {
		query = query.Where("article.category_id = ?", req.CategoryId)
	}

	// tagId > 0 时按标签过滤。文章与标签也是多对多（article_tag 关系表），
	// 逻辑与分类条件相同；两个条件同时存在时表示“同时满足”。
	if req.TagId > 0 {
		query = query.
			Joins("JOIN article_tag ON article_tag.article_id = article.id").
			Where("article_tag.tag_id = ?", req.TagId)
	}

	// 关键字模糊匹配标题，用 ? 占位符交给数据库驱动转义，避免 SQL 注入。
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		query = query.Where("article.title LIKE ?", "%"+keyword+"%")
	}

	// 统计满足条件的文章总数，前端用它计算总页数。
	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("统计文章总数失败: %v", err)
		helper.Error(c, 1, "获取文章列表失败，请稍后重试")
		return
	}

	// 计算分页偏移量：第 1 页偏移 0，第 2 页偏移 pageSize，依此类推。
	offset := (req.Page - 1) * req.PageSize
	var aList []model.Article
	// 按 id 倒序取当前页的文章。
	if err := query.Limit(req.PageSize).Offset(offset).Order("id desc").Find(&aList).Error; err != nil {
		log.Printf("查询文章列表失败: %v", err)
		helper.Error(c, 1, "获取文章列表失败，请稍后重试")
		return
	}

	// 批量查询当前页文章的标签，避免逐篇查询造成的 N+1 问题。
	articleIDs := make([]int64, 0, len(aList))
	for _, v := range aList {
		articleIDs = append(articleIDs, v.ID)
	}
	tagRows := make([]struct {
		ArticleID int64 `gorm:"column:article_id"`
		ID        int64 `gorm:"column:id"`
		Name      string `gorm:"column:name"`
	}, 0)
	if len(articleIDs) > 0 {
		if err := dao.Db.Table(model.TableNameArticleTag).
			Select("article_tag.article_id, tag.id, tag.name").
			Joins("JOIN tag ON tag.id = article_tag.tag_id").
			Where("article_tag.article_id IN ?", articleIDs).
			Order("tag.id ASC").
			Scan(&tagRows).Error; err != nil {
			log.Printf("批量查询文章标签失败: %v", err)
			helper.Error(c, 1, "获取文章列表失败，请稍后重试")
			return
		}
	}
	tagsByArticle := make(map[int64][]model.Tag, len(aList))
	for _, row := range tagRows {
		tagsByArticle[row.ArticleID] = append(tagsByArticle[row.ArticleID], model.Tag{ID: row.ID, Name: row.Name})
	}

	resp := new(IndexResp)
	resp.List = make([]IndexListItem, 0, len(aList))
	for _, v := range aList {
		tags := tagsByArticle[v.ID]
		if tags == nil {
			tags = make([]model.Tag, 0)
		}
		resp.List = append(resp.List, IndexListItem{
			ID:         v.ID,
			CategoryID: v.CategoryID,
			Title:      v.Title,
			Author:     v.Author,
			CreatedAt:  v.CreatedAt,
			ViewCount:  v.ViewCount,
			Tags:       tags,
		})
	}

	resp.Total = int(total)
	helper.Success(c, resp, "拉取首页数据成功")
}
