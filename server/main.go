// Package main 是博客服务端的入口程序。
package main

import (
	"blog/ai"
	"blog/config"
	"blog/dao"
	"blog/dao/model"
	"blog/middleware"
	"blog/router"
	"blog/worker"
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

// main 启动 HTTP 服务：初始化数据库表结构、注册路由，然后监听端口。
func main() {
	// gin.Default() 会自带两个中间件：Logger（打印访问日志）和 Recovery（捕获 panic 防止进程崩溃）。
	r := gin.Default()

	// 新表由这里自动迁移创建，新增字段后重启服务即可同步表结构。
	if err := dao.Db.AutoMigrate(&model.UserProfile{}, &model.Comment{}, &model.ArticleLike{}, &model.AIReviewLog{}); err != nil {
		panic(err)
	}
	if err := ai.EnsureDefaults(); err != nil {
		log.Printf("初始化 AI 审阅默认配置失败: %v", err)
	}
	worker.Start(context.Background())

	// CORS 中间件：前端 Vite 开发服务器（5173 端口）和后端（8008 端口）端口不同，
	// 浏览器会按跨域请求处理，这里允许任意来源访问。
	r.Use(middleware.CORS)

	// 头像等上传文件通过静态路由访问，文件保存在运行目录的 uploads 下。
	r.Static("/uploads", "./uploads")

	// 注册后台接口
	router.RegisterAdmin(r)

	// 注册前台接口
	router.RegisterFront(r)

	// 监听地址和端口来自 .env 中的 SERVER_HOST / SERVER_PORT。
	c := config.GetServerConfig()
	_ = r.Run(fmt.Sprintf("%s:%s", c.Host, c.Port))
}
