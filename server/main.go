// Package main 是博客服务端的入口程序。
package main

import (
	"blog/config"
	"blog/dao"
	"blog/dao/model"
	"blog/handler/account"
	"blog/handler/article"
	"blog/handler/chat"
	"blog/handler/comment"
	siteconfig "blog/handler/config"
	"blog/handler/cyberdebate"
	"blog/middleware"
	"blog/router"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// main 启动 HTTP 服务：初始化数据库表结构、注册路由，然后监听端口。
func main() {
	// 启动前先校验 JWT 密钥，避免空密钥或过短密钥上线。
	if err := config.ValidateJWTConfig(); err != nil {
		log.Fatalf("安全配置校验失败: %v", err)
	}

	// gin.Default() 会自带两个中间件：Logger（打印访问日志）和 Recovery（捕获 panic 防止进程崩溃）。
	r := gin.Default()
	// 只信任 TRUSTED_PROXIES 配置的代理，未配置时直接使用 TCP 对端地址，
	// 防止客户端伪造 X-Forwarded-For 绕过按 IP 的限流与审计。
	if err := r.SetTrustedProxies(config.GetTrustedProxies()); err != nil {
		log.Fatalf("TRUSTED_PROXIES 配置无效: %v", err)
	}

	// 新表由这里自动迁移创建，新增字段后重启服务即可同步表结构。
	if err := dao.Db.AutoMigrate(
		&model.UserProfile{},
		&model.Comment{},
		&model.ArticleLike{},
		&model.AIReviewLog{},
		&model.ChatMessage{},
		&model.ChatUserState{},
		&model.ChatReport{},
		&model.ChatAuditLog{},
		&model.ChatModerationLog{},
		&model.ChatSetting{},
		&model.CyberDebate{},
		&model.CyberDebateMessage{},
	); err != nil {
		panic(err)
	}
	if err := cyberdebate.RecoverStaleRuns(); err != nil {
		log.Printf("恢复赛博斗蛐蛐中断比赛失败: %v", err)
	}
	if err := comment.EnsureAIDefaults(); err != nil {
		log.Printf("初始化评论 AI 审阅默认配置失败: %v", err)
	}
	if err := article.EnsureAIDefaults(); err != nil {
		log.Printf("初始化文章 AI 写作默认配置失败: %v", err)
	}
	if err := cyberdebate.EnsureDefaults(); err != nil {
		log.Printf("初始化赛博斗蛐蛐默认配置失败: %v", err)
	}
	if err := chat.EnsureDefaults(); err != nil {
		log.Printf("初始化聊天室默认配置失败: %v", err)
	}
	if err := comment.EnsureDefaults(); err != nil {
		log.Printf("初始化评论默认配置失败: %v", err)
	}
	if err := siteconfig.EnsureDefaults(); err != nil {
		log.Printf("初始化站点默认配置失败: %v", err)
	}
	if err := siteconfig.EnsureUploadDefaults(); err != nil {
		log.Printf("初始化上传默认配置失败: %v", err)
	}
	if err := siteconfig.EnsureRateLimitDefaults(); err != nil {
		log.Printf("初始化限流默认配置失败: %v", err)
	}
	if err := account.EnsureDefaults(); err != nil {
		log.Printf("初始化账号默认配置失败: %v", err)
	}
	if err := siteconfig.EnsureArticleDefaults(); err != nil {
		log.Printf("初始化文章默认配置失败: %v", err)
	}
	if err := siteconfig.EnsureLegalDefaults(); err != nil {
		log.Printf("初始化协议内容默认配置失败: %v", err)
	}
	// 评论审阅 worker 使用可取消的 context，服务关闭时一并停止。
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	comment.Start(workerCtx)

	// 启动聊天室核心服务（Hub 单 goroutine 循环）。
	chat.InitService(config.GetChatConfig())

	// CORS 中间件：前端 Vite 开发服务器（5173 端口）和后端（8008 端口）端口不同，
	// 浏览器会按跨域请求处理，这里允许任意来源访问。
	r.Use(middleware.CORS)

	// 头像等上传文件通过静态路由访问，文件保存在运行目录的 uploads 下。
	r.Static("/uploads", "./uploads")

	// 按功能域注册全部 HTTP 路由
	router.Register(r)

	c := config.GetServerConfig()
	addr := fmt.Sprintf("%s:%s", c.Host, c.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("服务启动: http://%s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务异常退出: %v", err)
		}
	}()

	// 优雅关闭：收到退出信号后先停止接收新请求，再关闭所有 WebSocket 连接。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务...")
	cancelWorker()
	cyberdebate.DefaultService().Shutdown()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("HTTP 服务关闭异常: %v", err)
	}
	chat.Shutdown(ctx)
	log.Println("服务已关闭")
}
