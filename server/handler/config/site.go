package config

import (
	api "blog/api/config"
	"blog/helper"

	"github.com/gin-gonic/gin"
)

// GetSiteConfig 返回可公开的站点基础配置（站点标题、副标题、举报邮箱），供前台展示使用。
// 请求示例：GET /get_site_config
func (frontHandler) GetSiteConfig(c *gin.Context) {
	cfg := Get()
	helper.Success(c, api.SiteConfigResp{Title: cfg.Title, Subtitle: cfg.Subtitle, ReportEmail: cfg.ReportEmail}, "获取站点配置成功")
}
