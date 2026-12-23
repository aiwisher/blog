package account

import (
	envconfig "blog/config"
	"blog/dao"
	"blog/dao/model"
	"strconv"
	"time"
)

// 配置表 account/email/auth 分组下的键名，可在后台「配置管理」中直接修改。
const (
	ConfigGroup                 = "account"
	KeyEmailCodeTTLSeconds      = "account.email_code_ttl_seconds"
	KeyEmailCodeCooldownSeconds = "account.email_code_cooldown_seconds"
	KeyEmailCodeMaxAttempts     = "account.email_code_max_attempts"
	KeyHandoffTicketTTLSeconds  = "account.handoff_ticket_ttl_seconds"
	EmailConfigGroup            = ConfigGroup
	KeySMTPHost                 = "email.smtp_host"
	KeySMTPPort                 = "email.smtp_port"
	KeySMTPUsername             = "email.smtp_username"
	KeySMTPFrom                 = "email.smtp_from"
	KeyEmailDevMode             = "email.dev_mode"
	AuthConfigGroup             = ConfigGroup
	KeyJWTExpireHours           = "auth.jwt_expire_hours"
	defaultEmailCodeTTL         = 2 * time.Minute
	defaultEmailCodeCooldown    = 60 * time.Second
	defaultEmailCodeMaxAttempts = 5
	defaultHandoffTicketTTL     = 60 * time.Second
	defaultSMTPPort             = 465
	defaultJWTExpireHours       = 24
)

// EmailConfig 是发送邮箱验证码的 SMTP 配置，SMTP_PASSWORD 只从环境变量读取。
type EmailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	DevMode  bool
}

// LoadEmailConfig 通过 dao/config 读取 SMTP 配置，密码只从环境变量读取。
func LoadEmailConfig() EmailConfig {
	username := dao.ConfigString(KeySMTPUsername, "")
	from := dao.ConfigString(KeySMTPFrom, username)
	return EmailConfig{
		Host:     dao.ConfigString(KeySMTPHost, ""),
		Port:     dao.ConfigInt(KeySMTPPort, defaultSMTPPort, 1, 65535),
		Username: username,
		Password: envconfig.GetSMTPPassword(),
		From:     from,
		DevMode:  dao.ConfigBool(KeyEmailDevMode, false),
	}
}

// JWTExpireHours 返回 JWT 过期小时数。
func JWTExpireHours() int {
	return dao.ConfigInt(KeyJWTExpireHours, defaultJWTExpireHours, 1, 720)
}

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
		{Name: KeySMTPHost, Value: "", GroupName: EmailConfigGroup},
		{Name: KeySMTPPort, Value: strconv.Itoa(defaultSMTPPort), GroupName: EmailConfigGroup},
		{Name: KeySMTPUsername, Value: "", GroupName: EmailConfigGroup},
		{Name: KeySMTPFrom, Value: "", GroupName: EmailConfigGroup},
		{Name: KeyEmailDevMode, Value: "false", GroupName: EmailConfigGroup},
		{Name: KeyJWTExpireHours, Value: strconv.Itoa(defaultJWTExpireHours), GroupName: AuthConfigGroup},
	})
}
