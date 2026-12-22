package article

import (
	api "blog/api/article"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"

	"github.com/gin-gonic/gin"
)

// GetRankings 返回浏览量最高的前 10 篇文章，按浏览量从高到低排序。
// 请求示例：GET /get_viewsranking_list
func (frontHandler) GetRankings(c *gin.Context) {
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

	resp := &api.RankingResp{List: make([]api.Ranking, 0, len(ranking))}
	for i, v := range ranking {
		resp.List = append(resp.List, api.Ranking{
			Rank:      i + 1,
			ID:        v.ID,
			Title:     v.Title,
			ViewCount: v.ViewCount,
		})
	}
	helper.Success(c, resp, "获取浏览量前十名成功")
}
