package router

import (
	"blog/handler/account"
	"blog/middleware"

	"github.com/gin-gonic/gin"
)

// registerAccount 注册账号相关路由：登录、注册、验证码、找回密码、登录票据与账号设置。
func registerAccount(r *gin.Engine, admin *gin.RouterGroup) {
	// 登录：POST /login，统一使用邮箱 + 密码 + 图形验证码。
	r.POST("/login", account.Handler.Login)
	// 发送注册邮箱验证码：POST /send_email_code。
	r.POST("/send_email_code", account.Handler.SendEmailCode)
	// 校验邮箱验证码：POST /verify_email_code。
	r.POST("/verify_email_code", account.Handler.VerifyEmailCode)
	// 注册：POST /register，自动生成十位数字账号 ID。
	r.POST("/register", account.Handler.Register)
	// 获取图形验证码：GET /captcha。
	r.GET("/captcha", account.Handler.GetCaptcha)
	// 找回密码：发送重置密码邮箱验证码并重置密码。
	r.POST("/send_reset_password_code", account.Handler.SendResetPasswordCode)
	r.POST("/reset_password", account.Handler.ResetPassword)
	// 用一次性票据兑换管理员登录态：POST /admin/handoff/exchange。
	r.POST("/admin/handoff/exchange", account.Handler.ExchangeHandoffTicket)
	// 为当前管理员签发一次性后台登录票据：POST /admin/handoff/ticket。
	admin.POST("/handoff/ticket", account.Handler.CreateHandoffTicket)

	// 前台账号设置（需要登录）：换绑邮箱、注销账号。
	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthRequired)
	userGroup.POST("/email/code", account.Handler.SendChangeEmailCode)
	userGroup.PUT("/email", account.Handler.ChangeEmail)
	userGroup.POST("/account/delete", account.Handler.DeleteMyAccount)
}
