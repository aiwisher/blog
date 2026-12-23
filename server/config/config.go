// Package config 负责加载 .env 文件，并提供读取配置的函数。
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// init 在包被导入时自动执行，把 .env 里的键值对加载到进程环境变量中。
// 默认从当前工作目录的 .env 加载；子包测试时工作目录在子目录，会向上查找最近的 .env。
func init() {
	if err := loadEnv(); err != nil {
		// 配置是启动的必要条件，加载失败直接 panic，让问题尽早暴露。
		panic(err)
	}
}

func loadEnv() error {
	if err := godotenv.Load(".env"); err == nil {
		return nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for i := 0; i < 4; i++ {
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
		path := filepath.Join(dir, ".env")
		if _, statErr := os.Stat(path); statErr == nil {
			return godotenv.Load(path)
		}
	}
	return godotenv.Load(".env")
}

// GetDbConfig 从环境变量读取数据库连接配置。
func GetDbConfig() DbConfig {
	return DbConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Database: os.Getenv("DB_DATABASE"),
	}
}

// DbConfig 是数据库连接配置，字段与 .env 中的键一一对应。
type DbConfig struct {
	// Host 数据库主机地址，例如 127.0.0.1
	Host string `env:"DB_HOST"`
	// Port 数据库端口，例如 3306
	Port string `env:"DB_PORT"`
	// User 数据库用户名，例如 root
	User string `env:"DB_USER"`
	// Password 数据库密码
	Password string `env:"DB_PASSWORD"`
	// Database 要连接的数据库名，例如 blog_db
	Database string `env:"DB_DATABASE"`
}

// GetServerConfig 从环境变量读取 HTTP 服务的监听配置。
func GetServerConfig() ServerConfig {
	return ServerConfig{
		Host: os.Getenv("SERVER_HOST"),
		Port: os.Getenv("SERVER_PORT"),
	}
}

// ServerConfig 是 HTTP 服务的监听配置。
type ServerConfig struct {
	// Host 监听地址，例如 127.0.0.1
	Host string `env:"SERVER_HOST"`
	// Port 监听端口，例如 8008
	Port string `env:"SERVER_PORT"`
}

// GetJWTConfig 从环境变量读取 JWT 配置。
func GetJWTConfig() JWTConfig {
	hours, err := strconv.Atoi(strings.TrimSpace(os.Getenv("JWT_EXPIRE_HOURS")))
	if err != nil || hours <= 0 {
		hours = 24
	}
	return JWTConfig{
		Secret:      strings.TrimSpace(os.Getenv("JWT_SECRET")),
		ExpireHours: hours,
	}
}

// ValidateJWTConfig 在启动时校验 JWT 密钥，避免空密钥或过短密钥上线。
func ValidateJWTConfig() error {
	c := GetJWTConfig()
	if c.Secret == "" {
		return errors.New("JWT_SECRET 未配置，请在 server/.env 中设置至少 32 字节的随机密钥")
	}
	if len(c.Secret) < 32 {
		return fmt.Errorf("JWT_SECRET 长度不足：当前 %d 字节，至少需要 32 字节", len(c.Secret))
	}
	return nil
}

// GetDataEncryptionKey 读取并解码 Base64 编码的数据加解密密钥。
// 解码后长度必须为 16、24 或 32 字节，分别对应 AES-128、AES-192、AES-256。
func GetDataEncryptionKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("DATA_ENCRYPTION_KEY"))
	if raw == "" {
		return nil, errors.New("DATA_ENCRYPTION_KEY 未配置")
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("DATA_ENCRYPTION_KEY 必须是合法的 Base64 字符串")
	}
	switch len(key) {
	case 16, 24, 32:
		return key, nil
	default:
		return nil, fmt.Errorf("DATA_ENCRYPTION_KEY 长度错误：解码后为 %d 字节，应为 16、24 或 32 字节", len(key))
	}
}

// GetAllowedCORSOrigins 返回允许跨域访问的前端 Origin 白名单（小写、不带末尾斜杠）。
// 未配置 CORS_ALLOWED_ORIGINS 时默认放行站点地址与本地前台/后台开发端口。
func GetAllowedCORSOrigins() []string {
	origins := make([]string, 0, 8)
	seen := make(map[string]struct{}, 8)
	addOrigin := func(value string) {
		value = strings.ToLower(strings.TrimRight(strings.TrimSpace(value), "/"))
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		origins = append(origins, value)
	}

	if raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			addOrigin(item)
		}
		return origins
	}
	addOrigin(GetSiteConfig().FrontendURL)
	addOrigin("http://localhost:5173")
	addOrigin("http://127.0.0.1:5173")
	addOrigin("http://localhost:5174")
	addOrigin("http://127.0.0.1:5174")
	return origins
}

// GetTrustedProxies 返回可信反向代理地址列表（逗号分隔）。
// 留空表示不信任任何代理，c.ClientIP() 直接取 TCP 对端地址，防止伪造 X-Forwarded-For。
func GetTrustedProxies() []string {
	raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES"))
	if raw == "" || strings.EqualFold(raw, "none") {
		return nil
	}
	proxies := make([]string, 0, 4)
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			proxies = append(proxies, item)
		}
	}
	return proxies
}

// GetDBLogLevel 返回数据库日志级别，默认 warn（只打印慢查询与错误，避免泄露 SQL 参数）。
func GetDBLogLevel() string {
	level := strings.ToLower(strings.TrimSpace(os.Getenv("DB_LOG_LEVEL")))
	if level == "" {
		return "warn"
	}
	return level
}

// JWTConfig 是登录令牌的签名配置。
type JWTConfig struct {
	// Secret 签名密钥，必须是足够长的随机字符串。
	Secret string
	// ExpireHours 令牌有效期（小时）。
	ExpireHours int
}

// EmailConfig 是发送邮箱验证码的 SMTP 配置。
type EmailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	// DevMode 为 true 时不真实发邮件，验证码写入后端日志并随接口返回，方便本地联调。
	DevMode bool
}

// SiteConfig 是前台站点链接与文章版权展示相关的配置。
type SiteConfig struct {
	// FrontendURL 前台访问地址，用于生成文章链接，例如 http://localhost:5173
	FrontendURL string
	// ArticleLicense 文章默认版权协议名称，例如 CC BY-NC-SA 4.0
	ArticleLicense string
	// ArticleLicenseURL 版权协议详情链接
	ArticleLicenseURL string
}

// GetSiteConfig 从环境变量读取站点配置，未配置时使用默认值。
func GetSiteConfig() SiteConfig {
	frontendURL := strings.TrimSpace(os.Getenv("FRONTEND_URL"))
	if frontendURL == "" {
		frontendURL = "http://localhost:5173"
	}
	license := strings.TrimSpace(os.Getenv("ARTICLE_LICENSE"))
	if license == "" {
		license = "CC BY-NC-SA 4.0"
	}
	licenseURL := strings.TrimSpace(os.Getenv("ARTICLE_LICENSE_URL"))
	if licenseURL == "" {
		licenseURL = "https://creativecommons.org/licenses/by-nc-sa/4.0/"
	}
	return SiteConfig{
		FrontendURL:       frontendURL,
		ArticleLicense:    license,
		ArticleLicenseURL: licenseURL,
	}
}

// AIConfig 是 AI 评论审阅的环境变量配置，API Key 只从环境变量读取，不入库。
type AIConfig struct {
	APIKey  string
	BaseURL string
	Model   string
}

// GetAIConfig 从环境变量读取 AI 配置，未配置时使用 DeepSeek 默认地址与模型。
func GetAIConfig() AIConfig {
	baseURL := strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	modelName := strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
	if modelName == "" {
		modelName = "deepseek-chat"
	}
	return AIConfig{
		APIKey:  strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")),
		BaseURL: strings.TrimRight(baseURL, "/"),
		Model:   modelName,
	}
}

// ChatConfig 是公共聊天室相关的运行配置。
type ChatConfig struct {
	// AllowedOrigins WebSocket 握手允许的 Origin 白名单（逗号分隔，环境变量 CHAT_ALLOWED_ORIGINS）。
	AllowedOrigins []string
	// RequireRealName 为 true 时未实名用户不能发言（默认 false，仅本地演示）。
	RequireRealName bool
	// MaxConnectionsPerIP 单个 IP 允许的最大并发 WebSocket 连接数。
	MaxConnectionsPerIP int
}

// GetChatConfig 从环境变量读取聊天室配置，未配置时给出适合本地开发的默认值。
func GetChatConfig() ChatConfig {
	origins := make([]string, 0, 4)
	seen := make(map[string]struct{})
	addOrigin := func(value string) {
		value = strings.TrimRight(strings.TrimSpace(value), "/")
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		origins = append(origins, value)
	}

	if raw := strings.TrimSpace(os.Getenv("CHAT_ALLOWED_ORIGINS")); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			addOrigin(item)
		}
	} else {
		addOrigin(GetSiteConfig().FrontendURL)
		addOrigin("http://localhost:5173")
		addOrigin("http://127.0.0.1:5173")
	}

	requireReal := strings.TrimSpace(os.Getenv("CHAT_REQUIRE_REALNAME"))
	requireRealName := strings.EqualFold(requireReal, "true") || requireReal == "1"

	maxConns, err := strconv.Atoi(strings.TrimSpace(os.Getenv("CHAT_MAX_CONNECTIONS_PER_IP")))
	if err != nil || maxConns <= 0 {
		maxConns = 10
	}

	return ChatConfig{
		AllowedOrigins:      origins,
		RequireRealName:     requireRealName,
		MaxConnectionsPerIP: maxConns,
	}
}

// GetEmailConfig 从环境变量读取邮箱验证码发送配置。
// EMAIL_DEV_MODE 默认关闭；只有显式设置为 true/1 时才使用模拟发送（验证码写入日志并随接口返回）。
func GetEmailConfig() EmailConfig {
	port, err := strconv.Atoi(strings.TrimSpace(os.Getenv("SMTP_PORT")))
	if err != nil || port <= 0 {
		port = 465
	}
	dev := strings.ToLower(strings.TrimSpace(os.Getenv("EMAIL_DEV_MODE")))
	devMode := dev == "true" || dev == "1"
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = strings.TrimSpace(os.Getenv("SMTP_USERNAME"))
	}
	return EmailConfig{
		Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:     port,
		Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     from,
		DevMode:  devMode,
	}
}
