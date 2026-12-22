package article

import (
	api "blog/api/article"
	"blog/helper"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const maxArticleImageSize = 5 << 20 // 5MB

// UploadImage 上传文章正文图片，保存到 uploads/articles 并返回可访问地址。
// 请求示例：POST /admin/article/image（multipart/form-data，字段名 image）
func (adminHandler) UploadImage(c *gin.Context) {
	fileHeader, err := c.FormFile("image")
	if err != nil {
		helper.Error(c, 1, "请选择要上传的图片")
		return
	}
	if fileHeader.Size > maxArticleImageSize {
		helper.Error(c, 1, "图片大小不能超过 5MB")
		return
	}

	allowedExt := map[string]struct{}{
		".png": {}, ".jpg": {}, ".jpeg": {}, ".webp": {}, ".gif": {},
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if _, ok := allowedExt[ext]; !ok {
		helper.Error(c, 1, "仅支持 png、jpg、jpeg、webp、gif 格式的图片")
		return
	}

	// 读取文件头判断真实类型，防止把非图片文件改后缀上传。
	file, err := fileHeader.Open()
	if err != nil {
		helper.Error(c, 1, "读取图片失败")
		return
	}
	head := make([]byte, 512)
	n, _ := file.Read(head)
	_ = file.Close()
	if !strings.HasPrefix(helper.DetectImageType(head[:n]), "image/") {
		helper.Error(c, 1, "文件不是有效的图片")
		return
	}

	dir := filepath.Join("uploads", "articles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		helper.Error(c, 1, "创建图片目录失败")
		return
	}
	filename := fmt.Sprintf("article_%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(dir, filename)
	if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
		helper.Error(c, 1, "保存图片失败，请稍后重试")
		return
	}

	url := "/uploads/articles/" + filename
	helper.Success(c, api.UploadArticleImageResp{URL: url}, "图片上传成功")
}
