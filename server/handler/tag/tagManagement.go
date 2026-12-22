package tag

import (
	api "blog/api/tag"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxTagNameLength = 64

// List 查询标签列表，支持按名称模糊搜索，并统计每个标签关联的文章数量。
// 请求示例：GET /admin/tag/list?keyword=Go
func (adminHandler) List(c *gin.Context) {
	var req api.AdminTagListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}
	list := make([]api.TagListItem, 0)
	query := dao.Db.Table(model.TableNameTag + " AS t").
		Select("t.id, t.name, COUNT(at.article_id) AS article_count").
		Joins("LEFT JOIN " + model.TableNameArticleTag + " AS at ON at.tag_id = t.id").
		Group("t.id, t.name").
		Order("t.id ASC")
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		// 与文章列表一致：LIKE 中的 % 与 _ 会被当作通配符。
		query = query.Where("t.name LIKE ?", "%"+keyword+"%")
	}
	if err := query.Scan(&list).Error; err != nil {
		helper.Error(c, 1, "获取标签列表失败")
		return
	}
	helper.Success(c, api.TagListResp{List: list}, "获取标签列表成功")
}

// Create 新增一个标签。
// 请求示例：POST /admin/tag {"name":"Go"}
func (adminHandler) Create(c *gin.Context) {
	var req api.TagSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标签名称不能为空")
		return
	}

	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	exists, err := tagNameExists(name, 0)
	if err != nil {
		helper.Error(c, 1, "校验标签失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "标签名称已存在")
		return
	}

	tag := model.Tag{Name: name}
	if err := dao.Db.Create(&tag).Error; err != nil {
		helper.Error(c, 1, "新增标签失败")
		return
	}
	helper.Success(c, api.TagCreateResp{ID: tag.ID}, "新增标签成功")
}

// Update 修改标签名称。
// 请求示例：PUT /admin/tag/1 {"name":"Golang"}
func (adminHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "标签 ID 不合法")
		return
	}

	var req api.TagSaveReq
	req.ID = id
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标签名称不能为空")
		return
	}
	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var tag model.Tag
	if err := dao.Db.Select("id, name").First(&tag, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "标签不存在")
			return
		}
		helper.Error(c, 1, "获取标签失败，请稍后重试")
		return
	}

	exists, err := tagNameExists(name, id)
	if err != nil {
		helper.Error(c, 1, "校验标签失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "标签名称已存在")
		return
	}

	if err := dao.Db.Model(&model.Tag{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name": name,
		}).Error; err != nil {
		helper.Error(c, 1, "修改标签失败")
		return
	}
	helper.Success(c, api.TagUpdateResp{ID: id}, "修改标签成功")
}

// Delete 删除一个标签。仍被文章引用时不允许删除。
// 请求示例：DELETE /admin/tag/1
func (adminHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "标签 ID 不合法")
		return
	}

	var tag model.Tag
	if err := dao.Db.Select("id").First(&tag, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "标签不存在")
			return
		}
		helper.Error(c, 1, "获取标签失败，请稍后重试")
		return
	}

	var articleCount int64
	if err := dao.Db.Model(&model.ArticleTag{}).
		Where("tag_id = ?", id).
		Count(&articleCount).Error; err != nil {
		helper.Error(c, 1, "校验文章引用失败，请稍后重试")
		return
	}
	if articleCount > 0 {
		helper.Error(c, 1, "该标签下还有文章，请先移除文章引用")
		return
	}

	if err := dao.Db.Where("id = ?", id).Delete(&model.Tag{}).Error; err != nil {
		helper.Error(c, 1, "删除标签失败")
		return
	}
	helper.Success(c, api.DeleteTagResp{}, "删除标签成功")
}

// normalizeTagName 去首尾空格并校验名称长度，返回规范化后的名称或错误提示。
func normalizeTagName(raw string) (string, string) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", "标签名称不能为空"
	}
	if utf8.RuneCountInString(name) > maxTagNameLength {
		return "", "标签名称不能超过 64 个字符"
	}
	return name, ""
}

// tagNameExists 判断标签名是否已被占用（excludeID 用于修改时排除自己）。
func tagNameExists(name string, excludeID int64) (bool, error) {
	var count int64
	query := dao.Db.Model(&model.Tag{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
