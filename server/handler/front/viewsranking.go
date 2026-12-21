package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"

	"github.com/gin-gonic/gin"
)

// Ranking 是浏览量排行榜中的单篇文章。
type Ranking struct {
	Rank      int    `json:"rank"` // 名次，从 1 开始
	ID        int64  `json:"id"`   // 文章 ID，供前端跳转详情
	Title     string `json:"title"`
	ViewCount int32  `json:"view_count"`
}

// RankingResp 是排行榜接口的响应数据，List 按名次从高到低排列。
type RankingResp struct {
	List []Ranking
}

// GetRankings 返回浏览量最高的前 10 篇文章，按浏览量从高到低排序。
// 请求示例：GET /get_viewsranking_list
func GetRankings(c *gin.Context) {
	var ranking []model.Article
	if err := dao.Db.Table(model.TableNameArticle).
		Select("id, title, view_count").
		Where("status = ?", model.ArticleStatusPublished).
		// 浏览量相同时用 id 升序兜底，保证每次返回顺序稳定。
		Order("view_count DESC, id ASC").
		Limit(10).
		Find(&ranking).Error; err != nil {
		log.Printf("查询浏览量排行榜失败: %v", err)
		helper.Error(c, 1, "获取排行榜失败")
		return
	}

	resp := &RankingResp{List: make([]Ranking, 0, len(ranking))}
	for i, v := range ranking {
		resp.List = append(resp.List, Ranking{
			Rank:      i + 1,
			ID:        v.ID,
			Title:     v.Title,
			ViewCount: v.ViewCount,
		})
	}
	helper.Success(c, resp, "获取浏览量前十名成功")
}
