package front

import (
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GeDetailsReq 是文章详情接口的查询参数。
type GeDetailsReq struct {
	ArticleId int `form:"articleId"` // 文章 ID
}

// ArticleCopyright 是文章详情页展示的版权信息。
// 与现有前台接口风格保持一致，字段没有 json tag，序列化后键名为首字母大写。
type ArticleCopyright struct {
	Author     string // 作者
	Link       string // 原文链接
	License    string // 版权协议名称
	LicenseURL string // 版权协议链接
	Statement  string // 完整版权声明文案
}

// GeDetailsResp 是文章详情接口的响应数据。
type GeDetailsResp struct {
	Article   model.Article
	Tags      []model.Tag // 文章关联的标签，一个文章可以有多个标签
	Link      string      // 文章原文链接
	Liked     bool        // 当前登录用户是否已点赞，未登录时为 false
	Copyright ArticleCopyright
}

// GetDetails 查询文章详情，并在每次访问时把浏览次数 +1。
// 请求示例：GET /get_details?articleId=1
func GetDetails(c *gin.Context) {
	req := GeDetailsReq{}
	// 绑定 URL 查询参数。
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 先把浏览次数原子地 +1：把累加交给数据库执行 view_count = view_count + 1，
	// 这样并发访问时不会出现"读出来再写回"导致的计数丢失。
	// 注意：自增表达式必须用 gorm.Expr 表示，不能把 "view_count += ?" 当作列名传给 Update。
	// 条件里限定只对已发布文章生效，避免草稿被访问时也累加浏览量。
	if err := dao.Db.Table(model.TableNameArticle).
		Where("id = ? AND status = ?", req.ArticleId, model.ArticleStatusPublished).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 再读取文章，这样返回给前端的 view_count 已经包含本次访问。
	var a model.Article
	tx := dao.Db.Table(model.TableNameArticle).
		Where("id = ? AND status = ?", req.ArticleId, model.ArticleStatusPublished).
		First(&a)
	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, tx.Error.Error())
		return
	}

	// 查询文章关联的标签：article_tag 表维护文章与标签的多对多关系，
	// 用 JOIN 一次取出标签的 id 和名称。
	var tags []model.Tag
	if err := dao.Db.Table(model.TableNameTag).
		Select("tag.id, tag.name").
		Joins("JOIN article_tag ON article_tag.tag_id = tag.id").
		Where("article_tag.article_id = ?", a.ID).
		Find(&tags).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	site := config.GetSiteConfig()
	link := buildArticleLink(site.FrontendURL, a.ID)
	copyright := ArticleCopyright{
		Author:     a.Author,
		Link:       link,
		License:    site.ArticleLicense,
		LicenseURL: site.ArticleLicenseURL,
		Statement:  fmt.Sprintf("本文除特别声明外采用 %s 许可协议，转载请注明出处。", site.ArticleLicense),
	}

	// 已登录用户查询是否点过赞；未登录或令牌无效时 auth.Get 取不到信息，视为未点赞。
	liked := false
	if info, ok := auth.Get(c); ok {
		var count int64
		if err := dao.Db.Model(&model.ArticleLike{}).
			Where("article_id = ? AND user_id = ?", a.ID, info.UID).
			Count(&count).Error; err == nil && count > 0 {
			liked = true
		}
	}

	resp := &GeDetailsResp{
		Article:   a,
		Tags:      tags,
		Link:      link,
		Liked:     liked,
		Copyright: copyright,
	}
	helper.Success(c, resp, "获取文章内容成功")
}

// buildArticleLink 根据前台地址和文章 ID 生成文章原文链接。
// 例如 frontendURL=http://localhost:5173, id=18 → http://localhost:5173/article/18
func buildArticleLink(frontendURL string, articleID int64) string {
	base := strings.TrimRight(strings.TrimSpace(frontendURL), "/")
	id := strconv.FormatInt(articleID, 10)
	link, err := url.JoinPath(base, "article", id)
	if err != nil {
		return base + "/article/" + id
	}
	return link
}
