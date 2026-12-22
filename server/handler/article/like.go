package article

import (
	api "blog/api/article"
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ToggleLike 切换当前登录用户对某篇文章的点赞状态：未点赞则点赞，已点赞则取消。
// 请求示例：POST /article/1/like（需要登录）
// 响应 data：{"liked":true,"like_count":13}
func (frontHandler) ToggleLike(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	var req api.ToggleLikeReq
	var err error
	req.ArticleID, err = strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || req.ArticleID <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	id := req.ArticleID
	var article model.Article
	if err := dao.Db.Select("id, like_count").
		Where("status = ?", model.ArticleStatusPublished).
		First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, "操作失败，请稍后重试")
		return
	}

	liked := false
	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		// 先尝试删除点赞记录：删掉了说明之前已点赞，本次是取消点赞。
		result := tx.Where("article_id = ? AND user_id = ?", id, info.UID).
			Delete(&model.ArticleLike{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 {
			liked = false
			return tx.Model(&model.Article{}).
				Where("id = ? AND like_count > 0", id).
				UpdateColumn("like_count", gorm.Expr("like_count - 1")).Error
		}

		// 没有旧记录则新增点赞；联合主键 (article_id, user_id) 防止重复点赞。
		if err := tx.Create(&model.ArticleLike{
			ArticleID: id,
			UserID:    info.UID,
		}).Error; err != nil {
			return err
		}
		liked = true
		return tx.Model(&model.Article{}).
			Where("id = ?", id).
			UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error
	})
	if err != nil {
		helper.Error(c, 1, "操作失败，请稍后重试")
		return
	}

	var latest model.Article
	if err := dao.Db.Select("like_count").First(&latest, id).Error; err != nil {
		helper.Error(c, 1, "操作失败，请稍后重试")
		return
	}

	msg := "点赞成功"
	if !liked {
		msg = "已取消点赞"
	}
	helper.Success(c, api.ToggleLikeResp{Liked: liked, LikeCount: latest.LikeCount}, msg)
}
