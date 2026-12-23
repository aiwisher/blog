package helper

import "golang.org/x/crypto/bcrypt"

// HashPassword 对前端传入的密码 SHA-256 摘要做 bcrypt 哈希后入库。
func HashPassword(passwordDigest string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwordDigest), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword 校验前端传入的密码 SHA-256 摘要与已存储哈希是否匹配。
func VerifyPassword(passwordDigest, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(passwordDigest)) == nil
}
