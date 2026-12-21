package middleware

import (
	"blog/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var allowedCORSOrigins = func() map[string]struct{} {
	set := make(map[string]struct{})
	for _, origin := range config.GetAllowedCORSOrigins() {
		normalized := strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
		if normalized != "" {
			set[normalized] = struct{}{}
		}
	}
	return set
}()

func isAllowedCORSOrigin(origin string) bool {
	normalized := strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
	_, ok := allowedCORSOrigins[normalized]
	return ok
}

// CORS 只对白名单内的前端 Origin 回显跨域响应头，不再放行任意来源。
// 白名单由 CORS_ALLOWED_ORIGINS 配置，未配置时默认站点地址与本地开发端口。
func CORS(c *gin.Context) {
	origin := strings.TrimSpace(c.GetHeader("Origin"))
	if origin != "" && isAllowedCORSOrigin(origin) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "600")
	}
	// 浏览器发送跨域写请求前会先发一个 OPTIONS 预检请求，这里直接返回 204。
	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}
