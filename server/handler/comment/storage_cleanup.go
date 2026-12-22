package comment

import (
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	storageCleanupInterval = 6 * time.Hour
	storageOrphanGrace     = 24 * time.Hour
)

// storageCleanupLoop 定时清理上传目录中长时间未被任何数据引用的孤儿文件。
func storageCleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(storageCleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			cleanupOrphanUploads(time.Now())
		}
	}
}

func cleanupOrphanUploads(now time.Time) {
	cleanupOrphanDir("articles", now, func(url string) bool {
		var count int64
		if err := dao.Db.Table(model.TableNameArticle).
			Where("INSTR(content, ?) > 0", url).
			Count(&count).Error; err != nil {
			log.Printf("检查文章图片引用失败 url=%s: %v", url, err)
			return true
		}
		return count > 0
	})
	cleanupOrphanDir("avatars", now, func(url string) bool {
		var count int64
		if err := dao.Db.Table(model.TableNameUserProfile).
			Where("avatar = ?", url).
			Count(&count).Error; err != nil {
			log.Printf("检查头像引用失败 url=%s: %v", url, err)
			return true
		}
		return count > 0
	})
}

func cleanupOrphanDir(dir string, now time.Time, referenced func(url string) bool) {
	entries, err := os.ReadDir(filepath.Join("uploads", dir))
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("读取上传目录失败 dir=%s: %v", dir, err)
		}
		return
	}
	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		// 保留宽限期，避免误删刚上传、尚未写入文章或资料的图片。
		if now.Sub(info.ModTime()) < storageOrphanGrace {
			continue
		}
		name := entry.Name()
		if !isSafeUploadName(name) {
			continue
		}
		url := "/uploads/" + dir + "/" + name
		if referenced(url) {
			continue
		}
		helper.RemoveUploadFile(url)
		removed++
	}
	if removed > 0 {
		log.Printf("清理孤儿上传文件目录=%s 数量=%d", dir, removed)
	}
}

func isSafeUploadName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}
