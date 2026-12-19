// Package config 负责加载 .env 文件，并提供读取配置的函数。
package config

import (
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
	hours, err := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))
	if err != nil || hours <= 0 {
		hours = 24
	}
	return JWTConfig{
		Secret:      os.Getenv("JWT_SECRET"),
		ExpireHours: hours,
	}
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

// GetEmailConfig 从环境变量读取邮箱验证码发送配置。
// EMAIL_DEV_MODE 未配置或为 true 时使用模拟发送；配置为 false 时按 SMTP_HOST 等配置真实发信。
func GetEmailConfig() EmailConfig {
	port, err := strconv.Atoi(strings.TrimSpace(os.Getenv("SMTP_PORT")))
	if err != nil || port <= 0 {
		port = 465
	}
	dev := strings.TrimSpace(os.Getenv("EMAIL_DEV_MODE"))
	devMode := dev == "" || !strings.EqualFold(dev, "false")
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
