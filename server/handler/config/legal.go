package config

import (
	"blog/dao"
	"blog/dao/model"
)

const LegalConfigGroup = ConfigGroup

var legalConfigKeys = map[string]string{
	"user-agreement":       "legal.user_agreement",
	"privacy-policy":       "legal.privacy_policy",
	"community-convention": "legal.community_convention",
	"minor-protection":     "legal.minor_protection",
}

// EnsureLegalDefaults 确保 config 表存在协议页面默认内容。
func EnsureLegalDefaults() error {
	order := []string{"user-agreement", "privacy-policy", "community-convention", "minor-protection"}
	defaults := make([]model.Config, 0, len(order))
	for _, slug := range order {
		defaults = append(defaults, model.Config{
			Name:      legalConfigKeys[slug],
			Value:     defaultLegalDocs[slug],
			GroupName: LegalConfigGroup,
		})
	}
	return dao.EnsureConfigDefaults(defaults)
}

// LoadLegalDocs 从 config 表读取全部协议页面 JSON 内容，缺失时回退到默认内容。
func LoadLegalDocs() map[string]string {
	docs := make(map[string]string, len(legalConfigKeys))
	for slug, key := range legalConfigKeys {
		docs[slug] = dao.ConfigRaw(key, defaultLegalDocs[slug])
	}
	return docs
}
