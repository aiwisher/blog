package config

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"strings"
)

const (
	UploadConfigGroup          = "upload"
	KeyAllowedExtensions       = "upload.allowed_extensions"
	KeyAvatarMaxSizeMB         = "upload.avatar_max_size_mb"
	KeyArticleImageMaxSizeMB   = "upload.article_image_max_size_mb"
	defaultUploadExtensionCSV  = "png,jpg,jpeg,webp,gif"
	defaultAvatarMaxSizeMB     = 5
	defaultArticleImageMaxSize = 5
)

// UploadSettings 是上传文件的扩展名与大小限制配置。
type UploadSettings struct {
	AllowedExtensions     []string
	AvatarMaxSizeMB       int
	ArticleImageMaxSizeMB int
}

func defaultUploadSettings() UploadSettings {
	return UploadSettings{
		AllowedExtensions:     []string{"png", "jpg", "jpeg", "webp", "gif"},
		AvatarMaxSizeMB:       defaultAvatarMaxSizeMB,
		ArticleImageMaxSizeMB: defaultArticleImageMaxSize,
	}
}

// LoadUploadSettings 读取 config 表 upload 分组的上传限制配置。
func LoadUploadSettings() UploadSettings {
	s := defaultUploadSettings()
	extensions := make([]string, 0, len(s.AllowedExtensions))
	for _, item := range dao.ConfigCSV(KeyAllowedExtensions, s.AllowedExtensions) {
		ext := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(item), "."))
		if ext != "" {
			extensions = append(extensions, ext)
		}
	}
	if len(extensions) > 0 {
		s.AllowedExtensions = extensions
	}
	s.AvatarMaxSizeMB = dao.ConfigInt(KeyAvatarMaxSizeMB, s.AvatarMaxSizeMB, 1, 100)
	s.ArticleImageMaxSizeMB = dao.ConfigInt(KeyArticleImageMaxSizeMB, s.ArticleImageMaxSizeMB, 1, 100)
	return s
}

// ExtensionAllowed 判断扩展名是否在上传白名单中，ext 可带点或不带点。
func (s UploadSettings) ExtensionAllowed(ext string) bool {
	ext = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	for _, item := range s.AllowedExtensions {
		if item == ext {
			return true
		}
	}
	return false
}

// ExtensionsText 返回用于错误提示的扩展名列表文本。
func (s UploadSettings) ExtensionsText() string {
	return strings.Join(s.AllowedExtensions, "、")
}

// AvatarMaxBytes 返回头像大小上限（字节）。
func (s UploadSettings) AvatarMaxBytes() int64 {
	return int64(s.AvatarMaxSizeMB) << 20
}

// ArticleImageMaxBytes 返回文章图片大小上限（字节）。
func (s UploadSettings) ArticleImageMaxBytes() int64 {
	return int64(s.ArticleImageMaxSizeMB) << 20
}

// EnsureUploadDefaults 确保 config 表存在上传限制默认配置项。
func EnsureUploadDefaults() error {
	s := defaultUploadSettings()
	return dao.EnsureConfigDefaults([]model.Config{
		{Name: KeyAllowedExtensions, Value: defaultUploadExtensionCSV, GroupName: UploadConfigGroup},
		{Name: KeyAvatarMaxSizeMB, Value: strconv.Itoa(s.AvatarMaxSizeMB), GroupName: UploadConfigGroup},
		{Name: KeyArticleImageMaxSizeMB, Value: strconv.Itoa(s.ArticleImageMaxSizeMB), GroupName: UploadConfigGroup},
	})
}
