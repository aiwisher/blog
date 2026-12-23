package helper

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	digest := strings.Repeat("ab", 32)
	hash, err := HashPassword(digest)
	if err != nil {
		t.Fatalf("HashPassword 失败: %v", err)
	}
	if hash == digest {
		t.Fatal("哈希不应与摘要相同")
	}
	if !VerifyPassword(digest, hash) {
		t.Fatal("正确摘要应校验通过")
	}
	if VerifyPassword(strings.Repeat("cd", 32), hash) {
		t.Fatal("错误摘要不应校验通过")
	}
	if VerifyPassword(digest, "not-a-bcrypt-hash") {
		t.Fatal("非法哈希不应校验通过")
	}
}
