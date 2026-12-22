package auth

import (
	"blog/config"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ParseToken 解析并校验 JWT（仅接受 HMAC 签名，防止 alg=none 伪造）。
func ParseToken(raw string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(strings.TrimSpace(raw), &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTConfig().Secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
