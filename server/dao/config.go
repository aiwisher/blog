package dao

import (
	"blog/dao/model"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

const configCacheTTL = 3 * time.Second

var configValuesCache = struct {
	sync.RWMutex
	values   map[string]string
	loadedAt time.Time
}{}

// loadConfigValues 读取 config 表并做短时缓存，避免聊天、评论等高频路径每条请求都查库。
func loadConfigValues() map[string]string {
	configValuesCache.RLock()
	if configValuesCache.values != nil && time.Since(configValuesCache.loadedAt) < configCacheTTL {
		values := configValuesCache.values
		configValuesCache.RUnlock()
		return values
	}
	stale := configValuesCache.values
	configValuesCache.RUnlock()

	var rows []model.Config
	if err := Db.Select("name, value").Find(&rows).Error; err != nil {
		if stale != nil {
			return stale
		}
		return map[string]string{}
	}
	values := make(map[string]string, len(rows))
	for _, row := range rows {
		values[row.Name] = row.Value
	}
	configValuesCache.Lock()
	configValuesCache.values = values
	configValuesCache.loadedAt = time.Now()
	configValuesCache.Unlock()
	return values
}

// InvalidateConfigCache 在配置发生增删改后立即清空缓存，保证后续读取生效。
func InvalidateConfigCache() {
	configValuesCache.Lock()
	configValuesCache.values = nil
	configValuesCache.loadedAt = time.Time{}
	configValuesCache.Unlock()
}

// ConfigValue 返回配置原始值及是否存在。
func ConfigValue(name string) (string, bool) {
	value, ok := loadConfigValues()[name]
	return value, ok
}

// ConfigString 读取字符串配置，未配置或为空时返回 fallback。
func ConfigString(name, fallback string) string {
	if value, ok := ConfigValue(name); ok {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return fallback
}

// ConfigRaw 读取原始配置值（保留换行与空白），未配置或为空时返回 fallback。
func ConfigRaw(name, fallback string) string {
	if value, ok := ConfigValue(name); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

// ConfigInt 读取整数配置并限制在 [min, max]，非法或缺失时返回 fallback。
func ConfigInt(name string, fallback, min, max int) int {
	raw, ok := ConfigValue(name)
	if !ok {
		return fallback
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < min || value > max {
		return fallback
	}
	return value
}

// ConfigFloat 读取浮点配置并限制在 [min, max]，非法或缺失时返回 fallback。
func ConfigFloat(name string, fallback, min, max float64) float64 {
	raw, ok := ConfigValue(name)
	if !ok {
		return fallback
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || value < min || value > max {
		return fallback
	}
	return value
}

// ConfigBool 读取布尔配置，支持 true/false、1/0、yes/no、on/off，非法或缺失时返回 fallback。
func ConfigBool(name string, fallback bool) bool {
	raw, ok := ConfigValue(name)
	if !ok {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}

// ConfigLines 读取按换行分隔的列表配置（用于敏感词、正则、关键词等），缺失时返回 fallback。
func ConfigLines(name string, fallback []string) []string {
	raw, ok := ConfigValue(name)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	lines := make([]string, 0, 16)
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	if len(lines) == 0 {
		return fallback
	}
	return lines
}

// ConfigCSV 读取按英文逗号分隔的列表配置（用于扩展名等），缺失时返回 fallback。
func ConfigCSV(name string, fallback []string) []string {
	raw, ok := ConfigValue(name)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	items := make([]string, 0, 8)
	for _, item := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	if len(items) == 0 {
		return fallback
	}
	return items
}

// EnsureConfigDefaults 仅补充缺失的默认配置项，不覆盖已有配置。
func EnsureConfigDefaults(defaults []model.Config) error {
	for _, item := range defaults {
		var existing model.Config
		err := Db.Select("id").Where("name = ?", item.Name).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := Db.Create(&item).Error; err != nil {
			return err
		}
	}
	InvalidateConfigCache()
	return nil
}
