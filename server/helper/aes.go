package helper

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// AesEncode 使用 AES-GCM 加密明文，返回 base64 编码的密文（格式为 nonce + ciphertext）。
// key 长度必须为 16、24 或 32 字节，分别对应 AES-128、AES-192、AES-256。
func AesEncode(plaintext string, key []byte) (string, error) {
	gcm, err := newAESGCM(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", errors.New("生成加密随机数失败")
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// AesDecode 解密 AesEncode 生成的 base64 密文，返回原始明文。
// 密文被篡改、key 不匹配或格式错误时返回错误。
func AesDecode(ciphertext string, key []byte) (string, error) {
	gcm, err := newAESGCM(key)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", errors.New("密文格式错误")
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("密文长度不足")
	}
	nonce, data := raw[:nonceSize], raw[nonceSize:]
	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return "", errors.New("解密失败")
	}
	return string(plain), nil
}

func newAESGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("AES 密钥长度必须为 16、24 或 32 字节")
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.New("初始化 GCM 失败")
	}
	return gcm, nil
}
