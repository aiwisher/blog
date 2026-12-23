package comment

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
)

// 配置表 comment 分组下的键名，可在后台「配置管理」中直接修改。
const (
	ConfigGroup           = "comment"
	KeyMaxLength          = "comment.max_length"
	KeyMaxBytes           = "comment.max_bytes"
	KeyMaxBodyBytes       = "comment.max_body_bytes"
	KeyUserCooldown       = "comment.user_cooldown_seconds"
	KeyUserDailyLimit     = "comment.user_daily_limit"
	KeyIPMaxPerWindow     = "comment.ip_max_per_10min"
	KeyIPWindowMinutes    = "comment.ip_window_minutes"
	defaultIPWindowMinute = 10
)

// Settings 是评论功能的限流与内容长度配置，由 config 表 comment 分组读取。
type Settings struct {
	MaxLength          int
	MaxBytes           int
	MaxBodyBytes       int
	UserCooldownSecond int
	UserDailyLimit     int
	IPMaxPerWindow     int
	IPWindowMinutes    int
}

func defaultSettings() Settings {
	return Settings{
		MaxLength:          maxCommentLength,
		MaxBytes:           maxCommentBytes,
		MaxBodyBytes:       maxCommentBodyBytes,
		UserCooldownSecond: 10,
		UserDailyLimit:     commentUserDailyLimit,
		IPMaxPerWindow:     commentIPMax,
		IPWindowMinutes:    defaultIPWindowMinute,
	}
}

// LoadSettings 读取评论配置，缺失或非法时回退到默认值。
func LoadSettings() Settings {
	s := defaultSettings()
	s.MaxLength = dao.ConfigInt(KeyMaxLength, s.MaxLength, 1, 50000)
	s.MaxBytes = dao.ConfigInt(KeyMaxBytes, s.MaxBytes, 1, 200000)
	s.MaxBodyBytes = dao.ConfigInt(KeyMaxBodyBytes, s.MaxBodyBytes, 1024, 1<<20)
	s.UserCooldownSecond = dao.ConfigInt(KeyUserCooldown, s.UserCooldownSecond, 0, 86400)
	s.UserDailyLimit = dao.ConfigInt(KeyUserDailyLimit, s.UserDailyLimit, 1, 100000)
	s.IPMaxPerWindow = dao.ConfigInt(KeyIPMaxPerWindow, s.IPMaxPerWindow, 1, 100000)
	s.IPWindowMinutes = dao.ConfigInt(KeyIPWindowMinutes, s.IPWindowMinutes, 1, 1440)
	return s
}

// EnsureDefaults 确保 config 表存在评论默认配置项。
func EnsureDefaults() error {
	s := defaultSettings()
	return dao.EnsureConfigDefaults([]model.Config{
		{Name: KeyMaxLength, Value: strconv.Itoa(s.MaxLength), GroupName: ConfigGroup},
		{Name: KeyMaxBytes, Value: strconv.Itoa(s.MaxBytes), GroupName: ConfigGroup},
		{Name: KeyMaxBodyBytes, Value: strconv.Itoa(s.MaxBodyBytes), GroupName: ConfigGroup},
		{Name: KeyUserCooldown, Value: strconv.Itoa(s.UserCooldownSecond), GroupName: ConfigGroup},
		{Name: KeyUserDailyLimit, Value: strconv.Itoa(s.UserDailyLimit), GroupName: ConfigGroup},
		{Name: KeyIPMaxPerWindow, Value: strconv.Itoa(s.IPMaxPerWindow), GroupName: ConfigGroup},
		{Name: KeyIPWindowMinutes, Value: strconv.Itoa(s.IPWindowMinutes), GroupName: ConfigGroup},
	})
}
