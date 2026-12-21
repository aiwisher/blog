// Package dao 提供整个进程共用的数据库连接对象。
package dao

import (
	"blog/config"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Db 整个进程全局唯一的数据库连接对象，所有业务查询都通过它执行。
// 重新生成表模型用命令：gentool -dsn "root:<password>@tcp(127.0.0.1:3306)/blog_db?charset=utf8mb4&parseTime=True&loc=Local"
var Db *gorm.DB

// init 在包被导入时自动执行：读取配置并建立数据库连接。
func init() {
	c := config.GetDbConfig()
	Db = newMysql(fmt.Sprintf("%s:%s", c.Host, c.Port), c.User, c.Password, c.Database)
}

// newMysql 根据连接信息拼接 DSN 并打开 MySQL 连接。
// DSN 中的关键参数：
//   - charset=utf8mb4：完整支持中文和 emoji
//   - parseTime=True：把数据库的 DATETIME 自动转换成 Go 的 time.Time
//   - loc=Local：时间按本地时区解析
func newMysql(Addr string, user string, Password string, db string) *gorm.DB {
	dsn := user + ":" + Password + "@tcp(" + Addr + ")/" + db + "?charset=utf8mb4&parseTime=True&loc=Local"
	d, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(dbLogLevel()),
	})
	if err != nil {
		// 连不上数据库时服务无法工作，直接 panic 退出。
		panic(err)
	}
	return d
}

// dbLogLevel 根据 DB_LOG_LEVEL 选择日志级别，默认 warn，避免生产环境输出全部 SQL 与参数。
func dbLogLevel() logger.LogLevel {
	switch config.GetDBLogLevel() {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
