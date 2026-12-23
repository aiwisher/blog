package helper

import (
	"strings"
	"testing"
)

func TestEmailEncryptDecryptAndHash(t *testing.T) {
	email := "Test.User@Example.com"
	encrypted, err := EncryptEmail(email)
	if err != nil {
		t.Fatalf("EncryptEmail 失败: %v", err)
	}
	if !strings.HasPrefix(encrypted, "v1:") {
		t.Fatalf("密文应带 v1: 前缀，实际: %s", encrypted)
	}
	if strings.Contains(encrypted, "test.user") {
		t.Fatal("密文中不应包含明文邮箱")
	}

	decrypted, err := DecryptEmail(encrypted)
	if err != nil {
		t.Fatalf("DecryptEmail 失败: %v", err)
	}
	if decrypted != "test.user@example.com" {
		t.Fatalf("解密结果不一致: got %q", decrypted)
	}

	hash1 := HashEmail(email)
	hash2 := HashEmail("  test.user@example.com ")
	if hash1 != hash2 {
		t.Fatal("同一邮箱规范化后查询哈希应一致")
	}
	if len(hash1) != 64 {
		t.Fatalf("SHA-256 十六进制长度应为 64，实际 %d", len(hash1))
	}
}

func TestDecryptEmailLegacyPlaintext(t *testing.T) {
	got, err := DecryptEmail("legacy@example.com")
	if err != nil {
		t.Fatalf("DecryptEmail 失败: %v", err)
	}
	if got != "legacy@example.com" {
		t.Fatalf("历史明文应原样返回，实际 %q", got)
	}
}
