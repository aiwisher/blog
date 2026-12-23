package config

import (
	"blog/dao"
	"blog/dao/model"
)

const RateLimitConfigGroup = "cyber_debate"

var defaultRateLimitConfigs = map[string]string{
	"rate_limit.cyber_list":   "2,20",
	"rate_limit.cyber_detail": "2,30",
	"rate_limit.cyber_sse":    "0.5,10",
	"rate_limit.cyber_create": "0.1,3",
	"rate_limit.cyber_start":  "0.05,2",
	"rate_limit.cyber_stop":   "0.2,5",
	"rate_limit.cyber_delete": "0.2,5",
}

// EnsureRateLimitDefaults 确保 config 表存在赛博斗蛐蛐接口默认限流配置项。
func EnsureRateLimitDefaults() error {
	defaults := make([]model.Config, 0, len(defaultRateLimitConfigs))
	for name, value := range defaultRateLimitConfigs {
		defaults = append(defaults, model.Config{Name: name, Value: value, GroupName: RateLimitConfigGroup})
	}
	return dao.EnsureConfigDefaults(defaults)
}
