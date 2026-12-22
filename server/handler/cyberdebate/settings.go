package cyberdebate

import (
	"blog/dao"
	"blog/dao/model"
	"blog/handler/ai"
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// 配置表 cyber_debate 分组下的键名，可在后台「配置管理」中直接修改。
const (
	ConfigGroup           = "cyber_debate"
	KeyEnabled            = "cyber_debate.enabled"
	KeyDailyPerUser       = "cyber_debate.daily_per_user"
	KeyCooldownSeconds    = "cyber_debate.cooldown_seconds"
	KeyDailyGlobal        = "cyber_debate.daily_global"
	KeyMaxConcurrent      = "cyber_debate.max_concurrent"
	KeyMaxDraftsPerUser   = "cyber_debate.max_drafts_per_user"
	KeyRequireRealName    = "cyber_debate.require_real_name"
	KeyDraftRetentionDays = "cyber_debate.draft_retention_days"
)

const (
	defaultDailyPerUser       = 5
	defaultCooldownSeconds    = 60
	defaultDailyGlobal        = 50
	defaultMaxConcurrent      = 2
	defaultMaxDraftsPerUser   = 20
	defaultDraftRetentionDays = 7
)

// Settings 是赛博斗蛐蛐的配额与准入配置，由 config 表读取，缺失项使用默认值。
type Settings struct {
	Enabled            bool
	DailyPerUser       int
	CooldownSeconds    int
	DailyGlobal        int
	MaxConcurrent      int
	MaxDraftsPerUser   int
	RequireRealName    bool
	DraftRetentionDays int
}

func defaultSettings() Settings {
	return Settings{
		Enabled:            true,
		DailyPerUser:       defaultDailyPerUser,
		CooldownSeconds:    defaultCooldownSeconds,
		DailyGlobal:        defaultDailyGlobal,
		MaxConcurrent:      defaultMaxConcurrent,
		MaxDraftsPerUser:   defaultMaxDraftsPerUser,
		RequireRealName:    false,
		DraftRetentionDays: defaultDraftRetentionDays,
	}
}

// LoadSettings 读取配置表 cyber_debate 分组，每次开赛/创建时动态生效，便于后台即时调额。
func LoadSettings() Settings {
	s := defaultSettings()
	values := map[string]string{}
	var configs []model.Config
	if err := dao.Db.Where("group_name = ?", ConfigGroup).Find(&configs).Error; err == nil {
		for _, item := range configs {
			values[item.Name] = item.Value
		}
	}
	if v, ok := parseConfigBool(values[KeyEnabled]); ok {
		s.Enabled = v
	}
	if v, ok := parseConfigInt(values[KeyDailyPerUser], 1, 1000); ok {
		s.DailyPerUser = v
	}
	if v, ok := parseConfigInt(values[KeyCooldownSeconds], 0, 3600); ok {
		s.CooldownSeconds = v
	}
	if v, ok := parseConfigInt(values[KeyDailyGlobal], 1, 10000); ok {
		s.DailyGlobal = v
	}
	if v, ok := parseConfigInt(values[KeyMaxConcurrent], 1, 50); ok {
		s.MaxConcurrent = v
	}
	if v, ok := parseConfigInt(values[KeyMaxDraftsPerUser], 1, 200); ok {
		s.MaxDraftsPerUser = v
	}
	if v, ok := parseConfigBool(values[KeyRequireRealName]); ok {
		s.RequireRealName = v
	}
	if v, ok := parseConfigInt(values[KeyDraftRetentionDays], 1, 90); ok {
		s.DraftRetentionDays = v
	}
	return s
}

// EnsureDefaults 确保配置表存在赛博斗蛐蛐默认配置项，便于在后台直接调整。
func EnsureDefaults() error {
	s := defaultSettings()
	defaults := []model.Config{
		{Name: KeyEnabled, Value: strconv.FormatBool(s.Enabled), GroupName: ConfigGroup},
		{Name: KeyDailyPerUser, Value: strconv.Itoa(s.DailyPerUser), GroupName: ConfigGroup},
		{Name: KeyCooldownSeconds, Value: strconv.Itoa(s.CooldownSeconds), GroupName: ConfigGroup},
		{Name: KeyDailyGlobal, Value: strconv.Itoa(s.DailyGlobal), GroupName: ConfigGroup},
		{Name: KeyMaxConcurrent, Value: strconv.Itoa(s.MaxConcurrent), GroupName: ConfigGroup},
		{Name: KeyMaxDraftsPerUser, Value: strconv.Itoa(s.MaxDraftsPerUser), GroupName: ConfigGroup},
		{Name: KeyRequireRealName, Value: strconv.FormatBool(s.RequireRealName), GroupName: ConfigGroup},
		{Name: KeyDraftRetentionDays, Value: strconv.Itoa(s.DraftRetentionDays), GroupName: ConfigGroup},
	}
	for i := range defaults {
		var existing model.Config
		err := dao.Db.Where("name = ?", defaults[i].Name).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := dao.Db.Create(&defaults[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

// HandleConfigChanged 在后台修改关键配置后回调：关闭功能或切到 Mock 时停止所有运行中的比赛。
func HandleConfigChanged(name, value string) {
	switch strings.TrimSpace(name) {
	case KeyEnabled:
		if enabled, ok := parseConfigBool(value); ok && !enabled {
			DefaultService().StopAll()
		}
	case ai.KeyMock:
		if mock, ok := parseConfigBool(value); ok && mock {
			DefaultService().StopAll()
		}
	}
}

func parseConfigBool(raw string) (bool, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	switch value {
	case "":
		return false, false
	case "true", "1", "yes", "on":
		return true, true
	case "false", "0", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func parseConfigInt(raw string, min, max int) (int, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, false
	}
	v, err := strconv.Atoi(value)
	if err != nil || v < min || v > max {
		return 0, false
	}
	return v, true
}
