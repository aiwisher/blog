// Package config 负责加载 .env 文件，并提供启动基础设施所需的配置读取函数。
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// GetJWTSecret 从环境变量读取 JWT 签名密钥。
func GetJWTSecret() string {
	return strings.TrimSpace(os.Getenv("JWT_SECRET"))
}

// GetSMTPPassword 从环境变量读取 SMTP 授权码/密码，敏感凭据不入库。
func GetSMTPPassword() string {
	return os.Getenv("SMTP_PASSWORD")
}

// GetDeepSeekAPIKey 从环境变量读取 DeepSeek API Key，密钥不入库。
func GetDeepSeekAPIKey() string {
	return strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY"))
}

// ValidateJWTConfig 在启动时校验 JWT 密钥，避免空密钥或过短密钥上线。
func ValidateJWTConfig() error {
	secret := GetJWTSecret()
	if secret == "" {
		return errors.New("JWT_SECRET 未配置，请在 server/.env 中设置至少 32 字节的随机密钥")
	}
	if len(secret) < 32 {
		return fmt.Errorf("JWT_SECRET 长度不足：当前 %d 字节，至少需要 32 字节", len(secret))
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
