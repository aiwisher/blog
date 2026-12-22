// Package article 实现文章相关接口。
package article

import (
	api "blog/api/article"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
)

// Index 处理首页文章列表：支持分页，并可按分类筛选。
// 请求示例：GET /?page=1&pageSize=10&categoryId=4
func (frontHandler) Index(c *gin.Context) {
	req := api.IndexReq{}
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
		ArticleID int64  `gorm:"column:article_id"`
		ID        int64  `gorm:"column:id"`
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
	tagsByArticle := make(map[int64][]api.TagItem, len(aList))
	for _, row := range tagRows {
		tagsByArticle[row.ArticleID] = append(tagsByArticle[row.ArticleID], api.TagItem{ID: row.ID, Name: row.Name})
	}

	resp := new(api.IndexResp)
	resp.List = make([]api.IndexListItem, 0, len(aList))
	for _, v := range aList {
		tags := tagsByArticle[v.ID]
		if tags == nil {
			tags = make([]api.TagItem, 0)
		}
		resp.List = append(resp.List, api.IndexListItem{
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
