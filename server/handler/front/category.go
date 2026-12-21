package front

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"log"

	"github.com/gin-gonic/gin"
)

// GetCategoryResp 是分类列表接口的响应数据。
type GetCategoryResp struct {
	List []model.Category
}

// GetCategoryList 查询所有分类，返回扁平列表（parent_id = 0 表示顶级分类），
// 前端再按 parent_id 组装成树形结构展示。
// 请求示例：GET /get_category_list
func GetCategoryList(c *gin.Context) {
	// 等价的 SQL：SELECT * FROM category
	var list []model.Category
	tx := dao.Db.Table(model.TableNameCategory).Find(&list)
	if tx.Error != nil {
		log.Printf("查询分类列表失败: %v", tx.Error)
		helper.Error(c, 1, "获取分类列表失败")
		return
	}
	resp := &GetCategoryResp{List: list}
	helper.Success(c, resp, "获取分类列表成功")
}
