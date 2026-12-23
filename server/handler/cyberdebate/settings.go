package cyberdebate

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"strings"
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
	KeyDebaterPrompt      = "cyber_debate.debater_prompt"
	KeyJudgePrompt        = "cyber_debate.judge_prompt"
	KeyHostOpening        = "cyber_debate.host_opening"
	KeyHostQuickRebuttal  = "cyber_debate.host_quick_rebuttal"
	KeyHostCrossExam      = "cyber_debate.host_cross_exam"
	KeyHostFreeDebate     = "cyber_debate.host_free_debate"
	KeyHostClosing        = "cyber_debate.host_closing"
	KeyHostJudgeIntro     = "cyber_debate.host_judge_intro"
	KeyTemperatureDebater = "cyber_debate.temperature_debater"
	KeyTemperatureJudge   = "cyber_debate.temperature_judge"
	KeyMaxTokens          = "cyber_debate.max_tokens"
	KeyMaxTranscriptRunes = "cyber_debate.max_transcript_runes"
	KeyStreamTimeoutSec   = "cyber_debate.stream_timeout_seconds"
)

const (
	defaultDailyPerUser       = 5
	defaultCooldownSeconds    = 60
	defaultDailyGlobal        = 50
	defaultMaxConcurrent      = 2
	defaultMaxDraftsPerUser   = 20
	defaultDraftRetentionDays = 7
	defaultStreamTimeoutSec   = 180
)

// Settings 是赛博斗蛐蛐的配额、准入与模型调用配置，由 config 表读取，缺失项使用默认值。
type Settings struct {
	Enabled              bool
	DailyPerUser         int
	CooldownSeconds      int
	DailyGlobal          int
	MaxConcurrent        int
	MaxDraftsPerUser     int
	RequireRealName      bool
	DraftRetentionDays   int
	DebaterPrompt        string
	JudgePrompt          string
	HostOpening          string
	HostQuickRebuttal    string
	HostCrossExam        string
	HostFreeDebate       string
	HostClosing          string
	HostJudgeIntro       string
	TemperatureDebater   float64
	TemperatureJudge     float64
	MaxTokens            int
	MaxTranscriptRunes   int
	StreamTimeoutSeconds int
}

func defaultSettings() Settings {
	return Settings{
		Enabled:              true,
		DailyPerUser:         defaultDailyPerUser,
		CooldownSeconds:      defaultCooldownSeconds,
		DailyGlobal:          defaultDailyGlobal,
		MaxConcurrent:        defaultMaxConcurrent,
		MaxDraftsPerUser:     defaultMaxDraftsPerUser,
		RequireRealName:      false,
		DraftRetentionDays:   defaultDraftRetentionDays,
		DebaterPrompt:        defaultDebaterPrompt,
		JudgePrompt:          judgeSystemPrompt,
		HostOpening:          hostOpening,
		HostQuickRebuttal:    hostQuickRebuttal,
		HostCrossExam:        hostStandardCrossExam,
		HostFreeDebate:       hostStandardFreeDebate,
		HostClosing:          hostStandardClosing,
		HostJudgeIntro:       hostJudgeIntro,
		TemperatureDebater:   DebaterTemperature,
		TemperatureJudge:     JudgeTemperature,
		MaxTokens:            MaxTokens,
		MaxTranscriptRunes:   MaxTranscriptRunes,
		StreamTimeoutSeconds: defaultStreamTimeoutSec,
	}
}

// LoadSettings 通过 dao/config 读取 cyber_debate 分组配置，每次开赛/创建时动态生效。
func LoadSettings() Settings {
	s := defaultSettings()
	s.Enabled = dao.ConfigBool(KeyEnabled, s.Enabled)
	s.DailyPerUser = dao.ConfigInt(KeyDailyPerUser, s.DailyPerUser, 1, 1000)
	s.CooldownSeconds = dao.ConfigInt(KeyCooldownSeconds, s.CooldownSeconds, 0, 3600)
	s.DailyGlobal = dao.ConfigInt(KeyDailyGlobal, s.DailyGlobal, 1, 10000)
	s.MaxConcurrent = dao.ConfigInt(KeyMaxConcurrent, s.MaxConcurrent, 1, 50)
	s.MaxDraftsPerUser = dao.ConfigInt(KeyMaxDraftsPerUser, s.MaxDraftsPerUser, 1, 200)
	s.RequireRealName = dao.ConfigBool(KeyRequireRealName, s.RequireRealName)
	s.DraftRetentionDays = dao.ConfigInt(KeyDraftRetentionDays, s.DraftRetentionDays, 1, 90)
	s.DebaterPrompt = dao.ConfigRaw(KeyDebaterPrompt, s.DebaterPrompt)
	s.JudgePrompt = dao.ConfigRaw(KeyJudgePrompt, s.JudgePrompt)
	s.HostOpening = dao.ConfigRaw(KeyHostOpening, s.HostOpening)
	s.HostQuickRebuttal = dao.ConfigRaw(KeyHostQuickRebuttal, s.HostQuickRebuttal)
	s.HostCrossExam = dao.ConfigRaw(KeyHostCrossExam, s.HostCrossExam)
	s.HostFreeDebate = dao.ConfigRaw(KeyHostFreeDebate, s.HostFreeDebate)
	s.HostClosing = dao.ConfigRaw(KeyHostClosing, s.HostClosing)
	s.HostJudgeIntro = dao.ConfigRaw(KeyHostJudgeIntro, s.HostJudgeIntro)
	s.TemperatureDebater = dao.ConfigFloat(KeyTemperatureDebater, s.TemperatureDebater, 0, 2)
	s.TemperatureJudge = dao.ConfigFloat(KeyTemperatureJudge, s.TemperatureJudge, 0, 2)
	s.MaxTokens = dao.ConfigInt(KeyMaxTokens, s.MaxTokens, 1, 100000)
	s.MaxTranscriptRunes = dao.ConfigInt(KeyMaxTranscriptRunes, s.MaxTranscriptRunes, 100, 1000000)
	s.StreamTimeoutSeconds = dao.ConfigInt(KeyStreamTimeoutSec, s.StreamTimeoutSeconds, 5, 1800)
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
		{Name: KeyDebaterPrompt, Value: s.DebaterPrompt, GroupName: ConfigGroup},
		{Name: KeyJudgePrompt, Value: s.JudgePrompt, GroupName: ConfigGroup},
		{Name: KeyHostOpening, Value: s.HostOpening, GroupName: ConfigGroup},
		{Name: KeyHostQuickRebuttal, Value: s.HostQuickRebuttal, GroupName: ConfigGroup},
		{Name: KeyHostCrossExam, Value: s.HostCrossExam, GroupName: ConfigGroup},
		{Name: KeyHostFreeDebate, Value: s.HostFreeDebate, GroupName: ConfigGroup},
		{Name: KeyHostClosing, Value: s.HostClosing, GroupName: ConfigGroup},
		{Name: KeyHostJudgeIntro, Value: s.HostJudgeIntro, GroupName: ConfigGroup},
		{Name: KeyTemperatureDebater, Value: strconv.FormatFloat(s.TemperatureDebater, 'f', -1, 64), GroupName: ConfigGroup},
		{Name: KeyTemperatureJudge, Value: strconv.FormatFloat(s.TemperatureJudge, 'f', -1, 64), GroupName: ConfigGroup},
		{Name: KeyMaxTokens, Value: strconv.Itoa(s.MaxTokens), GroupName: ConfigGroup},
		{Name: KeyMaxTranscriptRunes, Value: strconv.Itoa(s.MaxTranscriptRunes), GroupName: ConfigGroup},
		{Name: KeyStreamTimeoutSec, Value: strconv.Itoa(s.StreamTimeoutSeconds), GroupName: ConfigGroup},
	}
	return dao.EnsureConfigDefaults(defaults)
}

// HandleConfigChanged 在后台修改关键配置后回调：关闭功能时停止所有运行中的比赛。
func HandleConfigChanged(name, value string) {
	switch strings.TrimSpace(name) {
	case KeyEnabled:
		if enabled, ok := parseConfigBool(value); ok && !enabled {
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
