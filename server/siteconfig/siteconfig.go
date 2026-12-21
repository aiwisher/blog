// Package siteconfig 管理可在后台「配置管理」中维护的站点基础配置。
package siteconfig

import (
	"blog/dao"
	"blog/dao/model"
	"errors"
	"strings"

	"gorm.io/gorm"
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
	defaults := []model.Config{
		{Name: KeyTitle, Value: Defaults().Title, GroupName: ConfigGroup},
		{Name: KeySubtitle, Value: Defaults().Subtitle, GroupName: ConfigGroup},
		{Name: KeyReportMail, Value: Defaults().ReportEmail, GroupName: ConfigGroup},
	}
	for i := range defaults {
		var existing model.Config
		err := dao.Db.Where("name = ?", defaults[i].Name).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := dao.Db.Create(&defaults[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

// Get 读取站点配置，缺失项回退到默认值。
func Get() Config {
	cfg := Defaults()
	var configs []model.Config
	if err := dao.Db.Where("group_name = ?", ConfigGroup).Find(&configs).Error; err != nil {
		return cfg
	}
	values := make(map[string]string, len(configs))
	for _, item := range configs {
		values[item.Name] = item.Value
	}
	if v := strings.TrimSpace(values[KeyTitle]); v != "" {
		cfg.Title = v
	}
	if v := strings.TrimSpace(values[KeySubtitle]); v != "" {
		cfg.Subtitle = v
	}
	if v, ok := values[KeyReportMail]; ok && strings.TrimSpace(v) != "" {
		cfg.ReportEmail = strings.TrimSpace(v)
	}
	return cfg
}
