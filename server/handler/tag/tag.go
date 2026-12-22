package tag

import (
	api "blog/api/tag"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"

	"github.com/gin-gonic/gin"
)

// GetTagList 查询所有标签，供前端侧边栏展示。
// 请求示例：GET /get_tag_list
func (frontHandler) GetTagList(c *gin.Context) {
	// 等价的 SQL：SELECT tag.id, tag.name FROM tag
	var list []model.Tag
	tx := dao.Db.Table(model.TableNameTag).Select("tag.id, tag.name").Find(&list)
	if tx.Error != nil {
		log.Printf("查询标签列表失败: %v", tx.Error)
		helper.Error(c, 1, "获取标签列表失败")
		return
	}

	items := make([]api.TagItem, 0, len(list))
	for _, item := range list {
		items = append(items, api.TagItem{ID: item.ID, Name: item.Name})
	}
	resp := &api.GetTagResp{List: items}
	helper.Success(c, resp, "获取tag列表成功")
}
