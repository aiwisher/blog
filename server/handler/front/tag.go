package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"

	"github.com/gin-gonic/gin"
)

// GetTagResp 是标签列表接口的响应数据。
type GetTagResp struct {
	List []model.Tag
}

// GetTagList 查询所有标签，供前端侧边栏展示。
// 请求示例：GET /get_tag_list
func GetTagList(c *gin.Context) {
	// 等价的 SQL：SELECT tag.id, tag.name FROM tag
	var list []model.Tag
	tx := dao.Db.Table(model.TableNameTag).Select("tag.id, tag.name").Find(&list)
	if tx.Error != nil {
		log.Printf("查询标签列表失败: %v", tx.Error)
		helper.Error(c, 1, "获取标签列表失败")
		return
	}

	resp := &GetTagResp{}
	resp.List = list
	helper.Success(c, resp, "获取tag列表成功")
}
