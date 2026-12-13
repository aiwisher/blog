// Package helper 封装接口统一的响应格式。
package helper

import "github.com/gin-gonic/gin"

// Resp 是所有接口的统一响应结构：
//   - Code：业务状态码，0 表示成功，非 0 表示失败
//   - Msg：提示信息
//   - Data：业务数据，失败时为 null
type Resp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// Success 返回成功响应，业务码固定为 0。
// 注意：HTTP 状态码恒为 200，前端通过 code 判断业务是否成功。
func Success(c *gin.Context, data any, msg string) {
	c.JSON(200, Resp{
		0,
		msg,
		data,
	})
}

// Error 返回失败响应，code 由调用方指定（如参数错误、数据库错误）。
// 同样保持 HTTP 200，前端统一按 code 判断。
func Error(c *gin.Context, code int, msg string) {
	c.JSON(200, Resp{
		code,
		msg,
		nil,
	})
}
