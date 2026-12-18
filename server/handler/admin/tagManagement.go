package admin

import (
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

// tagManagement 是后台标签管理接口的处理器集合。
type tagManagement struct{}

// TagManagement 是导出的单例，供 router 注册路由时引用。
var TagManagement tagManagement

func init() {
	TagManagement = tagManagement{}
}

// tagSaveReq 是新增和修改标签共用的请求体。
// CategoryID 为 0 表示未分类；大于 0 时必须是已存在的分类。
type tagSaveReq struct {
	Name       string `json:"name" binding:"required"`
	CategoryID int64  `json:"category_id"`
}

// List 查询全部标签。
// 请求示例：GET /admin/tag/list
func (r tagManagement) List(c *gin.Context) {
	list := make([]model.Tag, 0)
	if err := dao.Db.Model(&model.Tag{}).
		Order("id ASC").
		Find(&list).Error; err != nil {
		helper.Error(c, 1, "获取标签列表失败")
		return
	}
	helper.Success(c, gin.H{"list": list}, "获取标签列表成功")
}

// Create 新增一个标签。
// 请求示例：POST /admin/tag {"name":"Go","category_id":4}
func (r tagManagement) Create(c *gin.Context) {
	var req tagSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标签名称不能为空")
		return
	}

	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	if msg := checkTagCategory(req.CategoryID); msg != "" {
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

	tag := model.Tag{
		Name:       name,
		CategoryID: req.CategoryID,
	}
	if err := dao.Db.Create(&tag).Error; err != nil {
		helper.Error(c, 1, "新增标签失败")
		return
	}
	helper.Success(c, gin.H{"id": tag.ID}, "新增标签成功")
}

// Update 修改标签名称和所属分类。
// 请求示例：PUT /admin/tag/1 {"name":"Golang","category_id":4}
func (r tagManagement) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "标签 ID 不合法")
		return
	}

	var req tagSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标签名称不能为空")
		return
	}
	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	if msg := checkTagCategory(req.CategoryID); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var tag model.Tag
	if err := dao.Db.Select("id, name, category_id").First(&tag, id).Error; err != nil {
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
			"name":        name,
			"category_id": req.CategoryID,
		}).Error; err != nil {
		helper.Error(c, 1, "修改标签失败")
		return
	}
	helper.Success(c, gin.H{"id": id}, "修改标签成功")
}

// Delete 删除一个标签。仍被文章引用时不允许删除。
// 请求示例：DELETE /admin/tag/1
func (r tagManagement) Delete(c *gin.Context) {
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
	helper.Success(c, nil, "删除标签成功")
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

// checkTagCategory 校验所属分类是否合法：0 表示未分类；
// 大于 0 时要求分类存在。返回空串表示合法，非空为给用户看的错误提示。
func checkTagCategory(categoryID int64) string {
	if categoryID < 0 {
		return "所属分类不合法"
	}
	if categoryID == 0 {
		return ""
	}
	var count int64
	if err := dao.Db.Model(&model.Category{}).
		Where("id = ?", categoryID).
		Count(&count).Error; err != nil {
		return "校验所属分类失败，请稍后重试"
	}
	if count == 0 {
		return "所属分类不存在"
	}
	return ""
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
