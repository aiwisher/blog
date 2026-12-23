package helper

import (
	"blog/config"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const emailCipherPrefix = "v1:"

// normalizeEmail 统一邮箱大小写和首尾空白，保证加密和查询哈希使用同一形式。
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// HashEmail 计算邮箱查询哈希：SHA-256(规范化邮箱)，返回小写十六进制。
// 用于在邮箱密文上做等值查询，同一邮箱始终得到相同结果。
func HashEmail(email string) string {
	sum := sha256.Sum256([]byte(normalizeEmail(email)))
	return hex.EncodeToString(sum[:])
}

// EncryptEmail 使用 AES-GCM 加密规范化后的邮箱，返回带 "v1:" 前缀的密文。
func EncryptEmail(email string) (string, error) {
	key, err := config.GetDataEncryptionKey()
	if err != nil {
		return "", err
	}
	encoded, err := AesEncode(normalizeEmail(email), key)
	if err != nil {
		return "", err
	}
	return emailCipherPrefix + encoded, nil
}

// DecryptEmail 解密 EncryptEmail 生成的邮箱密文。
// 对没有 "v1:" 前缀的历史明文数据原样返回，便于平滑迁移。
func DecryptEmail(stored string) (string, error) {
	stored = strings.TrimSpace(stored)
	if !strings.HasPrefix(stored, emailCipherPrefix) {
		return stored, nil
	}
	key, err := config.GetDataEncryptionKey()
	if err != nil {
		return "", err
	}
	return AesDecode(strings.TrimPrefix(stored, emailCipherPrefix), key)
}

// MaskEmail 对邮箱做脱敏展示，例如 admin@example.com -> a***@example.com。
func MaskEmail(email string) string {
	email = normalizeEmail(email)
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return "***"
	}
	if at == 1 {
		return "*" + email[at:]
	}
	return email[:1] + "***" + email[at:]
}
