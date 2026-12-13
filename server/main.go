// Package main 是博客服务端的入口程序。
package main

import (
	"blog/admin"
	"blog/config"
	"blog/front"
	"blog/middleware"
	"fmt"

	"github.com/gin-gonic/gin"
)

// main 启动 HTTP 服务：注册全局 CORS 中间件和所有接口路由，然后监听端口。
func main() {
	// gin.Default() 会自带两个中间件：Logger（打印访问日志）和 Recovery（捕获 panic 防止进程崩溃）。
	router := gin.Default()

	// CORS 中间件：前端 Vite 开发服务器（5173 端口）和后端（8008 端口）端口不同，
	// 浏览器会按跨域请求处理，这里允许任意来源访问。
	router.Use(middleware.CORS)

	// 登录：POST /login，请求体 {"username":"...","password":"..."}
	router.POST("/login", front.Login)
	// 首页文章列表，支持分页和按分类筛选：GET /?page=1&pageSize=10&categoryId=4
	router.GET("/", front.Index)
	// 标签列表：GET /get_tag_list
	router.GET("/get_tag_list", front.GetTagList)
	// 分类列表（扁平结构，前端按 parent_id 组装成树）：GET /get_category_list
	router.GET("/get_category_list", front.GetCategoryList)
	// 文章详情，同时把浏览次数 +1：GET /get_details?articleId=1
	router.GET("/get_details", front.GetDetails)
	router.GET("/get_viewsranking_list", front.GetRankings)

	//这里注册的都是admin端的路由
	adminGroup := router.Group("/admin")
	adminGroup.Use(middleware.AuthRequired, middleware.AdminRequired)
	// 后台文章列表：GET /admin/article/list?page=1&pageSize=10&categoryId=4&keyword=go
	adminGroup.GET("/article/list", admin.ArticleManagement.Index)
	adminGroup.POST("/article", admin.ArticleManagement.Create)
	adminGroup.GET("/article/:id", admin.ArticleManagement.Edit)
	adminGroup.PUT("/article/:id", admin.ArticleManagement.Update)
	adminGroup.DELETE("/article/:id", admin.ArticleManagement.Delete)

	// 监听地址和端口来自 .env 中的 SERVER_HOST / SERVER_PORT。
	c := config.GetServerConfig()
	_ = router.Run(fmt.Sprintf("%s:%s", c.Host, c.Port))
}
