package article

import (
	api "blog/api/article"
	"blog/dao/model"
)

func articleItemFromModel(item model.Article) api.ArticleItem {
	return api.ArticleItem{
		ID:         item.ID,
		CategoryID: item.CategoryID,
		Author:     item.Author,
		UserID:     item.UserID,
		CreatedAt:  item.CreatedAt,
		Title:      item.Title,
		Content:    item.Content,
		Status:     item.Status,
		ViewCount:  item.ViewCount,
		LikeCount:  item.LikeCount,
	}
}

func tagItemsFromModel(tags []model.Tag) []api.TagItem {
	items := make([]api.TagItem, 0, len(tags))
	for _, tag := range tags {
		items = append(items, api.TagItem{ID: tag.ID, Name: tag.Name})
	}
	return items
}
