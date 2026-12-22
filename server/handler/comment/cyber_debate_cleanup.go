package comment

import (
	"blog/handler/cyberdebate"
	"context"
	"log"
	"time"
)

const cyberDebateDraftCleanupInterval = time.Hour

// cyberDebateDraftCleanupLoop 定时清理长期未开始的赛博斗蛐蛐草稿。
func cyberDebateDraftCleanupLoop(ctx context.Context) {
	cleanupExpiredCyberDebateDrafts()
	ticker := time.NewTicker(cyberDebateDraftCleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			cleanupExpiredCyberDebateDrafts()
		}
	}
}

func cleanupExpiredCyberDebateDrafts() {
	settings := cyberdebate.LoadSettings()
	days := settings.DraftRetentionDays
	if days <= 0 {
		days = 7
	}
	removed, err := cyberdebate.CleanupExpiredDrafts(time.Now().AddDate(0, 0, -days))
	if err != nil {
		log.Printf("清理过期赛博斗蛐蛐草稿失败: %v", err)
		return
	}
	if removed > 0 {
		log.Printf("已清理 %d 场过期赛博斗蛐蛐草稿", removed)
	}
}
