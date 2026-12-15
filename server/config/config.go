// Package config 负责加载 .env 文件，并提供读取配置的函数。
package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// init 在包被导入时自动执行，把 .env 里的键值对加载到进程环境变量中。
// 注意：.env 是按"当前工作目录"查找的，所以要在 server 目录下启动程序。
func init() {
	err := godotenv.Load(".env")
	if err != nil {
		// 配置是启动的必要条件，加载失败直接 panic，让问题尽早暴露。
		panic(err)
	}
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
