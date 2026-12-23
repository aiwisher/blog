// Package config 管理可在后台「配置管理」中维护的站点基础配置。
package config

import (
	"blog/dao"
	"blog/dao/model"
)

const (
	ConfigGroup   = "site"
	KeyTitle      = "site.title"
	KeySubtitle   = "site.subtitle"
	KeyReportMail = "site.report_email"
)

// Config 是前台展示使用的站点配置。
type Config struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	ReportEmail string `json:"report_email"`
}

// Defaults 返回未配置时的默认站点配置。
func Defaults() Config {
	return Config{
		Title:       "我的博客",
		Subtitle:    "分享代码学习经验",
		ReportEmail: "report@example.com",
	}
}

// EnsureDefaults 确保 config 表 site 分组下存在默认配置项，便于在后台直接修改。
func EnsureDefaults() error {
	defaults := Defaults()
	return dao.EnsureConfigDefaults([]model.Config{
		{Name: KeyTitle, Value: defaults.Title, GroupName: ConfigGroup},
		{Name: KeySubtitle, Value: defaults.Subtitle, GroupName: ConfigGroup},
		{Name: KeyReportMail, Value: defaults.ReportEmail, GroupName: ConfigGroup},
	})
}

// Get 通过 dao/config 读取站点配置，缺失项回退到默认值。
func Get() Config {
	cfg := Defaults()
	cfg.Title = dao.ConfigString(KeyTitle, cfg.Title)
	cfg.Subtitle = dao.ConfigString(KeySubtitle, cfg.Subtitle)
	cfg.ReportEmail = dao.ConfigString(KeyReportMail, cfg.ReportEmail)
	return cfg
}
