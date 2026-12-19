package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PinnedArticleTag 是置顶文章关联的标签。
type PinnedArticleTag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PinnedArticleItem 是首页“个人置顶”卡片中的单篇文章。
type PinnedArticleItem struct {
	ID           int64              `json:"id"`
	Title        string             `json:"title"`
	Author       string             `json:"author"`
	CategoryID   int64              `json:"category_id"`
	CategoryName string             `json:"category_name"`
	Summary      string             `json:"summary"`
	CreatedAt    time.Time          `json:"created_at"`
	ViewCount    int32              `json:"view_count"`
	Tags         []PinnedArticleTag `json:"tags"`
}

// PinnedArticlesResp 是个人置顶接口的响应数据。
type PinnedArticlesResp struct {
	List []PinnedArticleItem
}

// pinnedArticleManagement 是前台个人置顶接口的处理器集合。
type pinnedArticleManagement struct{}

// PinnedArticleManagement 是导出的单例，供 router 注册路由时引用。
var PinnedArticleManagement pinnedArticleManagement

func init() {
	PinnedArticleManagement = pinnedArticleManagement{}
}

// GetPinnedArticles 按个人资料里保存的顺序返回站点管理员设置的置顶文章，
// 并补全分类、摘要、浏览量和标签，供首页“个人置顶”卡片展示。
// 请求示例：GET /get_pinned_articles（无需登录）
func (r pinnedArticleManagement) GetPinnedArticles(c *gin.Context) {
	list := make([]PinnedArticleItem, 0)

	ids := loadPinnedArticleIDs()
	if len(ids) == 0 {
		helper.Success(c, PinnedArticlesResp{List: list}, "获取置顶文章成功")
		return
	}

	articles := make([]model.Article, 0, len(ids))
	if err := dao.Db.Select("id, title, author, category_id, content, created_at, view_count").
		Where("id IN ? AND status = ?", ids, model.ArticleStatusPublished).
		Find(&articles).Error; err != nil {
		helper.Error(c, 1, "获取置顶文章失败")
		return
	}
	byID := make(map[int64]model.Article, len(articles))
	categoryIDs := make([]int64, 0, len(articles))
	for _, item := range articles {
		byID[item.ID] = item
		categoryIDs = append(categoryIDs, item.CategoryID)
	}

	categoryNames := make(map[int64]string, len(categoryIDs))
	if len(categoryIDs) > 0 {
		categories := make([]model.Category, 0, len(categoryIDs))
		if err := dao.Db.Select("id, name").
			Where("id IN ?", categoryIDs).
			Find(&categories).Error; err != nil {
			helper.Error(c, 1, "获取置顶文章失败")
			return
		}
		for _, item := range categories {
			categoryNames[item.ID] = item.Name
		}
	}

	tagRows := make([]struct {
		ArticleID int64
		ID        int64
		Name      string
	}, 0)
	if err := dao.Db.Table(model.TableNameArticleTag).
		Select("article_tag.article_id, tag.id, tag.name").
		Joins("JOIN tag ON tag.id = article_tag.tag_id").
		Where("article_tag.article_id IN ?", ids).
		Order("tag.id asc").
		Scan(&tagRows).Error; err != nil {
		helper.Error(c, 1, "获取置顶文章失败")
		return
	}
	tagsByArticle := make(map[int64][]PinnedArticleTag)
	for _, row := range tagRows {
		tagsByArticle[row.ArticleID] = append(tagsByArticle[row.ArticleID], PinnedArticleTag{
			ID:   row.ID,
			Name: row.Name,
		})
	}

	for _, id := range ids {
		article, ok := byID[id]
		if !ok {
			continue
		}
		tags := tagsByArticle[article.ID]
		if tags == nil {
			tags = make([]PinnedArticleTag, 0)
		}
		list = append(list, PinnedArticleItem{
			ID:           article.ID,
			Title:        article.Title,
			Author:       article.Author,
			CategoryID:   article.CategoryID,
			CategoryName: categoryNames[article.CategoryID],
			Summary:      buildArticleSummary(article.Content, 60),
			CreatedAt:    article.CreatedAt,
			ViewCount:    article.ViewCount,
			Tags:         tags,
		})
	}
	helper.Success(c, PinnedArticlesResp{List: list}, "获取置顶文章成功")
}

// loadPinnedArticleIDs 读取站点管理员个人资料里保存的置顶文章 ID 顺序。
func loadPinnedArticleIDs() []int64 {
	var user model.User
	err := dao.Db.Select("id").
		Where("role = ?", 1).
		Order("id asc").
		First(&user).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return nil
	}

	var profile model.UserProfile
	err = dao.Db.Select("pinned_articles").
		Where("user_id = ?", user.ID).
		First(&profile).Error
	if err != nil {
		return nil
	}

	ids := make([]int64, 0)
	if profile.PinnedArticles == "" {
		return ids
	}
	_ = json.Unmarshal([]byte(profile.PinnedArticles), &ids)
	return ids
}

// buildArticleSummary 合并正文中的换行和连续空白，并按字符数截断生成摘要。
func buildArticleSummary(content string, maxRunes int) string {
	text := strings.Join(strings.Fields(content), " ")
	if utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	return string([]rune(text)[:maxRunes]) + "…"
}
