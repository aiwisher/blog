package account

import (
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"time"
)

// 配置表 account 分组下的键名，可在后台「配置管理」中直接修改。
const (
	ConfigGroup                 = "account"
	KeyEmailCodeTTLSeconds      = "account.email_code_ttl_seconds"
	KeyEmailCodeCooldownSeconds = "account.email_code_cooldown_seconds"
	KeyEmailCodeMaxAttempts     = "account.email_code_max_attempts"
	KeyHandoffTicketTTLSeconds  = "account.handoff_ticket_ttl_seconds"
	defaultEmailCodeTTL         = 2 * time.Minute
	defaultEmailCodeCooldown    = 60 * time.Second
	defaultEmailCodeMaxAttempts = 5
	defaultHandoffTicketTTL     = 60 * time.Second
)

// Settings 是邮箱验证码与登录交接票据的时效配置。
type Settings struct {
	EmailCodeTTL         time.Duration
	EmailCodeCooldown    time.Duration
	EmailCodeMaxAttempts int
	HandoffTicketTTL     time.Duration
}

func defaultSettings() Settings {
	return Settings{
		EmailCodeTTL:         defaultEmailCodeTTL,
		EmailCodeCooldown:    defaultEmailCodeCooldown,
		EmailCodeMaxAttempts: defaultEmailCodeMaxAttempts,
		HandoffTicketTTL:     defaultHandoffTicketTTL,
	}
}

// LoadSettings 读取账号相关时效配置，缺失或非法时回退默认值。
func LoadSettings() Settings {
	s := defaultSettings()
	s.EmailCodeTTL = time.Duration(dao.ConfigInt(KeyEmailCodeTTLSeconds, int(s.EmailCodeTTL/time.Second), 30, 3600)) * time.Second
	s.EmailCodeCooldown = time.Duration(dao.ConfigInt(KeyEmailCodeCooldownSeconds, int(s.EmailCodeCooldown/time.Second), 1, 3600)) * time.Second
	s.EmailCodeMaxAttempts = dao.ConfigInt(KeyEmailCodeMaxAttempts, s.EmailCodeMaxAttempts, 1, 100)
	s.HandoffTicketTTL = time.Duration(dao.ConfigInt(KeyHandoffTicketTTLSeconds, int(s.HandoffTicketTTL/time.Second), 10, 600)) * time.Second
	return s
}

// EnsureDefaults 确保 config 表存在账号时效默认配置项。
func EnsureDefaults() error {
	s := defaultSettings()
	return dao.EnsureConfigDefaults([]model.Config{
		{Name: KeyEmailCodeTTLSeconds, Value: strconv.Itoa(int(s.EmailCodeTTL / time.Second)), GroupName: ConfigGroup},
		{Name: KeyEmailCodeCooldownSeconds, Value: strconv.Itoa(int(s.EmailCodeCooldown / time.Second)), GroupName: ConfigGroup},
		{Name: KeyEmailCodeMaxAttempts, Value: strconv.Itoa(s.EmailCodeMaxAttempts), GroupName: ConfigGroup},
		{Name: KeyHandoffTicketTTLSeconds, Value: strconv.Itoa(int(s.HandoffTicketTTL / time.Second)), GroupName: ConfigGroup},
	})
}
