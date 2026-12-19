// Package token 定义登录签发与鉴权中间件共用的 JWT 载荷结构。
package auth

import (
	"github.com/golang-jwt/jwt/v5"
)

// Claims 是写进 JWT 负载的自定义字段，鉴权中间件验签后再解析出来。
type Claims struct {
	LoginInfo
	jwt.RegisteredClaims
}
