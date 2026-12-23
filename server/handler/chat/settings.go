package chat

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"strings"
	"time"
)

// 配置表 chat 分组下的键名，可在后台「配置管理」中直接修改。
const (
	ConfigGroup                 = "chat"
	KeyMaxMessageLength         = "chat.max_message_length"
	KeyMaxClientMsgIDLength     = "chat.max_client_msg_id_length"
	KeyMaxMessageBytes          = "chat.max_message_bytes"
	KeyWriteTimeoutSeconds      = "chat.write_timeout_seconds"
	KeyPongWaitSeconds          = "chat.pong_wait_seconds"
	KeyPingPeriodSeconds        = "chat.ping_period_seconds"
	KeySendBufferSize           = "chat.send_buffer_size"
	KeyMaxSyncMessages          = "chat.max_sync_messages"
	KeyMaxHistoryLimit          = "chat.max_history_limit"
	KeyInitialHistoryLimit      = "chat.initial_history_limit"
	KeyRecallWindowMinutes      = "chat.recall_window_minutes"
	KeyRatePerSecond            = "chat.rate_per_second"
	KeyRateBurst                = "chat.rate_burst"
	KeyRequireRealName          = "chat.require_real_name"
	KeyMaxConnectionsPerIP      = "chat.max_connections_per_ip"
	KeyAllowedOrigins           = "chat.allowed_origins"
	KeyLoginMaxFailures         = "chat.login_max_failures"
	KeyLoginFailWindowMinutes   = "chat.login_fail_window_minutes"
	KeyRegisterLimitPerHour     = "chat.register_limit_per_hour"
	KeySensitiveWords           = "chat.sensitive_words"
	KeyReportReasonMinLength    = "chat.report_reason_min_length"
	KeyReportReasonMaxLength    = "chat.report_reason_max_length"
	KeyMaxMuteMinutes           = "chat.max_mute_minutes"
	KeyMaxBanHours              = "chat.max_ban_hours"
	KeyBanReasonMaxLength       = "chat.ban_reason_max_length"
	defaultMaxConnectionsPerIP  = 10
	defaultLoginMaxFailures     = 8
	defaultLoginFailWindow      = 5 * time.Minute
	defaultRegisterLimitPerHour = 20
)

// defaultSensitiveWords 是本地敏感词兜底列表，覆盖违法与不良信息底线。
// 该列表不能替代第三方内容安全服务与人工复核，上线前需接入专业审核能力。
var defaultSensitiveWords = []string{
	"赌博", "博彩", "网赌", "六合彩", "私彩",
	"色情", "裸聊", "约炮", "招嫖", "卖淫", "嫖娼",
	"毒品", "冰毒", "海洛因", "大麻", "制毒", "吸毒",
	"枪支", "弹药", "炸药", "恐怖袭击", "暴恐", "爆炸物",
	"自杀教程", "雇凶", "绑架", "拐卖",
	"代开发票", "办假证", "刷单", "返利", "兼职日结", "高薪日结",
	"点击领取", "免费领取", "贷款秒批", "裸贷", "套路贷",
	"人肉搜索", "开盒", "网暴", "辱骂", "恐吓",
	"加微信", "加qq", "加vx", "微信号", "qq群", "私聊引流",
}

// Settings 是聊天室运行参数，由 config 表 chat 分组读取，缺失项使用默认值。
type Settings struct {
	MaxContentRunes       int
	MaxClientMsgIDLen     int
	MaxMessageBytes       int
	WriteWait             time.Duration
	PongWait              time.Duration
	PingPeriod            time.Duration
	SendBufferSize        int
	MaxSyncMessages       int
	MaxHistoryLimit       int
	InitialHistoryLimit   int
	RecallWindow          time.Duration
	RatePerSecond         float64
	RateBurst             int
	RequireRealName       bool
	MaxConnectionsPerIP   int
	AllowedOrigins        []string
	LoginMaxFailures      int
	LoginFailWindow       time.Duration
	RegisterLimitPerHour  int
	SensitiveWords        []string
	ReportReasonMinLength int
	ReportReasonMaxLength int
	MaxMuteMinutes        int
	MaxBanHours           int
	BanReasonMaxLength    int
}

func defaultSettings() Settings {
	return Settings{
		MaxContentRunes:       MaxContentRunes,
		MaxClientMsgIDLen:     MaxClientMsgIDLen,
		MaxMessageBytes:       MaxMessageSize,
		WriteWait:             WriteWait,
		PongWait:              PongWait,
		PingPeriod:            PingPeriod,
		SendBufferSize:        SendBufferSize,
		MaxSyncMessages:       MaxSyncMessages,
		MaxHistoryLimit:       MaxHistoryLimit,
		InitialHistoryLimit:   InitialHistoryLimit,
		RecallWindow:          RecallWindow,
		RatePerSecond:         1,
		RateBurst:             5,
		RequireRealName:       false,
		MaxConnectionsPerIP:   defaultMaxConnectionsPerIP,
		AllowedOrigins:        []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		LoginMaxFailures:      defaultLoginMaxFailures,
		LoginFailWindow:       defaultLoginFailWindow,
		RegisterLimitPerHour:  defaultRegisterLimitPerHour,
		SensitiveWords:        defaultSensitiveWords,
		ReportReasonMinLength: 2,
		ReportReasonMaxLength: 200,
		MaxMuteMinutes:        43200,
		MaxBanHours:           8760,
		BanReasonMaxLength:    200,
	}
}

// LoadSettings 读取聊天室配置，缺失或非法时回退到默认值。
func LoadSettings() Settings {
	s := defaultSettings()
	s.MaxContentRunes = dao.ConfigInt(KeyMaxMessageLength, s.MaxContentRunes, 1, 10000)
	s.MaxClientMsgIDLen = dao.ConfigInt(KeyMaxClientMsgIDLength, s.MaxClientMsgIDLen, 1, 256)
	s.MaxMessageBytes = dao.ConfigInt(KeyMaxMessageBytes, s.MaxMessageBytes, 256, 1<<20)
	s.WriteWait = time.Duration(dao.ConfigInt(KeyWriteTimeoutSeconds, int(s.WriteWait/time.Second), 1, 120)) * time.Second
	s.PongWait = time.Duration(dao.ConfigInt(KeyPongWaitSeconds, int(s.PongWait/time.Second), 5, 600)) * time.Second
	s.PingPeriod = time.Duration(dao.ConfigInt(KeyPingPeriodSeconds, int(s.PingPeriod/time.Second), 1, 300)) * time.Second
	if s.PingPeriod >= s.PongWait {
		s.PingPeriod = s.PongWait / 2
	}
	s.SendBufferSize = dao.ConfigInt(KeySendBufferSize, s.SendBufferSize, 1, 4096)
	s.MaxSyncMessages = dao.ConfigInt(KeyMaxSyncMessages, s.MaxSyncMessages, 1, 1000)
	s.MaxHistoryLimit = dao.ConfigInt(KeyMaxHistoryLimit, s.MaxHistoryLimit, 1, 1000)
	s.InitialHistoryLimit = dao.ConfigInt(KeyInitialHistoryLimit, s.InitialHistoryLimit, 1, s.MaxHistoryLimit)
	if s.InitialHistoryLimit > s.MaxHistoryLimit {
		s.InitialHistoryLimit = s.MaxHistoryLimit
	}
	s.RecallWindow = time.Duration(dao.ConfigInt(KeyRecallWindowMinutes, int(s.RecallWindow/time.Minute), 1, 1440)) * time.Minute
	s.RatePerSecond = dao.ConfigFloat(KeyRatePerSecond, s.RatePerSecond, 0.01, 1000)
	s.RateBurst = dao.ConfigInt(KeyRateBurst, s.RateBurst, 1, 10000)
	s.RequireRealName = dao.ConfigBool(KeyRequireRealName, s.RequireRealName)
	s.MaxConnectionsPerIP = dao.ConfigInt(KeyMaxConnectionsPerIP, s.MaxConnectionsPerIP, 1, 10000)
	s.AllowedOrigins = dao.ConfigCSV(KeyAllowedOrigins, s.AllowedOrigins)
	s.LoginMaxFailures = dao.ConfigInt(KeyLoginMaxFailures, s.LoginMaxFailures, 1, 1000)
	s.LoginFailWindow = time.Duration(dao.ConfigInt(KeyLoginFailWindowMinutes, int(s.LoginFailWindow/time.Minute), 1, 1440)) * time.Minute
	s.RegisterLimitPerHour = dao.ConfigInt(KeyRegisterLimitPerHour, s.RegisterLimitPerHour, 1, 100000)
	s.SensitiveWords = dao.ConfigLines(KeySensitiveWords, s.SensitiveWords)
	s.ReportReasonMinLength = dao.ConfigInt(KeyReportReasonMinLength, s.ReportReasonMinLength, 1, 100)
	s.ReportReasonMaxLength = dao.ConfigInt(KeyReportReasonMaxLength, s.ReportReasonMaxLength, s.ReportReasonMinLength, 2000)
	s.MaxMuteMinutes = dao.ConfigInt(KeyMaxMuteMinutes, s.MaxMuteMinutes, 1, 1000000)
	s.MaxBanHours = dao.ConfigInt(KeyMaxBanHours, s.MaxBanHours, 1, 100000)
	s.BanReasonMaxLength = dao.ConfigInt(KeyBanReasonMaxLength, s.BanReasonMaxLength, 1, 2000)
	return s
}

// EnsureDefaults 确保 config 表存在聊天室默认配置项。
func EnsureDefaults() error {
	s := defaultSettings()
	defaults := []model.Config{
		{Name: KeyMaxMessageLength, Value: strconv.Itoa(s.MaxContentRunes), GroupName: ConfigGroup},
		{Name: KeyMaxClientMsgIDLength, Value: strconv.Itoa(s.MaxClientMsgIDLen), GroupName: ConfigGroup},
		{Name: KeyMaxMessageBytes, Value: strconv.Itoa(s.MaxMessageBytes), GroupName: ConfigGroup},
		{Name: KeyWriteTimeoutSeconds, Value: strconv.Itoa(int(s.WriteWait / time.Second)), GroupName: ConfigGroup},
		{Name: KeyPongWaitSeconds, Value: strconv.Itoa(int(s.PongWait / time.Second)), GroupName: ConfigGroup},
		{Name: KeyPingPeriodSeconds, Value: strconv.Itoa(int(s.PingPeriod / time.Second)), GroupName: ConfigGroup},
		{Name: KeySendBufferSize, Value: strconv.Itoa(s.SendBufferSize), GroupName: ConfigGroup},
		{Name: KeyMaxSyncMessages, Value: strconv.Itoa(s.MaxSyncMessages), GroupName: ConfigGroup},
		{Name: KeyMaxHistoryLimit, Value: strconv.Itoa(s.MaxHistoryLimit), GroupName: ConfigGroup},
		{Name: KeyInitialHistoryLimit, Value: strconv.Itoa(s.InitialHistoryLimit), GroupName: ConfigGroup},
		{Name: KeyRecallWindowMinutes, Value: strconv.Itoa(int(s.RecallWindow / time.Minute)), GroupName: ConfigGroup},
		{Name: KeyRatePerSecond, Value: strconv.FormatFloat(s.RatePerSecond, 'f', -1, 64), GroupName: ConfigGroup},
		{Name: KeyRateBurst, Value: strconv.Itoa(s.RateBurst), GroupName: ConfigGroup},
		{Name: KeyRequireRealName, Value: strconv.FormatBool(s.RequireRealName), GroupName: ConfigGroup},
		{Name: KeyMaxConnectionsPerIP, Value: strconv.Itoa(s.MaxConnectionsPerIP), GroupName: ConfigGroup},
		{Name: KeyAllowedOrigins, Value: strings.Join(s.AllowedOrigins, ","), GroupName: ConfigGroup},
		{Name: KeyLoginMaxFailures, Value: strconv.Itoa(s.LoginMaxFailures), GroupName: ConfigGroup},
		{Name: KeyLoginFailWindowMinutes, Value: strconv.Itoa(int(s.LoginFailWindow / time.Minute)), GroupName: ConfigGroup},
		{Name: KeyRegisterLimitPerHour, Value: strconv.Itoa(s.RegisterLimitPerHour), GroupName: ConfigGroup},
		{Name: KeySensitiveWords, Value: strings.Join(s.SensitiveWords, "\n"), GroupName: ConfigGroup},
		{Name: KeyReportReasonMinLength, Value: strconv.Itoa(s.ReportReasonMinLength), GroupName: ConfigGroup},
		{Name: KeyReportReasonMaxLength, Value: strconv.Itoa(s.ReportReasonMaxLength), GroupName: ConfigGroup},
		{Name: KeyMaxMuteMinutes, Value: strconv.Itoa(s.MaxMuteMinutes), GroupName: ConfigGroup},
		{Name: KeyMaxBanHours, Value: strconv.Itoa(s.MaxBanHours), GroupName: ConfigGroup},
		{Name: KeyBanReasonMaxLength, Value: strconv.Itoa(s.BanReasonMaxLength), GroupName: ConfigGroup},
	}
	return dao.EnsureConfigDefaults(defaults)
}
