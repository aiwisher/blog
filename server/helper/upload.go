package helper

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// RemoveUploadFile 删除 /uploads/... 对应的本地上传文件，仅允许 avatars 与 articles 子目录，
// 并阻止路径穿越。文件不存在或路径不合法时静默跳过。
func RemoveUploadFile(url string) {
	url = strings.TrimSpace(url)
	const prefix = "/uploads/"
	if !strings.HasPrefix(url, prefix) {
		return
	}
	rel := filepath.Clean(filepath.FromSlash(url[len(prefix):]))
	if rel == "." || rel == "" || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return
	}
	firstDir := strings.Split(rel, string(filepath.Separator))[0]
	if firstDir != "avatars" && firstDir != "articles" {
		return
	}
	full := filepath.Join("uploads", rel)
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		log.Printf("删除上传文件失败 path=%s: %v", full, err)
	}
}

// DetectImageType 在 http.DetectContentType 的基础上补充 webp 识别。
func DetectImageType(head []byte) string {
	contentType := http.DetectContentType(head)
	if contentType == "application/octet-stream" && len(head) >= 12 &&
		string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return "image/webp"
	}
	return contentType
}
