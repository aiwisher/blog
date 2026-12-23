package config

import (
	api "blog/api/config"
	"blog/dao"
	"blog/dao/model"
	"blog/handler/cyberdebate"
	"blog/helper"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxConfigNameLength    = 128
	maxConfigGroupLength   = 64
	maxConfigValueBytes    = 65535
	maxConfigRemarksLength = 500
)

// List 查询配置列表，支持按配置名模糊搜索、按所属分组精确筛选。
// 同时返回全部分组名，供前端分组筛选下拉框使用。
// 请求示例：GET /admin/config/list?keyword=title&group_name=site
func (adminHandler) List(c *gin.Context) {
	var req api.AdminConfigListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}
	list := make([]model.Config, 0)
	query := dao.Db.Model(&model.Config{})
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if groupName := strings.TrimSpace(req.GroupName); groupName != "" {
		query = query.Where("group_name = ?", groupName)
	}
	if err := query.Order("group_name ASC, id ASC").Find(&list).Error; err != nil {
		helper.Error(c, 1, "获取配置列表失败")
		return
	}

	groups := make([]string, 0)
	if err := dao.Db.Model(&model.Config{}).
		Distinct("group_name").
		Order("group_name ASC").
		Pluck("group_name", &groups).Error; err != nil {
		helper.Error(c, 1, "获取配置分组失败")
		return
	}
	items := make([]api.ConfigItem, 0, len(list))
	for _, item := range list {
		items = append(items, api.ConfigItem{ID: item.ID, Name: item.Name, Value: item.Value, GroupName: item.GroupName, Remarks: item.Remarks})
	}
	helper.Success(c, api.ConfigListResp{List: items, Groups: groups}, "获取配置列表成功")
}

// Create 新增一条配置。
// 请求示例：POST /admin/config {"name":"site_title","value":"我的博客","group_name":"site"}
func (adminHandler) Create(c *gin.Context) {
	var req api.ConfigSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "配置名不能为空")
		return
	}

	name, value, groupName, remarks, msg := normalizeConfigInput(req)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	exists, err := configNameExists(name, 0)
	if err != nil {
		helper.Error(c, 1, "校验配置失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "配置名已存在")
		return
	}
	if isBuiltinConfigName(name) {
		helper.Error(c, 1, "系统内置配置前缀（ai.、site.、legal.、chat.、comment.、cyber_debate.、upload.、rate_limit.、account.、article.、email.、auth.、security.）不允许新增自定义配置，请修改已有内置配置的值")
		return
	}
	if isSecretConfigName(name) {
		helper.Error(c, 1, "密钥、密码、令牌等敏感数据禁止存入配置表")
		return
	}

	config := model.Config{
		Name:      name,
		Value:     value,
		GroupName: groupName,
		Remarks:   remarks,
	}
	if err := dao.Db.Create(&config).Error; err != nil {
		helper.Error(c, 1, "新增配置失败")
		return
	}
	dao.InvalidateConfigCache()
	helper.Success(c, api.ConfigCreateResp{ID: config.ID}, "新增配置成功")
}

// Update 修改配置名字、配置值和所属分组。
// 请求示例：PUT /admin/config/1 {"name":"site_title","value":"新标题","group_name":"site"}
func (adminHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "配置 ID 不合法")
		return
	}

	var req api.ConfigSaveReq
	req.ID = id
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "配置名不能为空")
		return
	}
	name, value, groupName, remarks, msg := normalizeConfigInput(req)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var config model.Config
	if err := dao.Db.Select("id, name, group_name").First(&config, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "配置不存在")
			return
		}
		helper.Error(c, 1, "获取配置失败，请稍后重试")
		return
	}
	if isBuiltinConfigName(config.Name) {
		if name != config.Name {
			helper.Error(c, 1, "系统内置配置不允许修改配置名")
			return
		}
	}
	if groupName != config.GroupName {
		helper.Error(c, 1, "配置所属分组不允许修改")
		return
	}
	if isSecretConfigName(name) {
		helper.Error(c, 1, "密钥、密码、令牌等敏感数据禁止存入配置表")
		return
	}

	exists, err := configNameExists(name, id)
	if err != nil {
		helper.Error(c, 1, "校验配置失败，请稍后重试")
		return
	}
	if exists {
		helper.Error(c, 1, "配置名已存在")
		return
	}

	if err := dao.Db.Model(&model.Config{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name":       name,
			"value":      value,
			"group_name": groupName,
			"remarks":    remarks,
		}).Error; err != nil {
		helper.Error(c, 1, "修改配置失败")
		return
	}
	dao.InvalidateConfigCache()
	cyberdebate.HandleConfigChanged(name, value)
	helper.Success(c, api.ConfigUpdateResp{ID: id}, "修改配置成功")
}

// Delete 删除一条配置。
// 请求示例：DELETE /admin/config/1
func (adminHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "配置 ID 不合法")
		return
	}

	var config model.Config
	if err := dao.Db.Select("id, name").First(&config, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "配置不存在")
			return
		}
		helper.Error(c, 1, "获取配置失败，请稍后重试")
		return
	}
	if isBuiltinConfigName(config.Name) {
		helper.Error(c, 1, "系统内置配置不允许删除，可在配置管理中修改其值")
		return
	}

	if err := dao.Db.Where("id = ?", id).Delete(&model.Config{}).Error; err != nil {
		helper.Error(c, 1, "删除配置失败")
		return
	}
	dao.InvalidateConfigCache()
	helper.Success(c, api.DeleteConfigResp{}, "删除配置成功")
}

// normalizeConfigInput 校验并规范化配置名、配置值和所属分组。
// 配置值保留原始内容不做裁剪，避免破坏 JSON、多行文本等格式。
func normalizeConfigInput(req api.ConfigSaveReq) (string, string, string, string, string) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", "", "", "", "配置名不能为空"
	}
	if utf8.RuneCountInString(name) > maxConfigNameLength {
		return "", "", "", "", "配置名不能超过 128 个字符"
	}
	if strings.TrimSpace(req.Value) == "" {
		return "", "", "", "", "配置值不能为空"
	}
	if len(req.Value) > maxConfigValueBytes {
		return "", "", "", "", "配置值过长"
	}
	groupName := strings.TrimSpace(req.GroupName)
	if groupName == "" {
		return "", "", "", "", "所属分组不能为空"
	}
	if utf8.RuneCountInString(groupName) > maxConfigGroupLength {
		return "", "", "", "", "所属分组不能超过 64 个字符"
	}
	remarks := strings.TrimSpace(req.Remarks)
	if utf8.RuneCountInString(remarks) > maxConfigRemarksLength {
		return "", "", "", "", "配置备注不能超过 500 个字符"
	}
	return name, req.Value, groupName, remarks, ""
}

// isBuiltinConfigName 判断是否为系统内置配置，内置配置只允许修改值，不允许改名或删除。
func isBuiltinConfigName(name string) bool {
	for _, prefix := range []string{
		"ai.", "site.", "legal.", "chat.", "comment.", "cyber_debate.",
		"upload.", "rate_limit.", "account.", "article.", "email.", "auth.", "security.",
	} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// isSecretConfigName 粗略拦截密钥类配置名，防止敏感数据被存入面向浏览器返回的 config 表。
func isSecretConfigName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, keyword := range []string{
		"secret", "password", "passwd", "passphrase", "api_key", "apikey",
		"private_key", "privatekey", "credential", "access_key", "accesskey",
	} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	// 仅把独立词或带下划线/点号后缀的 token 视为密钥，避免误伤 max_tokens 这类数值配置。
	return lower == "token" ||
		strings.HasSuffix(lower, ".token") || strings.HasSuffix(lower, "_token") ||
		strings.HasPrefix(lower, "token.") || strings.HasPrefix(lower, "token_")
}

// configNameExists 判断配置名是否已被占用（excludeID 用于修改时排除自己）。
func configNameExists(name string, excludeID int64) (bool, error) {
	var count int64
	query := dao.Db.Model(&model.Config{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
