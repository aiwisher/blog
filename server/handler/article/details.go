package article

import (
	api "blog/api/article"
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	siteconfig "blog/handler/config"
	"blog/helper"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// viewCountDedupe 在内存中记录最近统计过浏览量的文章+访客组合，
// 同一访客在窗口期内重复刷新不会重复累加浏览量。
type viewCountDedupe struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func (d *viewCountDedupe) shouldCount(key string, now time.Time) bool {
	window := siteconfig.LoadArticleSettings().ViewDedupeWindow
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.seen == nil {
		d.seen = make(map[string]time.Time)
	}
	if len(d.seen) > 20000 {
		for k, expiresAt := range d.seen {
			if !now.Before(expiresAt) {
				delete(d.seen, k)
			}
		}
	}
	if expiresAt, ok := d.seen[key]; ok && now.Before(expiresAt) {
		return false
	}
	d.seen[key] = now.Add(window)
	return true
}

var articleViewDedupe = &viewCountDedupe{seen: make(map[string]time.Time)}

// GetDetails 查询文章详情，并在每次访问时把浏览次数 +1。
// 请求示例：GET /get_details?articleId=1
func (frontHandler) GetDetails(c *gin.Context) {
	req := api.GetDetailsReq{}
	// 绑定 URL 查询参数。
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}

	// 同一用户（或未登录时的同一 IP）在 30 分钟内多次访问只计一次浏览量，
	// 避免刷新页面刷高排行榜数据。累加仍交给数据库原子执行，避免并发计数丢失。
	viewerKey := "ip:" + c.ClientIP()
	if info, ok := auth.Get(c); ok {
		viewerKey = "u:" + strconv.FormatInt(info.UID, 10)
	}
	dedupeKey := strconv.Itoa(req.ArticleId) + "|" + viewerKey
	if articleViewDedupe.shouldCount(dedupeKey, time.Now()) {
		if err := dao.Db.Table(model.TableNameArticle).
			Where("id = ? AND status = ?", req.ArticleId, model.ArticleStatusPublished).
			UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error; err != nil {
			log.Printf("增加文章浏览量失败 article_id=%d: %v", req.ArticleId, err)
			helper.Error(c, 1, "获取文章失败，请稍后重试")
			return
		}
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
		log.Printf("查询文章详情失败 article_id=%d: %v", req.ArticleId, tx.Error)
		helper.Error(c, 1, "获取文章失败，请稍后重试")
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
		log.Printf("查询文章标签失败 article_id=%d: %v", a.ID, err)
		helper.Error(c, 1, "获取文章失败，请稍后重试")
		return
	}

	site := config.GetSiteConfig()
	link := buildArticleLink(site.FrontendURL, a.ID)
	copyright := api.ArticleCopyright{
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

	resp := &api.GetDetailsResp{
		Article:   articleItemFromModel(a),
		Tags:      tagItemsFromModel(tags),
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
