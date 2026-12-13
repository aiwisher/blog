package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GeDetailsReq 是文章详情接口的查询参数。
type GeDetailsReq struct {
	ArticleId int `form:"articleId"` // 文章 ID
}

// GeDetailsResp 是文章详情接口的响应数据。
type GeDetailsResp struct {
	Article model.Article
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
	if err := dao.Db.Table(model.TableNameArticle).
		Where("id = ?", req.ArticleId).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 再读取文章，这样返回给前端的 view_count 已经包含本次访问。
	var a model.Article
	tx := dao.Db.Table(model.TableNameArticle).Where("id = ?", req.ArticleId).First(&a)
	if tx.Error != nil {
		// 文章不存在时 GORM 返回 gorm.ErrRecordNotFound，把错误信息交给前端提示。
		helper.Error(c, 1, tx.Error.Error())
		return
	}

	resp := &GeDetailsResp{Article: a}
	helper.Success(c, resp, "获取文章内容成功")
}
