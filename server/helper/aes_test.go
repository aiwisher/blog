package helper

import "testing"

func TestAesEncodeDecode(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	plaintext := "hello 博客 secret"

	encoded, err := AesEncode(plaintext, key)
	if err != nil {
		t.Fatalf("AesEncode 失败: %v", err)
	}
	if encoded == plaintext {
		t.Fatal("密文不应与明文相同")
	}

	decoded, err := AesDecode(encoded, key)
	if err != nil {
		t.Fatalf("AesDecode 失败: %v", err)
	}
	if decoded != plaintext {
		t.Fatalf("解密结果不一致: got %q, want %q", decoded, plaintext)
	}
}

func TestAesEncodeRandomNonce(t *testing.T) {
	key := []byte("0123456789abcdef")
	first, err := AesEncode("same", key)
	if err != nil {
		t.Fatalf("AesEncode 失败: %v", err)
	}
	second, err := AesEncode("same", key)
	if err != nil {
		t.Fatalf("AesEncode 失败: %v", err)
	}
	if first == second {
		t.Fatal("相同明文两次加密结果不应相同")
	}
}

func TestAesDecodeInvalid(t *testing.T) {
	key := []byte("0123456789abcdef")
	encoded, err := AesEncode("data", key)
	if err != nil {
		t.Fatalf("AesEncode 失败: %v", err)
	}

	if _, err := AesDecode(encoded, []byte("ffffffffffffffff")); err == nil {
		t.Fatal("错误密钥解密应当失败")
	}
	if _, err := AesDecode("not-base64@@", key); err == nil {
		t.Fatal("非法密文应当失败")
	}
	if _, err := AesEncode("data", []byte("short")); err == nil {
		t.Fatal("非法密钥长度应当失败")
	}
}
