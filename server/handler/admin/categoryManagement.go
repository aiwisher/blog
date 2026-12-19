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

const maxCategoryNameLength = 64

// categoryManagement 是后台分类管理接口的处理器集合。
type categoryManagement struct{}

// CategoryManagement 是导出的单例，供 router 注册路由时引用。
var CategoryManagement categoryManagement

func init() {
	CategoryManagement = categoryManagement{}
}

// categorySaveReq 是新增和修改分类共用的请求体。
// ParentID 不传时默认为 0，表示顶级分类。
type categorySaveReq struct {
	Name     string `json:"name" binding:"required"`
	ParentID int64  `json:"parent_id"`
}

// List 查询全部分类，返回扁平列表，前端按 parent_id 组装成树。
// 请求示例：GET /admin/category/list
func (r categoryManagement) List(c *gin.Context) {
	list := make([]model.Category, 0)
	if err := dao.Db.Model(&model.Category{}).
		Order("parent_id ASC, id ASC").
		Find(&list).Error; err != nil {
		helper.Error(c, 1, "获取分类列表失败")
		return
	}
	helper.Success(c, gin.H{"list": list}, "获取分类列表成功")
}

// Create 新增一个分类。
// 请求示例：POST /admin/category {"name":"后端开发","parent_id":1}
func (r categoryManagement) Create(c *gin.Context) {
	var req categorySaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "分类名称不能为空")
		return
	}

	name, msg := normalizeCategoryName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	if msg := checkCategoryParent(req.ParentID, 0); msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	exists, err := siblingCategoryNameExists(name, req.ParentID, 0)
	if err != nil {
		helper.Error(c, 1, "校验分类失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "同级下已存在同名分类")
		return
	}

	category := model.Category{
		Name:     name,
		ParentID: req.ParentID,
	}
	if err := dao.Db.Create(&category).Error; err != nil {
		helper.Error(c, 1, "新增分类失败")
		return
	}
	helper.Success(c, gin.H{"id": category.ID}, "新增分类成功")
}

// Update 修改分类名称和父分类。
// 请求示例：PUT /admin/category/4 {"name":"服务端开发","parent_id":1}
func (r categoryManagement) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "分类 ID 不合法")
		return
	}

	var req categorySaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "分类名称不能为空")
		return
	}
	name, msg := normalizeCategoryName(req.Name)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var category model.Category
	if err := dao.Db.Select("id, name, parent_id").First(&category, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "分类不存在")
			return
		}
		helper.Error(c, 1, "获取分类失败，请稍后重试")
		return
	}

	if msg := checkCategoryParent(req.ParentID, id); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	exists, err := siblingCategoryNameExists(name, req.ParentID, id)
	if err != nil {
		helper.Error(c, 1, "校验分类失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "同级下已存在同名分类")
		return
	}

	if err := dao.Db.Model(&model.Category{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name":      name,
			"parent_id": req.ParentID,
		}).Error; err != nil {
		helper.Error(c, 1, "修改分类失败")
		return
	}
	helper.Success(c, gin.H{"id": id}, "修改分类成功")
}

// Delete 删除一个分类。存在子分类或仍有文章引用时不允许删除。
// 请求示例：DELETE /admin/category/4
func (r categoryManagement) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "分类 ID 不合法")
		return
	}

	var category model.Category
	if err := dao.Db.Select("id").First(&category, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "分类不存在")
			return
		}
		helper.Error(c, 1, "获取分类失败，请稍后重试")
		return
	}

	var childCount int64
	if err := dao.Db.Model(&model.Category{}).
		Where("parent_id = ?", id).
		Count(&childCount).Error; err != nil {
		helper.Error(c, 1, "校验子分类失败，请稍后重试")
		return
	}
	if childCount > 0 {
		helper.Error(c, 1, "该分类下还有子分类，请先删除子分类")
		return
	}

	var articleCount int64
	if err := dao.Db.Model(&model.Article{}).
		Where("category_id = ?", id).
		Count(&articleCount).Error; err != nil {
		helper.Error(c, 1, "校验文章引用失败，请稍后重试")
		return
	}
	if articleCount > 0 {
		helper.Error(c, 1, "该分类下还有文章，请先调整文章分类")
		return
	}

	if err := dao.Db.Where("id = ?", id).Delete(&model.Category{}).Error; err != nil {
		helper.Error(c, 1, "删除分类失败")
		return
	}
	helper.Success(c, nil, "删除分类成功")
}

// normalizeCategoryName 去首尾空格并校验名称长度，返回规范化后的名称或错误提示。
func normalizeCategoryName(raw string) (string, string) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", "分类名称不能为空"
	}
	if utf8.RuneCountInString(name) > maxCategoryNameLength {
		return "", "分类名称不能超过 64 个字符"
	}
	return name, ""
}

// checkCategoryParent 校验 parent_id 是否合法：0 表示顶级；
// 非 0 时要求父分类存在，且父分类不能是当前分类自己或它的后代（否则会形成循环）。
// 返回空串表示合法，非空为给用户看的错误提示。
func checkCategoryParent(parentID, selfID int64) string {
	if parentID < 0 {
		return "父分类不合法"
	}
	if parentID == 0 {
		return ""
	}
	if parentID == selfID {
		return "父分类不能是当前分类"
	}
	var parent model.Category
	err := dao.Db.Select("id, parent_id").First(&parent, parentID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "父分类不存在"
	}
	if err != nil {
		return "校验父分类失败，请稍后重试"
	}
	if selfID == 0 {
		return ""
	}

	// 从父分类沿 parent_id 向上回溯祖先链：如果遇到当前分类，
	// 说明要把当前分类挂到自己的某个后代下面，会形成环，必须拒绝。
	visited := map[int64]struct{}{parent.ID: {}}
	for cur := parent; cur.ParentID != 0; {
		if cur.ParentID == selfID {
			return "父分类不能是当前分类或其子分类"
		}
		if _, seen := visited[cur.ParentID]; seen {
			break
		}
		visited[cur.ParentID] = struct{}{}
		var next model.Category
		err := dao.Db.Select("id, parent_id").First(&next, cur.ParentID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			break
		}
		if err != nil {
			return "校验父分类失败，请稍后重试"
		}
		cur = next
	}
	return ""
}

// siblingCategoryNameExists 判断同一个父分类下是否已有同名分类（excludeID 用于修改时排除自己）。
func siblingCategoryNameExists(name string, parentID, excludeID int64) (bool, error) {
	var count int64
	query := dao.Db.Model(&model.Category{}).
		Where("parent_id = ? AND name = ?", parentID, name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
