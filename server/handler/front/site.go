package front

import (
	"blog/helper"
	"blog/siteconfig"

	"github.com/gin-gonic/gin"
)

// GetSiteConfig 返回可公开的站点基础配置（站点标题、副标题、举报邮箱），供前台展示使用。
// 请求示例：GET /get_site_config
func GetSiteConfig(c *gin.Context) {
	helper.Success(c, siteconfig.Get(), "获取站点配置成功")
}
